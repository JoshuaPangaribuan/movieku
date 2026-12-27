package app

import (
	"context"
	"log/slog"
	"slices"
	"time"

	"github.com/JoshuaPangaribuan/movieku/internal/modules/movies"
	"github.com/JoshuaPangaribuan/movieku/internal/modules/users"
	"github.com/JoshuaPangaribuan/movieku/internal/pkg/apperror"
	"github.com/JoshuaPangaribuan/movieku/internal/pkg/config/viper"
	"github.com/JoshuaPangaribuan/movieku/internal/pkg/healthcheck"
	"github.com/JoshuaPangaribuan/movieku/internal/pkg/healthcheck/httphealth"
	"github.com/JoshuaPangaribuan/movieku/internal/pkg/httpserver"
	"github.com/JoshuaPangaribuan/movieku/internal/pkg/httpserver/middleware"
	"github.com/JoshuaPangaribuan/movieku/internal/pkg/validator"
)

type App struct {
	address         string
	shutdownTimeout time.Duration
	drainDelay      time.Duration
	health          *healthcheck.Health
	server          httpserver.Server
	closeResources  []func()
}

func New(ctx context.Context, configPath string) (*App, error) {
	cfg, err := viper.New(configPath)
	if err != nil {
		return nil, apperror.Trace(err)
	}
	serverSettings, err := loadServerSettings(cfg)
	if err != nil {
		return nil, apperror.Trace(err)
	}
	healthSettings, err := loadHealthSettings(cfg)
	if err != nil {
		return nil, apperror.Trace(err)
	}
	tokens, err := openTokenVerifier(cfg)
	if err != nil {
		return nil, apperror.Trace(err)
	}
	identity, err := openIdentityService(cfg)
	if err != nil {
		return nil, apperror.Trace(err)
	}
	writeDatabase, err := openWriteDatabase(ctx, cfg)
	if err != nil {
		return nil, apperror.Trace(err)
	}
	readDatabase, err := openReadDatabase(ctx, cfg)
	if err != nil {
		writeDatabase.Close()
		return nil, apperror.Trace(err)
	}

	health := newHealth(healthSettings.timeout, readDatabase, writeDatabase)
	server := newServer(serverSettings.http)
	httphealth.NewHandler(health).RegisterRoutes(server)
	requestValidator := validator.New()

	movies.New(movies.Dependencies{
		ReadDatabase:  readDatabase,
		WriteDatabase: writeDatabase,
		Validator:     requestValidator,
	}).RegisterRoutes(server)

	users.New(users.Dependencies{
		IdentityClient:    identity.client,
		IdentityPublicURL: identity.publicURL,
		IdentityAdminURL:  identity.adminURL,
		Authenticate:      middleware.Authenticate(tokens.Verify),
		Validator:         requestValidator,
	}).RegisterRoutes(server)

	return &App{
		address:         serverSettings.http.Address,
		shutdownTimeout: serverSettings.shutdownTimeout,
		drainDelay:      healthSettings.drainDelay,
		health:          health,
		server:          server,
		closeResources:  []func(){identity.client.CloseIdleConnections, writeDatabase.Close, readDatabase.Close},
	}, nil
}

func (a *App) Run(ctx context.Context) error {
	serving := make(chan error, 1)
	go func() { serving <- a.server.Start() }()
	slog.Info("app starting", slog.String("address", a.address))

	select {
	case err := <-serving:
		return apperror.Trace(err)
	case <-ctx.Done():
		return a.drain(serving)
	}
}

func (a *App) drain(serving <-chan error) error {
	slog.Info("app draining", slog.Duration("delay", a.drainDelay))
	a.health.StartDraining()

	select {
	case err := <-serving:
		return apperror.Trace(err)
	case <-time.After(a.drainDelay):
		return nil
	}
}

func (a *App) Stop() error {
	slog.Info("app stopping")
	defer a.closeNewestResourceFirst()

	ctx, cancel := context.WithTimeout(context.Background(), a.shutdownTimeout)
	defer cancel()
	return apperror.Trace(a.server.Stop(ctx))
}

func (a *App) closeNewestResourceFirst() {
	for _, closeResource := range slices.Backward(a.closeResources) {
		closeResource()
	}
}
