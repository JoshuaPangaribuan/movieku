package command_test

import (
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/mock"
	"github.com/stretchr/testify/require"
	"github.com/stretchr/testify/suite"

	"github.com/JoshuaPangaribuan/movieku/internal/modules/users/domain"
	"github.com/JoshuaPangaribuan/movieku/internal/modules/users/interactor/command"
	"github.com/JoshuaPangaribuan/movieku/internal/modules/users/mocks"
	"github.com/JoshuaPangaribuan/movieku/internal/modules/users/usecases"
	"github.com/JoshuaPangaribuan/movieku/internal/pkg/testcase"
)

const refreshToken = "refresh-1"

var accessToken = domain.AccessToken{Value: "access-1", ExpiresAt: time.Date(2026, time.December, 26, 9, 0, 0, 0, time.UTC)}

type SessionCommandSuite struct {
	suite.Suite
}

func TestSessionCommandSuite(t *testing.T) {
	t.Parallel()
	suite.Run(t, new(SessionCommandSuite))
}

func (s *SessionCommandSuite) TestLogin() {
	type testCase struct {
		email   string
		prepare func(*mocks.SessionRepository)
		want    domain.Session
		wantErr error
	}
	start := func(m *mocks.SessionRepository, token string, err error) {
		m.EXPECT().Start(mock.Anything, domain.Email("ann@example.com"), password).Return(token, err)
	}

	testcase.RunParallel(s.T(), map[string]testCase{
		"returns both tokens": {
			email: " Ann@Example.com ",
			prepare: func(m *mocks.SessionRepository) {
				start(m, refreshToken, nil)
				m.EXPECT().IssueAccessToken(mock.Anything, refreshToken).Return(accessToken, nil)
			},
			want: domain.Session{AccessToken: accessToken, RefreshToken: refreshToken},
		},
		"rejects an invalid email": {email: "ann", wantErr: domain.ErrInvalidEmail},
		"reports wrong credentials": {
			email:   "ann@example.com",
			prepare: func(m *mocks.SessionRepository) { start(m, "", domain.ErrInvalidCredentials) },
			wantErr: domain.ErrInvalidCredentials,
		},
		"reports a token failure": {
			email: "ann@example.com",
			prepare: func(m *mocks.SessionRepository) {
				start(m, refreshToken, nil)
				m.EXPECT().IssueAccessToken(mock.Anything, refreshToken).Return(domain.AccessToken{}, errIdentities)
			},
			wantErr: errIdentities,
		},
	}, func(t *testing.T, test testCase) {
		sessions := mocks.NewSessionRepository(t)
		if test.prepare != nil {
			test.prepare(sessions)
		}

		got, err := command.NewSessionCommand(sessions).Login(t.Context(), usecases.LoginInput{Email: test.email, Password: password})

		require.ErrorIs(t, err, test.wantErr)
		assert.Equal(t, test.want, got)
	})
}
