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
	ID           int       `json:"id"`
	UserID       int       `json:"user_id"`
	Body         string    `json:"body"`
	CreatedAt    time.Time `json:"created_at"`
	LikeCount    int       `json:"like_count"`
	RetweetCount int       `json:"retweet_count"`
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
		SELECT
			t.id,
			t.user_id,
			t.body,
			t.created_at,
			COALESCE(l.like_count, 0),
			COALESCE(r.retweet_count, 0)
		FROM tweets t
		LEFT JOIN (
			SELECT tweet_id, COUNT(*) AS like_count
			FROM likes
			GROUP BY tweet_id
		) l ON l.tweet_id = t.id
		LEFT JOIN (
			SELECT tweet_id, COUNT(*) AS retweet_count
			FROM retweets
			GROUP BY tweet_id
		) r ON r.tweet_id = t.id
		WHERE t.id = $1
		`,
		id,
	).Scan(&tweet.ID, &tweet.UserID, &tweet.Body, &tweet.CreatedAt, &tweet.LikeCount, &tweet.RetweetCount)
	return tweet, err
}

func (r *TweetRepository) List(ctx context.Context, limit int, offset int) ([]Tweet, error) {
	rows, err := r.conn.Query(
		ctx,
		`
		SELECT
			t.id,
			t.user_id,
			t.body,
			t.created_at,
			COALESCE(l.like_count, 0),
			COALESCE(r.retweet_count, 0)
		FROM tweets t
		LEFT JOIN (
			SELECT tweet_id, COUNT(*) AS like_count
			FROM likes
			GROUP BY tweet_id
		) l ON l.tweet_id = t.id
		LEFT JOIN (
			SELECT tweet_id, COUNT(*) AS retweet_count
			FROM retweets
			GROUP BY tweet_id
		) r ON r.tweet_id = t.id
		ORDER BY t.created_at DESC, t.id DESC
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
		if err := rows.Scan(&tweet.ID, &tweet.UserID, &tweet.Body, &tweet.CreatedAt, &tweet.LikeCount, &tweet.RetweetCount); err != nil {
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
