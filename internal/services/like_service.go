package services

import (
	"context"

	"golang_twitter/internal/repository"

	"github.com/jackc/pgx/v5"
)

type LikeService struct {
	likeRepository  *repository.LikeRepository
	tweetRepository *repository.TweetRepository
}

func NewLikeService(likeRepository *repository.LikeRepository, tweetRepository *repository.TweetRepository) *LikeService {
	return &LikeService{
		likeRepository:  likeRepository,
		tweetRepository: tweetRepository,
	}
}

func (s *LikeService) Like(ctx context.Context, userID int, tweetID int) error {
	if tweetID <= 0 {
		return ErrInvalidTweetID
	}

	if err := s.ensureTweetExists(ctx, tweetID); err != nil {
		return err
	}

	return s.likeRepository.Create(ctx, userID, tweetID)
}

func (s *LikeService) Unlike(ctx context.Context, userID int, tweetID int) error {
	if tweetID <= 0 {
		return ErrInvalidTweetID
	}

	if err := s.ensureTweetExists(ctx, tweetID); err != nil {
		return err
	}

	return s.likeRepository.Delete(ctx, userID, tweetID)
}

func (s *LikeService) ensureTweetExists(ctx context.Context, tweetID int) error {
	_, err := s.tweetRepository.FindByID(ctx, tweetID)
	if err == pgx.ErrNoRows {
		return ErrTweetNotFound
	}

	return err
}
