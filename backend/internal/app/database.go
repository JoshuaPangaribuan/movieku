package app

import (
	"context"
	"fmt"

	"github.com/jackc/pgx/v5/pgxpool"

	"github.com/JoshuaPangaribuan/movieku/internal/pkg/apperror"
)

const (
	readDatabaseSection  = "database.read"
	writeDatabaseSection = "database.write"
)

func openReadDatabase(ctx context.Context, cfg configSource) (*pgxpool.Pool, error) {
	poolConfig, err := databasePoolConfig(ctx, cfg, readDatabaseSection)
	if err != nil {
		return nil, err
	}
	poolConfig.ConnConfig.RuntimeParams["default_transaction_read_only"] = "on"
	return connectDatabase(ctx, readDatabaseSection, poolConfig)
}

func openWriteDatabase(ctx context.Context, cfg configSource) (*pgxpool.Pool, error) {
	poolConfig, err := databasePoolConfig(ctx, cfg, writeDatabaseSection)
	if err != nil {
		return nil, err
	}
	return connectDatabase(ctx, writeDatabaseSection, poolConfig)
}

func connectDatabase(ctx context.Context, section string, poolConfig *pgxpool.Config) (*pgxpool.Pool, error) {
	pool, err := pgxpool.NewWithConfig(ctx, poolConfig)
	if err != nil {
		return nil, apperror.Trace(fmt.Errorf("open %s: %w", section, err))
	}

	pingCtx, cancel := context.WithTimeout(ctx, poolConfig.ConnConfig.ConnectTimeout)
	defer cancel()
	if err := pool.Ping(pingCtx); err != nil {
		pool.Close()
		return nil, apperror.Trace(fmt.Errorf("connect to %s: %w", section, err))
	}
	return pool, nil
}
