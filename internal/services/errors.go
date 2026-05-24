package services

import "errors"

var (
	ErrEmailAlreadyExists     = errors.New("email already exists")
	ErrEmailCheckFailed       = errors.New("failed to check email")
	ErrPasswordHashFailed     = errors.New("failed to hash password")
	ErrActivationMailFailed   = errors.New("failed to send activation mail")
	ErrInvalidActivationToken = errors.New("invalid activation token")
	ErrInvalidEmailOrPassword = errors.New("invalid email or password")
	ErrUserNotActivated       = errors.New("user is not activated")
)
