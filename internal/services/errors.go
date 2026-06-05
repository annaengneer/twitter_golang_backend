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
	ErrInvalidSession         = errors.New("invalid session")
	ErrTweetBodyRequired      = errors.New("tweet body is required")
	ErrTweetBodyTooLong       = errors.New("tweet body must be at most 140 characters")
	ErrInvalidPagination      = errors.New("invalid pagination")
	ErrInvalidTweetID         = errors.New("invalid tweet id")
	ErrTweetNotFound          = errors.New("tweet not found")
	ErrInvalidUserID          = errors.New("invalid user id")
	ErrUserNotFound           = errors.New("user not found")
	ErrCannotFollowSelf       = errors.New("cannot follow yourself")
)
