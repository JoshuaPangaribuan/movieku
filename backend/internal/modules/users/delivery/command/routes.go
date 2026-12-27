package command

import (
	"github.com/JoshuaPangaribuan/movieku/internal/pkg/httpserver"
	"github.com/JoshuaPangaribuan/movieku/internal/pkg/validator"
)

func (h *Handler) RegisterRoutes(router httpserver.Router, validator validator.Validator) {
	router.Post("/api/v1/users", httpserver.Bind(validator, h.RegisterUser))
	router.Post("/api/v1/auth/login", httpserver.Bind(validator, h.Login))
	router.Post("/api/v1/auth/refresh", httpserver.Bind(validator, h.Refresh))
	router.Post("/api/v1/auth/logout", httpserver.Bind(validator, h.Logout))
}
