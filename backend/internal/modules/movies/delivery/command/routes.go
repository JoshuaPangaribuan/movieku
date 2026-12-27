package command

import (
	"github.com/JoshuaPangaribuan/movieku/internal/pkg/httpserver"
	"github.com/JoshuaPangaribuan/movieku/internal/pkg/validator"
)

func (h *Handler) RegisterRoutes(router httpserver.Router, validator validator.Validator) {
	router.Post("/api/v1/movies", httpserver.Bind(validator, h.CreateMovie))
	router.Put("/api/v1/movies/{id}", httpserver.Bind(validator, h.UpdateMovie))
	router.Delete("/api/v1/movies/{id}", httpserver.Bind(validator, h.DeleteMovie))
}
