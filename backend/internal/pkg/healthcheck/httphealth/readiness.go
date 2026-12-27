package httphealth

import (
	"context"

	"github.com/JoshuaPangaribuan/movieku/internal/pkg/healthcheck"
	"github.com/JoshuaPangaribuan/movieku/internal/pkg/httpserver"
)

type readinessResponse struct {
	Status string            `json:"status"`
	Checks map[string]string `json:"checks,omitempty"`
}

func (h *Handler) Readiness(ctx context.Context, _ httpserver.Request) (httpserver.Response, error) {
	report := h.health.Readiness(ctx)
	body := newReadinessResponse(report)
	if !report.Ready {
		return httpserver.ServiceUnavailable(body), nil
	}
	return httpserver.OK(body), nil
}

func newReadinessResponse(report healthcheck.Report) readinessResponse {
	checks := make(map[string]string, len(report.Checks))
	for name, passed := range report.Checks {
		checks[name] = statusText(passed)
	}
	return readinessResponse{Status: statusText(report.Ready), Checks: checks}
}

func statusText(ok bool) string {
	if ok {
		return statusOK
	}
	return statusUnavailable
}
