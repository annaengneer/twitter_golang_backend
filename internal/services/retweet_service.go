package services

import (
	"context"

	"golang_twitter/internal/repository"

	"github.com/jackc/pgx/v5"
)

type RetweetService struct {
	retweetRepository *repository.RetweetRepository
	tweetRepository   *repository.TweetRepository
	userRepository    *repository.UserRepository
}

func NewRetweetService(retweetRepository *repository.RetweetRepository, tweetRepository *repository.TweetRepository, userRepository *repository.UserRepository) *RetweetService {
	return &RetweetService{
		retweetRepository: retweetRepository,
		tweetRepository:   tweetRepository,
		userRepository:    userRepository,
	}
}

func (s *RetweetService) Retweet(ctx context.Context, userID int, tweetID int) error {
	if tweetID <= 0 {
		return ErrInvalidTweetID
	}

	if err := s.ensureTweetExists(ctx, tweetID); err != nil {
		return err
	}

	return s.retweetRepository.Create(ctx, userID, tweetID)
}

func (s *RetweetService) Unretweet(ctx context.Context, userID int, tweetID int) error {
	if tweetID <= 0 {
		return ErrInvalidTweetID
	}

	if err := s.ensureTweetExists(ctx, tweetID); err != nil {
		return err
	}

	return s.retweetRepository.Delete(ctx, userID, tweetID)
}

func (s *RetweetService) ListByUserID(ctx context.Context, userID int, page int, limit int) (TweetListResult, error) {
	if userID <= 0 {
		return TweetListResult{}, ErrInvalidUserID
	}

	if page <= 0 {
		return TweetListResult{}, ErrInvalidPagination
	}

	if limit == 0 {
		limit = defaultTweetListLimit
	}

	if limit <= 0 || limit > maxTweetListLimit {
		return TweetListResult{}, ErrInvalidPagination
	}

	if err := s.ensureUserExists(ctx, userID); err != nil {
		return TweetListResult{}, err
	}

	totalCount, err := s.retweetRepository.CountByUserID(ctx, userID)
	if err != nil {
		return TweetListResult{}, err
	}

	offset := (page - 1) * limit
	tweets, err := s.retweetRepository.ListByUserID(ctx, userID, limit, offset)
	if err != nil {
		return TweetListResult{}, err
	}

	totalPages := 0
	if totalCount > 0 {
		totalPages = (totalCount + limit - 1) / limit
	}

	return TweetListResult{
		Tweets: tweets,
		Pagination: Pagination{
			CurrentPage: page,
			Limit:       limit,
			TotalCount:  totalCount,
			TotalPages:  totalPages,
			HasNext:     page < totalPages,
			HasPrevious: page > 1,
		},
	}, nil
}

func (s *RetweetService) ensureTweetExists(ctx context.Context, tweetID int) error {
	_, err := s.tweetRepository.FindByID(ctx, tweetID)
	if err == pgx.ErrNoRows {
		return ErrTweetNotFound
	}

	return err
}

func (s *RetweetService) ensureUserExists(ctx context.Context, userID int) error {
	_, err := s.userRepository.FindByID(ctx, userID)
	if err == pgx.ErrNoRows {
		return ErrUserNotFound
	}

	return err
}
