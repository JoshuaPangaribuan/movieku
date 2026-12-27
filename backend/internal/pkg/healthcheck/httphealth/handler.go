package httphealth

import "github.com/JoshuaPangaribuan/movieku/internal/pkg/healthcheck"

const (
	statusOK          = "ok"
	statusUnavailable = "unavailable"
)

type Handler struct {
	health *healthcheck.Health
}

func NewHandler(health *healthcheck.Health) *Handler {
	return &Handler{health: health}
}
