package command

import (
	"context"
	"time"
	"uuid"

	"github.com/JoshuaPangaribuan/movieku/internal/modules/users/domain"
	"github.com/JoshuaPangaribuan/movieku/internal/modules/users/usecases"
	"github.com/JoshuaPangaribuan/movieku/internal/pkg/apperror"
)

func (c *UserCommand) Register(ctx context.Context, input usecases.RegisterInput) (uuid.UUID, error) {
	profile, err := profileFrom(input, time.Now())
	if err != nil {
		return uuid.UUID{}, apperror.Trace(err)
	}
	return c.users.Register(ctx, profile, input.Password)
}

func profileFrom(input usecases.RegisterInput, now time.Time) (domain.Profile, error) {
	var profile domain.Profile
	var err error

	if profile.Email, err = domain.ParseEmail(input.Email); err != nil {
		return domain.Profile{}, err
	}
	if profile.FirstName, err = domain.ParseFirstName(input.FirstName); err != nil {
		return domain.Profile{}, err
	}
	if profile.LastName, err = domain.ParseLastName(input.LastName); err != nil {
		return domain.Profile{}, err
	}
	if input.PhoneNumber != nil {
		phoneNumber, err := domain.ParsePhoneNumber(*input.PhoneNumber)
		if err != nil {
			return domain.Profile{}, err
		}
		profile.PhoneNumber = &phoneNumber
	}
	if input.BirthDate != nil {
		birthDate, err := domain.ParseBirthDate(*input.BirthDate, now)
		if err != nil {
			return domain.Profile{}, err
		}
		profile.BirthDate = &birthDate
	}
	return profile, nil
}
