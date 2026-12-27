package app

import (
	"time"

	"github.com/jackc/pgx/v5/pgxpool"

	"github.com/JoshuaPangaribuan/movieku/internal/pkg/healthcheck"
)

func newHealth(timeout time.Duration, readDatabase, writeDatabase *pgxpool.Pool) *healthcheck.Health {
	return healthcheck.New(timeout, map[string]healthcheck.Check{
		readDatabaseSection:  readDatabase.Ping,
		writeDatabaseSection: writeDatabase.Ping,
	})
}
