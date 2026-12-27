package app

import (
	"github.com/JoshuaPangaribuan/movieku/internal/pkg/healthcheck/httphealth"
	"github.com/JoshuaPangaribuan/movieku/internal/pkg/httpserver"
	"github.com/JoshuaPangaribuan/movieku/internal/pkg/httpserver/httprouter"
	"github.com/JoshuaPangaribuan/movieku/internal/pkg/httpserver/middleware"
)

func newServer(config httpserver.Config) httpserver.Server {
	return httprouter.New(
		config,
		middleware.RequestID,
		middleware.Logging(httphealth.LivenessPath, httphealth.ReadinessPath),
		middleware.Errors,
		middleware.Recover)
}
