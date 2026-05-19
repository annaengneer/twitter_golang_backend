package services

import "errors"

var (
	ErrEmailAlreadyExists     = errors.New("email already exists")
	ErrEmailCheckFailed       = errors.New("failed to check email")
	ErrPasswordHashFailed     = errors.New("failed to hash password")
	ErrInvalidEmailOrPassword = errors.New("invalid email or password")
)
