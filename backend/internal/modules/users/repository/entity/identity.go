package entity

import (
	"fmt"
	"time"
	"uuid"

	"github.com/JoshuaPangaribuan/movieku/internal/modules/users/domain"
)

type Identity struct {
	ID        string    `json:"id"`
	Traits    Traits    `json:"traits"`
	CreatedAt time.Time `json:"created_at"`
	UpdatedAt time.Time `json:"updated_at"`
}

type Traits struct {
	Email       string  `json:"email"`
	Name        Name    `json:"name"`
	PhoneNumber *string `json:"phone_number,omitempty"`
	BirthDate   *string `json:"birth_date,omitempty"`
}

type Name struct {
	First string `json:"first"`
	Last  string `json:"last"`
}

func NewTraits(profile domain.Profile) Traits {
	traits := Traits{
		Email: string(profile.Email),
		Name:  Name{First: string(profile.FirstName), Last: string(profile.LastName)},
	}
	if profile.PhoneNumber != nil {
		traits.PhoneNumber = new(string(*profile.PhoneNumber))
	}
	if profile.BirthDate != nil {
		traits.BirthDate = new(profile.BirthDate.String())
	}
	return traits
}

func (i Identity) UserID() (uuid.UUID, error) {
	id, err := uuid.Parse(i.ID)
	if err != nil {
		return uuid.UUID{}, fmt.Errorf("identity id: %w", err)
	}
	return id, nil
}

func (i Identity) User() (domain.User, error) {
	id, err := i.UserID()
	if err != nil {
		return domain.User{}, err
	}
	profile := domain.Profile{
		Email:     domain.Email(i.Traits.Email),
		FirstName: domain.FirstName(i.Traits.Name.First),
		LastName:  domain.LastName(i.Traits.Name.Last),
	}
	if i.Traits.PhoneNumber != nil {
		profile.PhoneNumber = new(domain.PhoneNumber(*i.Traits.PhoneNumber))
	}
	if i.Traits.BirthDate != nil {
		birthDate, err := domain.ParseBirthDate(*i.Traits.BirthDate, time.Now())
		if err != nil {
			return domain.User{}, fmt.Errorf("identity %s has an unusable birth date", i.ID)
		}
		profile.BirthDate = &birthDate
	}
	return domain.User{ID: id, Profile: profile, CreatedAt: i.CreatedAt, UpdatedAt: i.UpdatedAt}, nil
}
