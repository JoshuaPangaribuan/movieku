package query_test

import (
	"errors"
	"net/http"
	"testing"
	"time"
	"uuid"

	"github.com/stretchr/testify/mock"
	"github.com/stretchr/testify/suite"

	"github.com/JoshuaPangaribuan/movieku/internal/modules/users/delivery/query"
	"github.com/JoshuaPangaribuan/movieku/internal/modules/users/domain"
	"github.com/JoshuaPangaribuan/movieku/internal/modules/users/mocks"
	"github.com/JoshuaPangaribuan/movieku/internal/pkg/httpserver"
	"github.com/JoshuaPangaribuan/movieku/internal/pkg/httpserver/endpointtest"
	"github.com/JoshuaPangaribuan/movieku/internal/pkg/httpserver/middleware"
	"github.com/JoshuaPangaribuan/movieku/internal/pkg/validator"
)

const (
	currentUserPath = "/api/v1/users/me"
	userID          = "0198c0de-0000-7000-8000-000000000001"
)

type QuerySuite struct {
	suite.Suite
}

func TestQuerySuite(t *testing.T) {
	t.Parallel()
	suite.Run(t, new(QuerySuite))
}

func (s *QuerySuite) TestGetCurrentUser() {
	id := uuid.MustParse(userID)
	moment := time.Date(2026, time.December, 26, 9, 0, 0, 0, time.UTC)
	birthDate, err := domain.ParseBirthDate("1990-01-31", moment)
	s.Require().NoError(err)
	required := domain.User{
		ID: id, CreatedAt: moment, UpdatedAt: moment,
		Profile: domain.Profile{Email: "ann@example.com", FirstName: "Ann", LastName: "Lee"},
	}
	complete := required
	complete.Profile.PhoneNumber = new(domain.PhoneNumber("+6281234567890"))
	complete.Profile.BirthDate = &birthDate
	getReturns := func(user domain.User, err error) func(*mocks.UserQuery) {
		return func(m *mocks.UserQuery) { m.EXPECT().Get(mock.Anything, id).Return(user, err) }
	}

	endpointtest.Run(s.T(), map[string]endpointtest.Case[*mocks.UserQuery]{
		"returns the token's user": {
			Method: http.MethodGet, Path: currentUserPath, Authorization: "Bearer valid",
			Prepare:    getReturns(complete, nil),
			WantStatus: http.StatusOK,
			WantBody: `{
				"id":"` + userID + `","email":"ann@example.com","first_name":"Ann","last_name":"Lee",
				"phone_number":"+6281234567890","birth_date":"1990-01-31",
				"created_at":"2026-12-26T09:00:00Z","updated_at":"2026-12-26T09:00:00Z"
			}`,
		},
		"returns null for missing optional fields": {
			Method: http.MethodGet, Path: currentUserPath, Authorization: "Bearer valid",
			Prepare:    getReturns(required, nil),
			WantStatus: http.StatusOK,
			WantBody: `{
				"id":"` + userID + `","email":"ann@example.com","first_name":"Ann","last_name":"Lee",
				"phone_number":null,"birth_date":null,
				"created_at":"2026-12-26T09:00:00Z","updated_at":"2026-12-26T09:00:00Z"
			}`,
		},
		"requires a token": {
			Method: http.MethodGet, Path: currentUserPath,
			WantStatus: http.StatusUnauthorized,
			WantBody:   endpointtest.ErrorBody("UNAUTHENTICATED", "a valid access token is required"),
		},
		"reports a deleted user": {
			Method: http.MethodGet, Path: currentUserPath, Authorization: "Bearer valid",
			Prepare:    getReturns(domain.User{}, domain.ErrUserNotFound),
			WantStatus: http.StatusNotFound,
			WantBody:   endpointtest.ErrorBody("USER_NOT_FOUND", "user not found"),
		},
	}, func(t *testing.T, router httpserver.Router) *mocks.UserQuery {
		users := mocks.NewUserQuery(t)
		authenticate := middleware.Authenticate(func(token string) (uuid.UUID, error) {
			if token != "valid" {
				return uuid.UUID{}, errors.New("invalid token")
			}
			return id, nil
		})
		query.NewHandler(users).RegisterRoutes(router, validator.New(), authenticate)
		return users
	})
}
