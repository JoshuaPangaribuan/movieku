package repository_test

import (
	"io"
	"net/http"
	"net/http/httptest"
	"net/url"
	"testing"
	"time"
	"uuid"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"github.com/stretchr/testify/suite"

	"github.com/JoshuaPangaribuan/movieku/internal/modules/users/domain"
	"github.com/JoshuaPangaribuan/movieku/internal/modules/users/repository"
	"github.com/JoshuaPangaribuan/movieku/internal/pkg/apperror"
	"github.com/JoshuaPangaribuan/movieku/internal/pkg/testcase"
)

const (
	userID       = "0198c0de-0000-7000-8000-000000000001"
	identityBody = `{
		"id":"` + userID + `","state":"active",
		"traits":{"email":"ann@example.com","name":{"first":"Ann","last":"Lee"},"phone_number":"+6281234567890","birth_date":"1990-01-31"},
		"created_at":"2026-12-26T00:43:43Z","updated_at":"2026-12-26T00:43:44Z"
	}`
)

type answer struct {
	status int
	body   string
}

type IdentitiesSuite struct {
	suite.Suite
}

func TestIdentitiesSuite(t *testing.T) {
	t.Parallel()
	suite.Run(t, new(IdentitiesSuite))
}

func completeProfile(t *testing.T) domain.Profile {
	t.Helper()
	birthDate, err := domain.ParseBirthDate("1990-01-31", time.Now())
	require.NoError(t, err)
	return domain.Profile{
		Email: "ann@example.com", FirstName: "Ann", LastName: "Lee",
		PhoneNumber: new(domain.PhoneNumber("+6281234567890")), BirthDate: &birthDate,
	}
}

func (s *IdentitiesSuite) TestRegister() {
	type testCase struct {
		start      answer
		submit     answer
		wantCode   string
		wantFields []apperror.FieldError
	}
	started := answer{http.StatusOK, `{"id":"flow-1"}`}

	testcase.RunParallel(s.T(), map[string]testCase{
		"returns the identity id": {start: started, submit: answer{http.StatusOK, `{"identity":` + identityBody + `}`}},
		"recognises a duplicate email": {
			start: started, submit: answer{http.StatusBadRequest, `{"ui":{"messages":[{"id":4000007,"text":"exists"}]}}`},
			wantCode: "USER_EMAIL_ALREADY_REGISTERED",
		},
		"passes on password policy problems": {
			start: started, submit: answer{http.StatusBadRequest, `{"ui":{"nodes":[
				{"attributes":{"name":"password"},"messages":[{"id":4000034,"text":"found in data breaches"}]}]}}`},
			wantCode:   "USER_PASSWORD_REJECTED",
			wantFields: []apperror.FieldError{{Field: "password", Message: "found in data breaches"}},
		},
		"treats other rejections as internal": {
			start: started, submit: answer{http.StatusBadRequest, `{"ui":{"nodes":[
				{"attributes":{"name":"traits.email"},"messages":[{"id":4000001,"text":"bad"}]}]}}`},
			wantCode: "INTERNAL_ERROR",
		},
		"reports an outage when starting":   {start: answer{http.StatusBadGateway, ``}, wantCode: "IDENTITY_SERVICE_UNAVAILABLE"},
		"reports an outage when submitting": {start: started, submit: answer{http.StatusServiceUnavailable, ``}, wantCode: "IDENTITY_SERVICE_UNAVAILABLE"},
		"reports an unreadable answer":      {start: answer{http.StatusOK, `<html>`}, wantCode: "IDENTITY_SERVICE_UNAVAILABLE"},
	}, func(t *testing.T, test testCase) {
		service := http.NewServeMux()
		service.HandleFunc("GET /self-service/registration/api", respond(test.start))
		service.HandleFunc("POST /self-service/registration", func(w http.ResponseWriter, r *http.Request) {
			body, _ := io.ReadAll(r.Body)
			assert.Equal(t, "flow-1", r.URL.Query().Get("flow"))
			assert.JSONEq(t, `{"method":"password","password":"correct horse","traits":{
				"email":"ann@example.com","name":{"first":"Ann","last":"Lee"},
				"phone_number":"+6281234567890","birth_date":"1990-01-31"}}`, string(body))
			respond(test.submit)(w, r)
		})

		id, err := identities(t, service).Register(t.Context(), completeProfile(t), "correct horse")

		if test.wantCode != "" {
			require.Error(t, err)
			assert.Equal(t, test.wantCode, apperror.From(err).Code)
			assert.Equal(t, test.wantFields, apperror.From(err).Fields)
			return
		}
		require.NoError(t, err)
		assert.Equal(t, userID, id.String())
	})
}

func (s *IdentitiesSuite) TestGet() {
	type testCase struct {
		answer   answer
		wantCode string
	}

	testcase.RunParallel(s.T(), map[string]testCase{
		"returns the user":          {answer: answer{http.StatusOK, identityBody}},
		"reports a missing user":    {answer: answer{http.StatusNotFound, `{}`}, wantCode: "USER_NOT_FOUND"},
		"reports an outage":         {answer: answer{http.StatusInternalServerError, `{}`}, wantCode: "IDENTITY_SERVICE_UNAVAILABLE"},
		"treats refusal as a fault": {answer: answer{http.StatusForbidden, `{}`}, wantCode: "INTERNAL_ERROR"},
	}, func(t *testing.T, test testCase) {
		service := http.NewServeMux()
		service.HandleFunc("GET /admin/identities/"+userID, respond(test.answer))

		user, err := identities(t, service).Get(t.Context(), uuid.MustParse(userID))

		if test.wantCode != "" {
			require.Error(t, err)
			assert.Equal(t, test.wantCode, apperror.From(err).Code)
			return
		}
		require.NoError(t, err)
		assert.Equal(t, domain.User{
			ID: uuid.MustParse(userID), Profile: completeProfile(t),
			CreatedAt: time.Date(2026, time.December, 26, 0, 43, 43, 0, time.UTC),
			UpdatedAt: time.Date(2026, time.December, 26, 0, 43, 44, 0, time.UTC),
		}, user)
	})
}

func (s *IdentitiesSuite) TestUnreachableServiceIsUnavailable() {
	server := httptest.NewServer(http.NotFoundHandler())
	address, err := url.Parse(server.URL)
	s.Require().NoError(err)
	server.Close()

	_, err = repository.NewIdentities(http.DefaultClient, address, address).Get(s.T().Context(), uuid.New())

	s.Equal(apperror.KindUnavailable, apperror.From(err).Kind)
}

func identities(t *testing.T, service http.Handler) *repository.Identities {
	t.Helper()
	server := httptest.NewServer(service)
	t.Cleanup(server.Close)
	address, err := url.Parse(server.URL)
	require.NoError(t, err)
	return repository.NewIdentities(server.Client(), address, address)
}

func respond(with answer) http.HandlerFunc {
	return func(w http.ResponseWriter, _ *http.Request) {
		w.WriteHeader(with.status)
		_, _ = io.WriteString(w, with.body)
	}
}
