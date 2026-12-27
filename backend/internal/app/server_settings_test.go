package app

import (
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"github.com/stretchr/testify/suite"

	"github.com/JoshuaPangaribuan/movieku/internal/pkg/config"
	"github.com/JoshuaPangaribuan/movieku/internal/pkg/config/viper"
	"github.com/JoshuaPangaribuan/movieku/internal/pkg/httpserver"
	"github.com/JoshuaPangaribuan/movieku/internal/pkg/testcase"
)

type ServerSettingsSuite struct {
	suite.Suite
}

func TestServerSettingsSuite(t *testing.T) {
	t.Parallel()
	suite.Run(t, new(ServerSettingsSuite))
}

func validHTTPSection() section {
	return section{
		"address": "localhost:9090", "read_header_timeout": "1s", "read_timeout": "2s",
		"write_timeout": "3s", "idle_timeout": "4s", "shutdown_timeout": "5s",
	}
}

func configWithSection(t *testing.T, name string, values section) config.Config {
	t.Helper()
	var yaml strings.Builder
	fmt.Fprintf(&yaml, "%s:\n", name)
	for key, value := range values {
		fmt.Fprintf(&yaml, "  %s: %q\n", key, value)
	}
	path := filepath.Join(t.TempDir(), "config.yaml")
	require.NoError(t, os.WriteFile(path, []byte(yaml.String()), 0o600))
	cfg, err := viper.New(path)
	require.NoError(t, err)
	return cfg
}

func (s *ServerSettingsSuite) TestEverySettingComesFromConfig() {
	got, err := loadServerSettings(configWithSection(s.T(), "http", validHTTPSection()))

	s.Require().NoError(err)
	s.Equal(serverSettings{
		http: httpserver.Config{
			Address:           "localhost:9090",
			ReadHeaderTimeout: time.Second,
			ReadTimeout:       2 * time.Second,
			WriteTimeout:      3 * time.Second,
			IdleTimeout:       4 * time.Second,
		},
		shutdownTimeout: 5 * time.Second,
	}, got)
}

func (s *ServerSettingsSuite) TestBadSettingsAreRejected() {
	type testCase struct {
		http        section
		wantErr     error
		wantMention string
	}

	testcase.RunParallel(s.T(), map[string]testCase{
		"missing address":             {validHTTPSection().without("address"), config.ErrNotFound, "http.address"},
		"missing read header timeout": {validHTTPSection().without("read_header_timeout"), config.ErrNotFound, "http.read_header_timeout"},
		"missing read timeout":        {validHTTPSection().without("read_timeout"), config.ErrNotFound, "http.read_timeout"},
		"missing write timeout":       {validHTTPSection().without("write_timeout"), config.ErrNotFound, "http.write_timeout"},
		"missing idle timeout":        {validHTTPSection().without("idle_timeout"), config.ErrNotFound, "http.idle_timeout"},
		"missing shutdown timeout":    {validHTTPSection().without("shutdown_timeout"), config.ErrNotFound, "http.shutdown_timeout"},
		"timeout without a unit":      {validHTTPSection().with("read_timeout", "15"), config.ErrInvalidType, "http.read_timeout"},
	}, func(t *testing.T, test testCase) {
		_, err := loadServerSettings(configWithSection(t, "http", test.http))

		require.ErrorIs(t, err, test.wantErr)
		assert.ErrorContains(t, err, test.wantMention)
	})
}
