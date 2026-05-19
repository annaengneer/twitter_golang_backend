package services

import (
	"context"
	"errors"

	"golang_twitter/internal/repository"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgconn"
	"golang.org/x/crypto/bcrypt"
)

var (
	ErrEmailAlreadyExists     = errors.New("email already exists")
	ErrEmailCheckFailed       = errors.New("failed to check email")
	ErrPasswordHashFailed     = errors.New("failed to hash password")
	ErrInvalidEmailOrPassword = errors.New("invalid email or password")
)

type AuthService struct {
	userRepository *repository.UserRepository
}

func NewAuthService(userRepository *repository.UserRepository) *AuthService {
	return &AuthService{
		userRepository: userRepository,
	}
}

func (s *AuthService) Signup(ctx context.Context, email string, password string) error {
	_, err := s.userRepository.FindIDByEmail(ctx, email)

	if err == nil {
		return ErrEmailAlreadyExists
	}

	if err != pgx.ErrNoRows {
		return ErrEmailCheckFailed
	}

	hashedPassword, err := bcrypt.GenerateFromPassword(
		[]byte(password),
		bcrypt.DefaultCost,
	)
	if err != nil {
		return ErrPasswordHashFailed
	}

	err = s.userRepository.Create(ctx, email, string(hashedPassword))
	if err != nil {
		var pgErr *pgconn.PgError
		if errors.As(err, &pgErr) && pgErr.Code == "23505" {
			return ErrEmailAlreadyExists
		}

		return err
	}

	return nil
}

func (s *AuthService) Login(ctx context.Context, email string, password string) error {
	hashedPassword, err := s.userRepository.FindPasswordByEmail(ctx, email)

	if err == pgx.ErrNoRows {
		return ErrInvalidEmailOrPassword
	}

	if err != nil {
		return err
	}

	if err := bcrypt.CompareHashAndPassword(
		[]byte(hashedPassword),
		[]byte(password),
	); err != nil {
		return ErrInvalidEmailOrPassword
	}

	return nil
}
