package services

import (
	"context"
	"crypto/rand"
	"encoding/hex"
	"errors"

	"golang_twitter/internal/repository"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgconn"
	"golang.org/x/crypto/bcrypt"
)

type AuthService struct {
	userRepository   *repository.UserRepository
	activationMailer ActivationMailer
}

func NewAuthService(userRepository *repository.UserRepository, activationMailer ActivationMailer) *AuthService {
	return &AuthService{
		userRepository:   userRepository,
		activationMailer: activationMailer,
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

	activationToken, err := generateActivationToken()
	if err != nil {
		return err
	}

	err = s.userRepository.Create(ctx, email, string(hashedPassword), activationToken)
	if err != nil {
		var pgErr *pgconn.PgError
		if errors.As(err, &pgErr) && pgErr.Code == "23505" {
			return ErrEmailAlreadyExists
		}

		return err
	}

	if err := s.activationMailer.SendActivationMail(ctx, email, activationToken); err != nil {
		return ErrActivationMailFailed
	}

	return nil
}

func generateActivationToken() (string, error) {
	tokenBytes := make([]byte, 32)
	if _, err := rand.Read(tokenBytes); err != nil {
		return "", err
	}

	return hex.EncodeToString(tokenBytes), nil
}

func (s *AuthService) Activate(ctx context.Context, activationToken string) error {
	if activationToken == "" {
		return ErrInvalidActivationToken
	}

	if _, err := s.userRepository.FindIDByActivationToken(ctx, activationToken); err != nil {
		if err == pgx.ErrNoRows {
			return ErrInvalidActivationToken
		}

		return err
	}

	return s.userRepository.ActivateByToken(ctx, activationToken)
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

	isActive, err := s.userRepository.FindIsActiveByEmail(ctx, email)
	if err != nil {
		return err
	}

	if !isActive {
		return ErrUserNotActivated
	}

	return nil
}
