package app

import (
	"context"
	"errors"
	"fmt"
	"net"
	"net/url"
	"strconv"
	"time"

	"github.com/jackc/pgx/v5/pgxpool"

	"github.com/JoshuaPangaribuan/movieku/internal/pkg/config"
)

var (
	errInvalidDatabaseConnection = errors.New("invalid connection settings, check host, port, name, user and ssl_mode")
	errInvalidDatabasePool       = errors.New("max_connections must be at least 1 and min_connections between 0 and max_connections")
)

type configSource interface {
	config.Config
	config.Secret
}

type databaseSettings struct {
	host                  string
	port                  int
	name                  string
	user                  string
	password              config.SecretValue
	sslMode               string
	connectTimeout        time.Duration
	maxConnections        int32
	minConnections        int32
	maxConnectionLifetime time.Duration
	maxConnectionIdleTime time.Duration
}

func loadDatabaseSettings(ctx context.Context, cfg configSource, section string) (databaseSettings, error) {
	var settings databaseSettings
	var errs [11]error

	settings.host, errs[0] = cfg.GetString(section + ".host")
	settings.port, errs[1] = cfg.GetInt(section + ".port")
	settings.name, errs[2] = cfg.GetString(section + ".name")
	settings.user, errs[3] = cfg.GetString(section + ".user")
	settings.password, errs[4] = cfg.Get(ctx, section+".password")
	settings.sslMode, errs[5] = cfg.GetString(section + ".ssl_mode")
	settings.connectTimeout, errs[6] = cfg.GetDuration(section + ".connect_timeout")
	settings.maxConnections, errs[7] = cfg.GetInt32(section + ".max_connections")
	settings.minConnections, errs[8] = cfg.GetInt32(section + ".min_connections")
	settings.maxConnectionLifetime, errs[9] = cfg.GetDuration(section + ".max_connection_lifetime")
	settings.maxConnectionIdleTime, errs[10] = cfg.GetDuration(section + ".max_connection_idle_time")

	return settings, errors.Join(errs[:]...)
}

func (s databaseSettings) poolConfig() (*pgxpool.Config, error) {
	if s.maxConnections < 1 || s.minConnections < 0 || s.minConnections > s.maxConnections {
		return nil, errInvalidDatabasePool
	}
	poolConfig, err := pgxpool.ParseConfig(s.connectionURL())
	if err != nil {
		return nil, errInvalidDatabaseConnection
	}
	poolConfig.ConnConfig.ConnectTimeout = s.connectTimeout
	poolConfig.MaxConns = s.maxConnections
	poolConfig.MinConns = s.minConnections
	poolConfig.MaxConnLifetime = s.maxConnectionLifetime
	poolConfig.MaxConnIdleTime = s.maxConnectionIdleTime
	return poolConfig, nil
}

func (s databaseSettings) connectionURL() string {
	target := url.URL{
		Scheme:   "postgres",
		User:     url.UserPassword(s.user, s.password.Reveal()),
		Host:     net.JoinHostPort(s.host, strconv.Itoa(s.port)),
		Path:     "/" + s.name,
		RawQuery: url.Values{"sslmode": {s.sslMode}}.Encode(),
	}
	return target.String()
}

func databasePoolConfig(ctx context.Context, cfg configSource, section string) (*pgxpool.Config, error) {
	settings, err := loadDatabaseSettings(ctx, cfg, section)
	if err != nil {
		return nil, err
	}
	poolConfig, err := settings.poolConfig()
	if err != nil {
		return nil, fmt.Errorf("%s: %w", section, err)
	}
	return poolConfig, nil
}
