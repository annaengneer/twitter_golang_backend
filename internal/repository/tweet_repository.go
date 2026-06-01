package repository

import (
	"context"
	"time"

	"github.com/jackc/pgx/v5"
)

type TweetRepository struct {
	conn *pgx.Conn
}

type Tweet struct {
	ID        int       `json:"id"`
	UserID    int       `json:"user_id"`
	Body      string    `json:"body"`
	CreatedAt time.Time `json:"created_at"`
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

func (r *TweetRepository) FindByID(ctx context.Context, id int) (Tweet, error) {
	var tweet Tweet
	err := r.conn.QueryRow(
		ctx,
		`
		SELECT id, user_id, body, created_at
		FROM tweets
		WHERE id = $1
		`,
		id,
	).Scan(&tweet.ID, &tweet.UserID, &tweet.Body, &tweet.CreatedAt)
	return tweet, err
}

func (r *TweetRepository) List(ctx context.Context, limit int, offset int) ([]Tweet, error) {
	rows, err := r.conn.Query(
		ctx,
		`
		SELECT id, user_id, body, created_at
		FROM tweets
		ORDER BY created_at DESC, id DESC
		LIMIT $1 OFFSET $2
		`,
		limit,
		offset,
	)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	tweets := make([]Tweet, 0)
	for rows.Next() {
		var tweet Tweet
		if err := rows.Scan(&tweet.ID, &tweet.UserID, &tweet.Body, &tweet.CreatedAt); err != nil {
			return nil, err
		}

		tweets = append(tweets, tweet)
	}

	if err := rows.Err(); err != nil {
		return nil, err
	}

	return tweets, nil
}

func (r *TweetRepository) Count(ctx context.Context) (int, error) {
	var count int
	err := r.conn.QueryRow(ctx, "SELECT COUNT(*) FROM tweets").Scan(&count)
	return count, err
}
