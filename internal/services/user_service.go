package services

import (
	"context"

	"golang_twitter/internal/repository"

	"github.com/jackc/pgx/v5"
)

type UserService struct {
	userRepository *repository.UserRepository
}

func NewUserService(userRepository *repository.UserRepository) *UserService {
	return &UserService{
		userRepository: userRepository,
	}
}

func (s *UserService) FindByID(ctx context.Context, id int) (repository.User, error) {
	if id <= 0 {
		return repository.User{}, ErrInvalidUserID
	}

	user, err := s.userRepository.FindByID(ctx, id)
	if err == pgx.ErrNoRows {
		return repository.User{}, ErrUserNotFound
	}

	if err != nil {
		return repository.User{}, err
	}

	return user, nil
}

func (s *UserService) Withdraw(ctx context.Context, id int) error {
	if id <= 0 {
		return ErrInvalidUserID
	}

	if _, err := s.FindByID(ctx, id); err != nil {
		return err
	}

	return s.userRepository.DeactivateByID(ctx, id)
}
