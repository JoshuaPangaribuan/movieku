package movies

import (
	"github.com/jackc/pgx/v5/pgxpool"

	deliverycommand "github.com/JoshuaPangaribuan/movieku/internal/modules/movies/delivery/command"
	deliveryquery "github.com/JoshuaPangaribuan/movieku/internal/modules/movies/delivery/query"
	"github.com/JoshuaPangaribuan/movieku/internal/modules/movies/interactor/command"
	"github.com/JoshuaPangaribuan/movieku/internal/modules/movies/interactor/query"
	"github.com/JoshuaPangaribuan/movieku/internal/modules/movies/repository"
	"github.com/JoshuaPangaribuan/movieku/internal/pkg/httpserver"
	"github.com/JoshuaPangaribuan/movieku/internal/pkg/validator"
)

type Dependencies struct {
	ReadDatabase  *pgxpool.Pool
	WriteDatabase *pgxpool.Pool
	Validator     validator.Validator
}

type Module struct {
	validator validator.Validator
	commands  *deliverycommand.Handler
	queries   *deliveryquery.Handler
}

func New(deps Dependencies) *Module {
	movies := repository.NewMovies(deps.ReadDatabase, deps.WriteDatabase)
	genres := repository.NewGenres(deps.ReadDatabase, deps.WriteDatabase)

	return &Module{
		validator: deps.Validator,
		commands:  deliverycommand.NewHandler(command.NewMovieCommand(movies, genres)),
		queries:   deliveryquery.NewHandler(query.NewMovieQuery(movies), query.NewGenreQuery(genres)),
	}
}

func (m *Module) RegisterRoutes(router httpserver.Router) {
	m.commands.RegisterRoutes(router, m.validator)
	m.queries.RegisterRoutes(router, m.validator)
}
