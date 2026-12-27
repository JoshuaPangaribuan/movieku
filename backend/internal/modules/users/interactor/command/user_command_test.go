package command_test

import (
	"errors"
	"testing"
	"time"
	"uuid"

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

const password = "correct horse"

var errIdentities = errors.New("identities failed")

type UserCommandSuite struct {
	suite.Suite
}

func TestUserCommandSuite(t *testing.T) {
	t.Parallel()
	suite.Run(t, new(UserCommandSuite))
}

func (s *UserCommandSuite) TestRegister() {
	type testCase struct {
		input         usecases.RegisterInput
		wantProfile   *domain.Profile
		repositoryErr error
		wantErr       error
	}
	birthDate, err := domain.ParseBirthDate("1990-01-31", time.Now())
	s.Require().NoError(err)
	required := domain.Profile{Email: "ann@example.com", FirstName: "Ann", LastName: "Lee"}
	complete := required
	complete.PhoneNumber = new(domain.PhoneNumber("+6281234567890"))
	complete.BirthDate = &birthDate

	testcase.RunParallel(s.T(), map[string]testCase{
		"registers without optional fields": {input: validInput(), wantProfile: &required},
		"registers with optional fields": {
			input: inputWith(func(i *usecases.RegisterInput) {
				i.PhoneNumber, i.BirthDate = new("+6281234567890"), new("1990-01-31")
			}),
			wantProfile: &complete,
		},
		"rejects an invalid email": {
			input:   inputWith(func(i *usecases.RegisterInput) { i.Email = "ann" }),
			wantErr: domain.ErrInvalidEmail,
		},
		"rejects a blank first name": {
			input:   inputWith(func(i *usecases.RegisterInput) { i.FirstName = " " }),
			wantErr: domain.ErrInvalidFirstName,
		},
		"rejects a blank last name": {
			input:   inputWith(func(i *usecases.RegisterInput) { i.LastName = " " }),
			wantErr: domain.ErrInvalidLastName,
		},
		"rejects an invalid phone number": {
			input:   inputWith(func(i *usecases.RegisterInput) { i.PhoneNumber = new("0812") }),
			wantErr: domain.ErrInvalidPhoneNumber,
		},
		"rejects a future birth date": {
			input:   inputWith(func(i *usecases.RegisterInput) { i.BirthDate = new("9999-01-01") }),
			wantErr: domain.ErrInvalidBirthDate,
		},
		"reports a registration failure": {
			input: validInput(), wantProfile: &required, repositoryErr: errIdentities, wantErr: errIdentities,
		},
	}, func(t *testing.T, test testCase) {
		users := mocks.NewUserRepository(t)
		id := uuid.New()
		if test.wantProfile != nil {
			users.EXPECT().Register(mock.Anything, *test.wantProfile, password).Return(id, test.repositoryErr)
		}

		got, err := command.NewUserCommand(users).Register(t.Context(), test.input)

		require.ErrorIs(t, err, test.wantErr)
		if test.wantErr == nil {
			assert.Equal(t, id, got)
		}
	})
}

func validInput() usecases.RegisterInput {
	return usecases.RegisterInput{Email: " Ann@example.com ", Password: password, FirstName: " Ann ", LastName: "Lee"}
}

func inputWith(change func(*usecases.RegisterInput)) usecases.RegisterInput {
	input := validInput()
	change(&input)
	return input
}
