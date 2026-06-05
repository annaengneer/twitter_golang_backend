package services

import (
	"context"

	"golang_twitter/internal/repository"

	"github.com/jackc/pgx/v5"
)

type FollowService struct {
	followRepository *repository.FollowRepository
	userRepository   *repository.UserRepository
}

type UserListResult struct {
	Users      []repository.User `json:"users"`
	Pagination Pagination        `json:"pagination"`
}

func NewFollowService(followRepository *repository.FollowRepository, userRepository *repository.UserRepository) *FollowService {
	return &FollowService{
		followRepository: followRepository,
		userRepository:   userRepository,
	}
}

func (s *FollowService) Follow(ctx context.Context, followerID int, followeeID int) error {
	if followeeID <= 0 {
		return ErrInvalidUserID
	}

	if followerID == followeeID {
		return ErrCannotFollowSelf
	}

	if err := s.ensureUserExists(ctx, followeeID); err != nil {
		return err
	}

	return s.followRepository.Create(ctx, followerID, followeeID)
}

func (s *FollowService) Unfollow(ctx context.Context, followerID int, followeeID int) error {
	if followeeID <= 0 {
		return ErrInvalidUserID
	}

	if followerID == followeeID {
		return ErrCannotFollowSelf
	}

	if err := s.ensureUserExists(ctx, followeeID); err != nil {
		return err
	}

	return s.followRepository.Delete(ctx, followerID, followeeID)
}

func (s *FollowService) ListFollowing(ctx context.Context, userID int, page int, limit int) (UserListResult, error) {
	if err := s.validateListInput(ctx, userID, page, limit); err != nil {
		return UserListResult{}, err
	}

	limit = normalizeLimit(limit)
	totalCount, err := s.followRepository.CountFollowing(ctx, userID)
	if err != nil {
		return UserListResult{}, err
	}

	offset := (page - 1) * limit
	users, err := s.followRepository.ListFollowing(ctx, userID, limit, offset)
	if err != nil {
		return UserListResult{}, err
	}

	return newUserListResult(users, page, limit, totalCount), nil
}

func (s *FollowService) ListFollowers(ctx context.Context, userID int, page int, limit int) (UserListResult, error) {
	if err := s.validateListInput(ctx, userID, page, limit); err != nil {
		return UserListResult{}, err
	}

	limit = normalizeLimit(limit)
	totalCount, err := s.followRepository.CountFollowers(ctx, userID)
	if err != nil {
		return UserListResult{}, err
	}

	offset := (page - 1) * limit
	users, err := s.followRepository.ListFollowers(ctx, userID, limit, offset)
	if err != nil {
		return UserListResult{}, err
	}

	return newUserListResult(users, page, limit, totalCount), nil
}

func (s *FollowService) validateListInput(ctx context.Context, userID int, page int, limit int) error {
	if userID <= 0 {
		return ErrInvalidUserID
	}

	if page <= 0 {
		return ErrInvalidPagination
	}

	if limit == 0 {
		limit = defaultTweetListLimit
	}

	if limit <= 0 || limit > maxTweetListLimit {
		return ErrInvalidPagination
	}

	return s.ensureUserExists(ctx, userID)
}

func (s *FollowService) ensureUserExists(ctx context.Context, userID int) error {
	_, err := s.userRepository.FindByID(ctx, userID)
	if err == pgx.ErrNoRows {
		return ErrUserNotFound
	}

	return err
}

func normalizeLimit(limit int) int {
	if limit == 0 {
		return defaultTweetListLimit
	}

	return limit
}

func newUserListResult(users []repository.User, page int, limit int, totalCount int) UserListResult {
	totalPages := 0
	if totalCount > 0 {
		totalPages = (totalCount + limit - 1) / limit
	}

	return UserListResult{
		Users: users,
		Pagination: Pagination{
			CurrentPage: page,
			Limit:       limit,
			TotalCount:  totalCount,
			TotalPages:  totalPages,
			HasNext:     page < totalPages,
			HasPrevious: page > 1,
		},
	}
}
