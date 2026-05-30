package services

import (
	"context"
	"strings"
	"unicode/utf8"

	"golang_twitter/internal/repository"
)

const maxTweetBodyLength = 140

type TweetService struct {
	tweetRepository *repository.TweetRepository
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
