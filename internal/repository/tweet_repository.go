package repository

import (
	"context"

	"github.com/jackc/pgx/v5"
)

type TweetRepository struct {
	conn *pgx.Conn
}

func NewTweetRepository(conn *pgx.Conn) *TweetRepository {
	return &TweetRepository{
		conn: conn,
	}
}

func (r *TweetRepository) Create(ctx context.Context, userID int, body string) error {
	_, err := r.conn.Exec(
		ctx,
		"INSERT INTO tweets (user_id, body) VALUES ($1, $2)",
		userID,
		body,
	)
	return err
}
