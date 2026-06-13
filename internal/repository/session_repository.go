package repository

import (
	"context"
	"strconv"
	"time"

	"github.com/redis/go-redis/v9"
)

type SessionRepository struct {
	client *redis.Client
}

func NewSessionRepository(client *redis.Client) *SessionRepository {
	return &SessionRepository{
		client: client,
	}
}

func (r *SessionRepository) Create(ctx context.Context, sessionID string, userID int, ttl time.Duration) error {
	return r.client.Set(ctx, sessionID, strconv.Itoa(userID), ttl).Err()
}

func (r *SessionRepository) FindUserID(ctx context.Context, sessionID string) (int, error) {
	value, err := r.client.Get(ctx, sessionID).Result()
	if err != nil {
		return 0, err
	}

	userID, err := strconv.Atoi(value)
	if err != nil {
		return 0, err
	}

	return userID, nil
}

func (r *SessionRepository) Delete(ctx context.Context, sessionID string) error {
	return r.client.Del(ctx, sessionID).Err()
}
