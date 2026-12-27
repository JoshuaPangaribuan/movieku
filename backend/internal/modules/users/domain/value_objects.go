package domain

import (
	"net/mail"
	"regexp"
	"strings"
	"time"
	"unicode"
	"unicode/utf8"
)

const (
	maxEmailLength    = 254
	maxNameLength     = 100
	earliestBirthYear = 1900
)

var internationalPhoneNumber = regexp.MustCompile(`^\+[1-9][0-9]{7,14}$`)

type Email string

func ParseEmail(raw string) (Email, error) {
	email := strings.ToLower(strings.TrimSpace(raw))
	address, err := mail.ParseAddress(email)
	if err != nil || address.Address != email || len(email) > maxEmailLength {
		return "", ErrInvalidEmail
	}
	return Email(email), nil
}

type FirstName string

func ParseFirstName(raw string) (FirstName, error) {
	name := strings.TrimSpace(raw)
	if !isName(name) {
		return "", ErrInvalidFirstName
	}
	return FirstName(name), nil
}

type LastName string

func ParseLastName(raw string) (LastName, error) {
	name := strings.TrimSpace(raw)
	if !isName(name) {
		return "", ErrInvalidLastName
	}
	return LastName(name), nil
}

type PhoneNumber string

func ParsePhoneNumber(raw string) (PhoneNumber, error) {
	if !internationalPhoneNumber.MatchString(raw) {
		return "", ErrInvalidPhoneNumber
	}
	return PhoneNumber(raw), nil
}

type BirthDate struct {
	midnightUTC time.Time
}

func ParseBirthDate(raw string, now time.Time) (BirthDate, error) {
	date, err := time.Parse(time.DateOnly, raw)
	if err != nil || date.Year() < earliestBirthYear || date.After(now) {
		return BirthDate{}, ErrInvalidBirthDate
	}
	return BirthDate{midnightUTC: date}, nil
}

func (d BirthDate) String() string { return d.midnightUTC.Format(time.DateOnly) }

func isName(name string) bool {
	return name != "" &&
		utf8.ValidString(name) &&
		!strings.ContainsFunc(name, unicode.IsControl) &&
		utf8.RuneCountInString(name) <= maxNameLength
}
