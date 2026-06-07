package services

import (
	"context"

	"golang_twitter/internal/repository"

	"github.com/jackc/pgx/v5"
)

type BookmarkService struct {
	bookmarkRepository *repository.BookmarkRepository
	tweetRepository    *repository.TweetRepository
}

func NewBookmarkService(bookmarkRepository *repository.BookmarkRepository, tweetRepository *repository.TweetRepository) *BookmarkService {
	return &BookmarkService{
		bookmarkRepository: bookmarkRepository,
		tweetRepository:    tweetRepository,
	}
}

func (s *BookmarkService) Bookmark(ctx context.Context, userID int, tweetID int) error {
	if tweetID <= 0 {
		return ErrInvalidTweetID
	}

	if err := s.ensureTweetExists(ctx, tweetID); err != nil {
		return err
	}

	return s.bookmarkRepository.Create(ctx, userID, tweetID)
}

func (s *BookmarkService) Unbookmark(ctx context.Context, userID int, tweetID int) error {
	if tweetID <= 0 {
		return ErrInvalidTweetID
	}

	if err := s.ensureTweetExists(ctx, tweetID); err != nil {
		return err
	}

	return s.bookmarkRepository.Delete(ctx, userID, tweetID)
}

func (s *BookmarkService) ListByUserID(ctx context.Context, userID int, page int, limit int) (TweetListResult, error) {
	if page <= 0 {
		return TweetListResult{}, ErrInvalidPagination
	}

	if limit == 0 {
		limit = defaultTweetListLimit
	}

	if limit <= 0 || limit > maxTweetListLimit {
		return TweetListResult{}, ErrInvalidPagination
	}

	totalCount, err := s.bookmarkRepository.CountByUserID(ctx, userID)
	if err != nil {
		return TweetListResult{}, err
	}

	offset := (page - 1) * limit
	tweets, err := s.bookmarkRepository.ListByUserID(ctx, userID, limit, offset)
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

func (s *BookmarkService) ensureTweetExists(ctx context.Context, tweetID int) error {
	_, err := s.tweetRepository.FindByID(ctx, tweetID)
	if err == pgx.ErrNoRows {
		return ErrTweetNotFound
	}

	return err
}
