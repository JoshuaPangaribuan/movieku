package app

import (
	"errors"
	"fmt"
	"net/url"
	"time"

	"github.com/JoshuaPangaribuan/movieku/internal/pkg/config"
)

var errInvalidIdentityURL = errors.New("must be an http or https URL")

type identitySettings struct {
	publicURL *url.URL
	adminURL  *url.URL
	timeout   time.Duration
}

func loadIdentitySettings(cfg config.Config) (identitySettings, error) {
	var settings identitySettings
	var errs [3]error

	settings.publicURL, errs[0] = webURL(cfg, "identity.public_url")
	settings.adminURL, errs[1] = webURL(cfg, "identity.admin_url")
	settings.timeout, errs[2] = cfg.GetDuration("identity.timeout")

	return settings, errors.Join(errs[:]...)
}

func webURL(cfg config.Config, key string) (*url.URL, error) {
	raw, err := cfg.GetString(key)
	if err != nil {
		return nil, err
	}
	parsed, err := url.Parse(raw)
	if err != nil || (parsed.Scheme != "http" && parsed.Scheme != "https") || parsed.Hostname() == "" {
		return nil, fmt.Errorf("%s %w", key, errInvalidIdentityURL)
	}
	return parsed, nil
}
