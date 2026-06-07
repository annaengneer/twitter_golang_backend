package repository

import (
	"context"

	"github.com/jackc/pgx/v5"
)

type BookmarkRepository struct {
	conn *pgx.Conn
}

func NewBookmarkRepository(conn *pgx.Conn) *BookmarkRepository {
	return &BookmarkRepository{
		conn: conn,
	}
}

func (r *BookmarkRepository) Create(ctx context.Context, userID int, tweetID int) error {
	_, err := r.conn.Exec(
		ctx,
		`
		INSERT INTO bookmarks (user_id, tweet_id)
		VALUES ($1, $2)
		ON CONFLICT (user_id, tweet_id) DO NOTHING
		`,
		userID,
		tweetID,
	)
	return err
}

func (r *BookmarkRepository) Delete(ctx context.Context, userID int, tweetID int) error {
	_, err := r.conn.Exec(
		ctx,
		"DELETE FROM bookmarks WHERE user_id = $1 AND tweet_id = $2",
		userID,
		tweetID,
	)
	return err
}

func (r *BookmarkRepository) ListByUserID(ctx context.Context, userID int, limit int, offset int) ([]Tweet, error) {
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
		FROM bookmarks b
		INNER JOIN tweets t ON t.id = b.tweet_id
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
		WHERE b.user_id = $1
		ORDER BY b.created_at DESC, b.id DESC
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

func (r *BookmarkRepository) CountByUserID(ctx context.Context, userID int) (int, error) {
	var count int
	err := r.conn.QueryRow(ctx, "SELECT COUNT(*) FROM bookmarks WHERE user_id = $1", userID).Scan(&count)
	return count, err
}
