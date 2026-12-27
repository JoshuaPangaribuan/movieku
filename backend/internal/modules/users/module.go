package users

import (
	"net/http"
	"net/url"

	deliverycommand "github.com/JoshuaPangaribuan/movieku/internal/modules/users/delivery/command"
	deliveryquery "github.com/JoshuaPangaribuan/movieku/internal/modules/users/delivery/query"
	"github.com/JoshuaPangaribuan/movieku/internal/modules/users/interactor/command"
	"github.com/JoshuaPangaribuan/movieku/internal/modules/users/interactor/query"
	"github.com/JoshuaPangaribuan/movieku/internal/modules/users/repository"
	"github.com/JoshuaPangaribuan/movieku/internal/pkg/httpserver"
	"github.com/JoshuaPangaribuan/movieku/internal/pkg/validator"
)

type Dependencies struct {
	IdentityClient    *http.Client
	IdentityPublicURL *url.URL
	IdentityAdminURL  *url.URL
	Authenticate      httpserver.Middleware
	Validator         validator.Validator
}

type Module struct {
	validator    validator.Validator
	authenticate httpserver.Middleware
	commands     *deliverycommand.Handler
	queries      *deliveryquery.Handler
}

func New(deps Dependencies) *Module {
	users := repository.NewIdentities(deps.IdentityClient, deps.IdentityPublicURL, deps.IdentityAdminURL)
	sessions := repository.NewSessions(deps.IdentityClient, deps.IdentityPublicURL)

	return &Module{
		validator:    deps.Validator,
		authenticate: deps.Authenticate,
		commands:     deliverycommand.NewHandler(command.NewUserCommand(users), command.NewSessionCommand(sessions)),
		queries:      deliveryquery.NewHandler(query.NewUserQuery(users)),
	}
}

func (m *Module) RegisterRoutes(router httpserver.Router) {
	m.commands.RegisterRoutes(router, m.validator)
	m.queries.RegisterRoutes(router, m.validator, m.authenticate)
}
