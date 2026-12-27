package app

import (
	"context"
	"fmt"
	"maps"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"github.com/stretchr/testify/suite"

	"github.com/JoshuaPangaribuan/movieku/internal/pkg/config"
	"github.com/JoshuaPangaribuan/movieku/internal/pkg/config/viper"
	"github.com/JoshuaPangaribuan/movieku/internal/pkg/testcase"
)

type section map[string]string

func validSection() section {
	return section{
		"host": "db.internal", "port": "5433", "name": "movieku", "user": "app", "password": "hunter2",
		"ssl_mode": "disable", "connect_timeout": "3s", "max_connections": "7", "min_connections": "2",
		"max_connection_lifetime": "1h", "max_connection_idle_time": "30m",
	}
}

func (s section) with(key, value string) section {
	changed := maps.Clone(s)
	changed[key] = value
	return changed
}

func (s section) without(key string) section {
	changed := maps.Clone(s)
	delete(changed, key)
	return changed
}

func configWith(t *testing.T, read, write section) configSource {
	t.Helper()
	var yaml strings.Builder
	yaml.WriteString("database:\n")
	for name, values := range map[string]section{"read": read, "write": write} {
		fmt.Fprintf(&yaml, "  %s:\n", name)
		for key, value := range values {
			fmt.Fprintf(&yaml, "    %s: %q\n", key, value)
		}
	}
	path := filepath.Join(t.TempDir(), "config.yaml")
	require.NoError(t, os.WriteFile(path, []byte(yaml.String()), 0o600))
	cfg, err := viper.New(path)
	require.NoError(t, err)
	return cfg
}

type DatabaseSuite struct {
	suite.Suite
}

func TestDatabaseSuite(t *testing.T) {
	t.Parallel()
	suite.Run(t, new(DatabaseSuite))
}

func (s *DatabaseSuite) TestPoolConfigUsesEverySetting() {
	type testCase struct {
		password string
	}

	testcase.RunParallel(s.T(), map[string]testCase{
		"plain password":               {password: "hunter2"},
		"password with URL characters": {password: `p@ss/w:rd?#%&= "x"`},
	}, func(t *testing.T, test testCase) {
		cfg := configWith(t, validSection().with("password", test.password), nil)

		got, err := databasePoolConfig(t.Context(), cfg, readDatabaseSection)

		require.NoError(t, err)
		assert.Equal(t, "db.internal", got.ConnConfig.Host)
		assert.Equal(t, uint16(5433), got.ConnConfig.Port)
		assert.Equal(t, "movieku", got.ConnConfig.Database)
		assert.Equal(t, "app", got.ConnConfig.User)
		assert.Equal(t, test.password, got.ConnConfig.Password)
		assert.Nil(t, got.ConnConfig.TLSConfig)
		assert.Equal(t, 3*time.Second, got.ConnConfig.ConnectTimeout)
		assert.Equal(t, int32(7), got.MaxConns)
		assert.Equal(t, int32(2), got.MinConns)
		assert.Equal(t, time.Hour, got.MaxConnLifetime)
		assert.Equal(t, 30*time.Minute, got.MaxConnIdleTime)
	})
}

func (s *DatabaseSuite) TestReadAndWriteAreConfiguredSeparately() {
	type testCase struct {
		section  string
		wantHost string
	}

	testcase.RunParallel(s.T(), map[string]testCase{
		"read":  {section: readDatabaseSection, wantHost: "replica"},
		"write": {section: writeDatabaseSection, wantHost: "primary"},
	}, func(t *testing.T, test testCase) {
		cfg := configWith(t, validSection().with("host", "replica"), validSection().with("host", "primary"))

		got, err := databasePoolConfig(t.Context(), cfg, test.section)

		require.NoError(t, err)
		assert.Equal(t, test.wantHost, got.ConnConfig.Host)
	})
}

func (s *DatabaseSuite) TestPoolConfigRejectsBadSettings() {
	type testCase struct {
		read        section
		wantErr     error
		wantMention string
	}

	testcase.RunParallel(s.T(), map[string]testCase{
		"missing host":              {validSection().without("host"), config.ErrNotFound, "database.read.host"},
		"missing password":          {validSection().without("password"), config.ErrNotFound, "database.read.password"},
		"missing max connections":   {validSection().without("max_connections"), config.ErrNotFound, "database.read.max_connections"},
		"timeout without a unit":    {validSection().with("connect_timeout", "5"), config.ErrInvalidType, "database.read.connect_timeout"},
		"port out of range":         {validSection().with("port", "99999"), errInvalidDatabaseConnection, "database.read"},
		"unknown ssl mode":          {validSection().with("ssl_mode", "maybe"), errInvalidDatabaseConnection, "database.read"},
		"no connections allowed":    {validSection().with("max_connections", "0"), errInvalidDatabasePool, "database.read"},
		"minimum above the maximum": {validSection().with("min_connections", "8"), errInvalidDatabasePool, "database.read"},
	}, func(t *testing.T, test testCase) {
		_, err := databasePoolConfig(t.Context(), configWith(t, test.read, validSection()), readDatabaseSection)

		require.ErrorIs(t, err, test.wantErr)
		assert.ErrorContains(t, err, test.wantMention)
		assert.NotContains(t, err.Error(), "hunter2")
	})
}

func (s *DatabaseSuite) TestOnlyWriteDatabaseAcceptsWrites() {
	testURL := os.Getenv("TEST_DATABASE_URL")
	if testURL == "" {
		s.T().Skip("TEST_DATABASE_URL is not set")
	}
	target, err := pgxpool.ParseConfig(testURL)
	s.Require().NoError(err)
	password := target.ConnConfig.Password
	if password == "" {
		password = "unused"
	}
	live := validSection().
		with("host", target.ConnConfig.Host).
		with("port", fmt.Sprint(target.ConnConfig.Port)).
		with("name", target.ConnConfig.Database).
		with("user", target.ConnConfig.User).
		with("password", password)

	type testCase struct {
		open         func(context.Context, configSource) (*pgxpool.Pool, error)
		wantReadOnly string
	}

	testcase.RunParallel(s.T(), map[string]testCase{
		"read database":  {open: openReadDatabase, wantReadOnly: "on"},
		"write database": {open: openWriteDatabase, wantReadOnly: "off"},
	}, func(t *testing.T, test testCase) {
		pool, err := test.open(t.Context(), configWith(t, live, live))
		require.NoError(t, err)
		defer pool.Close()

		var readOnly string
		require.NoError(t, pool.QueryRow(t.Context(), "SHOW transaction_read_only").Scan(&readOnly))
		assert.Equal(t, test.wantReadOnly, readOnly)
	})
}
