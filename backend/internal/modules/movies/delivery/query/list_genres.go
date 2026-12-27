package query

import (
	"context"

	"github.com/JoshuaPangaribuan/movieku/internal/modules/movies/domain"
	"github.com/JoshuaPangaribuan/movieku/internal/pkg/httpserver"
)

type listGenresRequest struct{}

type listGenresResponse struct {
	Data []listGenresItem `json:"data"`
}

type listGenresItem struct {
	Slug string `json:"slug"`
	Name string `json:"name"`
}

func (h *Handler) ListGenres(ctx context.Context, _ listGenresRequest) (httpserver.Response, error) {
	genres, err := h.genres.List(ctx)
	if err != nil {
		return httpserver.Response{}, err
	}
	return httpserver.OK(newListGenresResponse(genres)), nil
}

func newListGenresResponse(genres []domain.Genre) listGenresResponse {
	items := make([]listGenresItem, 0, len(genres))
	for _, genre := range genres {
		items = append(items, listGenresItem{Slug: string(genre.Slug), Name: genre.Name})
	}
	return listGenresResponse{Data: items}
}
