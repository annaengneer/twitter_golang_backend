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
