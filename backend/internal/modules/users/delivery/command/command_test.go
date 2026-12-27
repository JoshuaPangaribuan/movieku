package command_test

import (
	"net/http"
	"testing"
	"uuid"

	"github.com/stretchr/testify/mock"
	"github.com/stretchr/testify/suite"

	"github.com/JoshuaPangaribuan/movieku/internal/modules/users/delivery/command"
	"github.com/JoshuaPangaribuan/movieku/internal/modules/users/domain"
	"github.com/JoshuaPangaribuan/movieku/internal/modules/users/mocks"
	"github.com/JoshuaPangaribuan/movieku/internal/modules/users/usecases"
	"github.com/JoshuaPangaribuan/movieku/internal/pkg/httpserver"
	"github.com/JoshuaPangaribuan/movieku/internal/pkg/httpserver/endpointtest"
	"github.com/JoshuaPangaribuan/movieku/internal/pkg/validator"
)

const (
	usersPath    = "/api/v1/users"
	userID       = "0198c0de-0000-7000-8000-000000000001"
	requiredBody = `{"email": "ann@example.com", "password": "correct horse", "first_name": "Ann", "last_name": "Lee"}`
	completeBody = `{
		"email": "ann@example.com", "password": "correct horse", "first_name": "Ann", "last_name": "Lee",
		"phone_number": "+6281234567890", "birth_date": "1990-01-31"
	}`
)

type CommandSuite struct {
	suite.Suite
}

func TestCommandSuite(t *testing.T) {
	t.Parallel()
	suite.Run(t, new(CommandSuite))
}

func (s *CommandSuite) TestRegisterUser() {
	required := usecases.RegisterInput{Email: "ann@example.com", Password: "correct horse", FirstName: "Ann", LastName: "Lee"}
	complete := required
	complete.PhoneNumber, complete.BirthDate = new("+6281234567890"), new("1990-01-31")
	registerReturns := func(input usecases.RegisterInput, id uuid.UUID, err error) func(*mocks.UserCommand) {
		return func(m *mocks.UserCommand) { m.EXPECT().Register(mock.Anything, input).Return(id, err) }
	}

	endpointtest.Run(s.T(), map[string]endpointtest.Case[*mocks.UserCommand]{
		"registers without optional fields": {
			Method: http.MethodPost, Path: usersPath, Body: requiredBody,
			Prepare:      registerReturns(required, uuid.MustParse(userID), nil),
			WantStatus:   http.StatusCreated,
			WantBody:     `{"id":"` + userID + `"}`,
			WantLocation: "/api/v1/users/me",
		},
		"registers with optional fields": {
			Method: http.MethodPost, Path: usersPath, Body: completeBody,
			Prepare:      registerReturns(complete, uuid.MustParse(userID), nil),
			WantStatus:   http.StatusCreated,
			WantBody:     `{"id":"` + userID + `"}`,
			WantLocation: "/api/v1/users/me",
		},
		"reports every invalid field at once": {
			Method: http.MethodPost, Path: usersPath,
			Body:       `{"email": "ann", "password": "short", "phone_number": "0812", "birth_date": "31-01-1990"}`,
			WantStatus: http.StatusBadRequest,
			WantBody: endpointtest.ValidationBody(`
				{"field":"email","message":"must be an email address"},
				{"field":"password","message":"must have at least 8 characters"},
				{"field":"first_name","message":"is required"},
				{"field":"last_name","message":"is required"},
				{"field":"phone_number","message":"must be a phone number in international format, such as +6281234567890"},
				{"field":"birth_date","message":"must be a date formatted as YYYY-MM-DD"}`,
			),
		},
		"reports a duplicate email": {
			Method: http.MethodPost, Path: usersPath, Body: requiredBody,
			Prepare:    registerReturns(required, uuid.UUID{}, domain.ErrEmailAlreadyRegistered),
			WantStatus: http.StatusConflict,
			WantBody:   endpointtest.ErrorBody("USER_EMAIL_ALREADY_REGISTERED", "an account with this email already exists"),
		},
	}, func(t *testing.T, router httpserver.Router) *mocks.UserCommand {
		users := mocks.NewUserCommand(t)
		command.NewHandler(users, mocks.NewSessionCommand(t)).RegisterRoutes(router, validator.New())
		return users
	})
}
