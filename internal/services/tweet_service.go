package services

import (
	"context"
	"strings"
	"unicode/utf8"

	"golang_twitter/internal/repository"

	"github.com/jackc/pgx/v5"
)

const maxTweetBodyLength = 140
const defaultTweetListLimit = 20
const maxTweetListLimit = 100

type TweetService struct {
	tweetRepository *repository.TweetRepository
}

type TweetListResult struct {
	Tweets     []repository.Tweet `json:"tweets"`
	Pagination Pagination         `json:"pagination"`
}

type Pagination struct {
	CurrentPage int  `json:"current_page"`
	Limit       int  `json:"limit"`
	TotalCount  int  `json:"total_count"`
	TotalPages  int  `json:"total_pages"`
	HasNext     bool `json:"has_next"`
	HasPrevious bool `json:"has_previous"`
}

func NewTweetService(tweetRepository *repository.TweetRepository) *TweetService {
	return &TweetService{
		tweetRepository: tweetRepository,
	}
}

func (s *TweetService) Create(ctx context.Context, userID int, body string) (string, error) {
	body = strings.TrimSpace(body)
	if body == "" {
		return "", ErrTweetBodyRequired
	}

	if utf8.RuneCountInString(body) > maxTweetBodyLength {
		return "", ErrTweetBodyTooLong
	}

	if err := s.tweetRepository.Create(ctx, userID, body); err != nil {
		return "", err
	}

	return body, nil
}

func (s *TweetService) FindByID(ctx context.Context, id int) (repository.Tweet, error) {
	if id <= 0 {
		return repository.Tweet{}, ErrInvalidTweetID
	}

	tweet, err := s.tweetRepository.FindByID(ctx, id)
	if err == pgx.ErrNoRows {
		return repository.Tweet{}, ErrTweetNotFound
	}

	if err != nil {
		return repository.Tweet{}, err
	}

	return tweet, nil
}

func (s *TweetService) List(ctx context.Context, page int, limit int) (TweetListResult, error) {
	if page <= 0 {
		return TweetListResult{}, ErrInvalidPagination
	}

	if limit == 0 {
		limit = defaultTweetListLimit
	}

	if limit <= 0 || limit > maxTweetListLimit {
		return TweetListResult{}, ErrInvalidPagination
	}

	totalCount, err := s.tweetRepository.Count(ctx)
	if err != nil {
		return TweetListResult{}, err
	}

	offset := (page - 1) * limit
	tweets, err := s.tweetRepository.List(ctx, limit, offset)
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
