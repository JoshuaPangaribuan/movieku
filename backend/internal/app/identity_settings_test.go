package app

import (
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"github.com/stretchr/testify/suite"

	"github.com/JoshuaPangaribuan/movieku/internal/pkg/config"
	"github.com/JoshuaPangaribuan/movieku/internal/pkg/jwt"
	"github.com/JoshuaPangaribuan/movieku/internal/pkg/testcase"
)

type IdentitySettingsSuite struct {
	suite.Suite
}

func TestIdentitySettingsSuite(t *testing.T) {
	t.Parallel()
	suite.Run(t, new(IdentitySettingsSuite))
}

func validIdentitySection() section {
	return section{"public_url": "http://kratos:4433", "admin_url": "https://kratos:4434", "timeout": "3s"}
}

func validTokenSection() section {
	return section{"issuer": "http://kratos/", "audience": "movieku", "keys_file": "keys.json", "keys_refresh_interval": "1m"}
}

func (s *IdentitySettingsSuite) TestIdentitySettings() {
	type testCase struct {
		identity    section
		wantErr     error
		wantMention string
	}

	testcase.RunParallel(s.T(), map[string]testCase{
		"valid":              {identity: validIdentitySection()},
		"missing public URL": {validIdentitySection().without("public_url"), config.ErrNotFound, "identity.public_url"},
		"missing admin URL":  {validIdentitySection().without("admin_url"), config.ErrNotFound, "identity.admin_url"},
		"missing timeout":    {validIdentitySection().without("timeout"), config.ErrNotFound, "identity.timeout"},
		"URL without scheme": {validIdentitySection().with("admin_url", "kratos:4434"), errInvalidIdentityURL, "identity.admin_url"},
	}, func(t *testing.T, test testCase) {
		got, err := loadIdentitySettings(configWithSection(t, "identity", test.identity))

		if test.wantErr != nil {
			require.ErrorIs(t, err, test.wantErr)
			assert.ErrorContains(t, err, test.wantMention)
			return
		}
		require.NoError(t, err)
		assert.Equal(t, "http://kratos:4433", got.publicURL.String())
		assert.Equal(t, "https://kratos:4434", got.adminURL.String())
		assert.Equal(t, 3*time.Second, got.timeout)
	})
}

func (s *IdentitySettingsSuite) TestTokenSettings() {
	type testCase struct {
		token   section
		wantErr error
	}

	testcase.RunParallel(s.T(), map[string]testCase{
		"valid":                    {token: validTokenSection()},
		"missing issuer":           {validTokenSection().without("issuer"), config.ErrNotFound},
		"missing audience":         {validTokenSection().without("audience"), config.ErrNotFound},
		"missing keys file":        {validTokenSection().without("keys_file"), config.ErrNotFound},
		"missing refresh interval": {validTokenSection().without("keys_refresh_interval"), config.ErrNotFound},
		"zero refresh interval":    {validTokenSection().with("keys_refresh_interval", "0s"), errInvalidKeysRefreshInterval},
	}, func(t *testing.T, test testCase) {
		got, err := loadTokenSettings(configWithSection(t, "access_token", test.token))

		require.ErrorIs(t, err, test.wantErr)
		if test.wantErr == nil {
			assert.Equal(t, jwt.Config{
				Issuer: "http://kratos/", Audience: "movieku", KeysFile: "keys.json", KeysRefreshInterval: time.Minute,
			}, got)
		}
	})
}
