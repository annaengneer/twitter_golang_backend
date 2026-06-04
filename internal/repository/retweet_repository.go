package repository

import (
	"context"

	"github.com/jackc/pgx/v5"
)

type RetweetRepository struct {
	conn *pgx.Conn
}

func NewRetweetRepository(conn *pgx.Conn) *RetweetRepository {
	return &RetweetRepository{
		conn: conn,
	}
}

func (r *RetweetRepository) Create(ctx context.Context, userID int, tweetID int) error {
	_, err := r.conn.Exec(
		ctx,
		`
		INSERT INTO retweets (user_id, tweet_id)
		VALUES ($1, $2)
		ON CONFLICT (user_id, tweet_id) DO NOTHING
		`,
		userID,
		tweetID,
	)
	return err
}

func (r *RetweetRepository) Delete(ctx context.Context, userID int, tweetID int) error {
	_, err := r.conn.Exec(
		ctx,
		"DELETE FROM retweets WHERE user_id = $1 AND tweet_id = $2",
		userID,
		tweetID,
	)
	return err
}

func (r *RetweetRepository) ListByUserID(ctx context.Context, userID int, limit int, offset int) ([]Tweet, error) {
	rows, err := r.conn.Query(
		ctx,
		`
		SELECT
			t.id,
			t.user_id,
			t.body,
			t.created_at,
			COALESCE(l.like_count, 0),
			COALESCE(rt.retweet_count, 0)
		FROM retweets r
		INNER JOIN tweets t ON t.id = r.tweet_id
		LEFT JOIN (
			SELECT tweet_id, COUNT(*) AS like_count
			FROM likes
			GROUP BY tweet_id
		) l ON l.tweet_id = t.id
		LEFT JOIN (
			SELECT tweet_id, COUNT(*) AS retweet_count
			FROM retweets
			GROUP BY tweet_id
		) rt ON rt.tweet_id = t.id
		WHERE r.user_id = $1
		ORDER BY r.created_at DESC, r.id DESC
		LIMIT $2 OFFSET $3
		`,
		userID,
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

func (r *RetweetRepository) CountByUserID(ctx context.Context, userID int) (int, error) {
	var count int
	err := r.conn.QueryRow(ctx, "SELECT COUNT(*) FROM retweets WHERE user_id = $1", userID).Scan(&count)
	return count, err
}
