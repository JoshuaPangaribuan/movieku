package query

import (
	"github.com/JoshuaPangaribuan/movieku/internal/pkg/httpserver"
	"github.com/JoshuaPangaribuan/movieku/internal/pkg/validator"
)

func (h *Handler) RegisterRoutes(router httpserver.Router, validator validator.Validator, authenticate httpserver.Middleware) {
	router.Get("/api/v1/users/me", authenticate(httpserver.Bind(validator, h.GetCurrentUser)))
}
