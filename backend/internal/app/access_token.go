package app

import (
	"errors"

	"github.com/JoshuaPangaribuan/movieku/internal/pkg/config"
	"github.com/JoshuaPangaribuan/movieku/internal/pkg/jwt"
)

var errInvalidKeysRefreshInterval = errors.New("access_token.keys_refresh_interval must be positive")

func openTokenVerifier(cfg config.Config) (*jwt.Verifier, error) {
	settings, err := loadTokenSettings(cfg)
	if err != nil {
		return nil, err
	}
	return jwt.NewVerifier(settings)
}

func loadTokenSettings(cfg config.Config) (jwt.Config, error) {
	var settings jwt.Config
	var errs [4]error

	settings.Issuer, errs[0] = cfg.GetString("access_token.issuer")
	settings.Audience, errs[1] = cfg.GetString("access_token.audience")
	settings.KeysFile, errs[2] = cfg.GetString("access_token.keys_file")
	settings.KeysRefreshInterval, errs[3] = cfg.GetDuration("access_token.keys_refresh_interval")

	if err := errors.Join(errs[:]...); err != nil {
		return jwt.Config{}, err
	}
	if settings.KeysRefreshInterval <= 0 {
		return jwt.Config{}, errInvalidKeysRefreshInterval
	}
	return settings, nil
}
