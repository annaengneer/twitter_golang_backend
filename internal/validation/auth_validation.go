package validation

import (
	"errors"
	"regexp"
)

var (
	ErrEmailRequired            = errors.New("email is required")
	ErrPasswordRequired         = errors.New("password is required")
	ErrPasswordTooShort         = errors.New("password must be at least 8 characters")
	ErrInvalidEmailFormat       = errors.New("invalid email format")
	ErrPasswordMissingLowercase = errors.New("password must contain at least one lowercase letter")
	ErrPasswordMissingUppercase = errors.New("password must contain at least one uppercase letter")
	ErrPasswordMissingNumber    = errors.New("password must contain at least one number")
	ErrPasswordMissingSymbol    = errors.New("password must contain at least one symbol: ! ? - _")
)

var (
	emailRegex     = regexp.MustCompile(`^[^\s@]+@[^\s@]+\.[^\s@]+$`)
	lowercaseRegex = regexp.MustCompile(`[a-z]`)
	uppercaseRegex = regexp.MustCompile(`[A-Z]`)
	numberRegex    = regexp.MustCompile(`[0-9]`)
	symbolRegex    = regexp.MustCompile(`[!?_-]`)
)

func ValidateSignup(email string, password string) error {
	if email == "" {
		return ErrEmailRequired
	}

	if password == "" {
		return ErrPasswordRequired
	}

	if len(password) < 8 {
		return ErrPasswordTooShort
	}

	if !emailRegex.MatchString(email) {
		return ErrInvalidEmailFormat
	}

	if !lowercaseRegex.MatchString(password) {
		return ErrPasswordMissingLowercase
	}

	if !uppercaseRegex.MatchString(password) {
		return ErrPasswordMissingUppercase
	}

	if !numberRegex.MatchString(password) {
		return ErrPasswordMissingNumber
	}

	if !symbolRegex.MatchString(password) {
		return ErrPasswordMissingSymbol
	}

	return nil
}
