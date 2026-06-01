package repository

import (
	"context"

	"github.com/jackc/pgx/v5"
)

type LikeRepository struct {
	conn *pgx.Conn
}

func NewLikeRepository(conn *pgx.Conn) *LikeRepository {
	return &LikeRepository{
		conn: conn,
	}
}

func (r *LikeRepository) Create(ctx context.Context, userID int, tweetID int) error {
	_, err := r.conn.Exec(
		ctx,
		`
		INSERT INTO likes (user_id, tweet_id)
		VALUES ($1, $2)
		ON CONFLICT (user_id, tweet_id) DO NOTHING
		`,
		userID,
		tweetID,
	)
	return err
}

func (r *LikeRepository) Delete(ctx context.Context, userID int, tweetID int) error {
	_, err := r.conn.Exec(
		ctx,
		"DELETE FROM likes WHERE user_id = $1 AND tweet_id = $2",
		userID,
		tweetID,
	)
	return err
}
