package app

import (
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"github.com/stretchr/testify/suite"

	"github.com/JoshuaPangaribuan/movieku/internal/pkg/config"
	"github.com/JoshuaPangaribuan/movieku/internal/pkg/testcase"
)

type HealthSettingsSuite struct {
	suite.Suite
}

func TestHealthSettingsSuite(t *testing.T) {
	t.Parallel()
	suite.Run(t, new(HealthSettingsSuite))
}

func validHealthSection() section {
	return section{"timeout": "1s", "drain_delay": "5s"}
}

func (s *HealthSettingsSuite) TestValidSettings() {
	type testCase struct {
		health section
		want   healthSettings
	}

	testcase.RunParallel(s.T(), map[string]testCase{
		"every setting":  {validHealthSection(), healthSettings{timeout: time.Second, drainDelay: 5 * time.Second}},
		"no drain delay": {validHealthSection().with("drain_delay", "0s"), healthSettings{timeout: time.Second}},
	}, func(t *testing.T, test testCase) {
		got, err := loadHealthSettings(configWithSection(t, "healthcheck", test.health))

		require.NoError(t, err)
		assert.Equal(t, test.want, got)
	})
}

func (s *HealthSettingsSuite) TestBadSettingsAreRejected() {
	type testCase struct {
		health      section
		wantErr     error
		wantMention string
	}

	testcase.RunParallel(s.T(), map[string]testCase{
		"missing timeout":      {validHealthSection().without("timeout"), config.ErrNotFound, "healthcheck.timeout"},
		"missing drain delay":  {validHealthSection().without("drain_delay"), config.ErrNotFound, "healthcheck.drain_delay"},
		"zero timeout":         {validHealthSection().with("timeout", "0s"), errInvalidHealthSettings, "healthcheck.timeout"},
		"negative drain delay": {validHealthSection().with("drain_delay", "-1s"), errInvalidHealthSettings, "healthcheck.drain_delay"},
	}, func(t *testing.T, test testCase) {
		_, err := loadHealthSettings(configWithSection(t, "healthcheck", test.health))

		require.ErrorIs(t, err, test.wantErr)
		assert.ErrorContains(t, err, test.wantMention)
	})
}
