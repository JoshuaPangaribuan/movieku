package httphealth

import "github.com/JoshuaPangaribuan/movieku/internal/pkg/httpserver"

const (
	LivenessPath  = "/livez"
	ReadinessPath = "/readyz"
)

func (h *Handler) RegisterRoutes(router httpserver.Router) {
	router.Get(LivenessPath, h.Liveness)
	router.Get(ReadinessPath, h.Readiness)
}
