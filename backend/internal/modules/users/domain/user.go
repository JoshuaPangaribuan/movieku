package domain

import (
	"time"
	"uuid"
)

type Profile struct {
	Email       Email
	FirstName   FirstName
	LastName    LastName
	PhoneNumber *PhoneNumber
	BirthDate   *BirthDate
}

type User struct {
	ID        uuid.UUID
	Profile   Profile
	CreatedAt time.Time
	UpdatedAt time.Time
}
