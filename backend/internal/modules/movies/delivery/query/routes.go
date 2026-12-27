package query

import (
	"github.com/JoshuaPangaribuan/movieku/internal/pkg/httpserver"
	"github.com/JoshuaPangaribuan/movieku/internal/pkg/validator"
)

func (h *Handler) RegisterRoutes(router httpserver.Router, validator validator.Validator) {
	router.Get("/api/v1/movies", httpserver.Bind(validator, h.ListMovies))
	router.Get("/api/v1/movies/{id}", httpserver.Bind(validator, h.GetMovie))
	router.Get("/api/v1/genres", httpserver.Bind(validator, h.ListGenres))
}
