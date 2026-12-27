package domain

import "github.com/JoshuaPangaribuan/movieku/internal/pkg/apperror"

var (
	ErrUserNotFound           = apperror.NotFound("USER_NOT_FOUND", "user not found")
	ErrEmailAlreadyRegistered = apperror.Conflict("USER_EMAIL_ALREADY_REGISTERED", "an account with this email already exists")
	ErrPasswordRejected       = apperror.Invalid("USER_PASSWORD_REJECTED", "password does not meet the password policy")

	ErrInvalidCredentials = apperror.Unauthenticated("USER_INVALID_CREDENTIALS", "email or password is incorrect")
	ErrSessionEnded       = apperror.Unauthenticated("USER_SESSION_ENDED", "session has ended, log in again")

	ErrInvalidEmail       = apperror.Invalid("USER_INVALID_EMAIL", "email must be a valid address of at most 254 characters")
	ErrInvalidFirstName   = apperror.Invalid("USER_INVALID_FIRST_NAME", "first_name must be between 1 and 100 characters")
	ErrInvalidLastName    = apperror.Invalid("USER_INVALID_LAST_NAME", "last_name must be between 1 and 100 characters")
	ErrInvalidPhoneNumber = apperror.Invalid("USER_INVALID_PHONE_NUMBER", "phone_number must be in international format, such as +6281234567890")
	ErrInvalidBirthDate   = apperror.Invalid("USER_INVALID_BIRTH_DATE", "birth_date must be a past date formatted as YYYY-MM-DD, no earlier than 1900-01-01")
)
