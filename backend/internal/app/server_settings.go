package app

import (
	"errors"
	"time"

	"github.com/JoshuaPangaribuan/movieku/internal/pkg/config"
	"github.com/JoshuaPangaribuan/movieku/internal/pkg/httpserver"
)

type serverSettings struct {
	http            httpserver.Config
	shutdownTimeout time.Duration
}

func loadServerSettings(cfg config.Config) (serverSettings, error) {
	var settings serverSettings
	var errs [6]error

	settings.http.Address, errs[0] = cfg.GetString("http.address")
	settings.http.ReadHeaderTimeout, errs[1] = cfg.GetDuration("http.read_header_timeout")
	settings.http.ReadTimeout, errs[2] = cfg.GetDuration("http.read_timeout")
	settings.http.WriteTimeout, errs[3] = cfg.GetDuration("http.write_timeout")
	settings.http.IdleTimeout, errs[4] = cfg.GetDuration("http.idle_timeout")
	settings.shutdownTimeout, errs[5] = cfg.GetDuration("http.shutdown_timeout")

	return settings, errors.Join(errs[:]...)
}
