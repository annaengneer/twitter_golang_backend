package repository

import (
	"context"

	"github.com/jackc/pgx/v5"
)

type FollowRepository struct {
	conn *pgx.Conn
}

func NewFollowRepository(conn *pgx.Conn) *FollowRepository {
	return &FollowRepository{
		conn: conn,
	}
}

func (r *FollowRepository) Create(ctx context.Context, followerID int, followeeID int) error {
	_, err := r.conn.Exec(
		ctx,
		`
		INSERT INTO follows (follower_id, followee_id)
		VALUES ($1, $2)
		ON CONFLICT (follower_id, followee_id) DO NOTHING
		`,
		followerID,
		followeeID,
	)
	return err
}

func (r *FollowRepository) Delete(ctx context.Context, followerID int, followeeID int) error {
	_, err := r.conn.Exec(
		ctx,
		"DELETE FROM follows WHERE follower_id = $1 AND followee_id = $2",
		followerID,
		followeeID,
	)
	return err
}

func (r *FollowRepository) ListFollowing(ctx context.Context, userID int, limit int, offset int) ([]User, error) {
	rows, err := r.conn.Query(
		ctx,
		`
		SELECT u.id, u.email, u.is_active, u.created_at
		FROM follows f
		INNER JOIN users u ON u.id = f.followee_id
		WHERE f.follower_id = $1
		ORDER BY f.created_at DESC, f.id DESC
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

	users := make([]User, 0)
	for rows.Next() {
		var user User
		if err := rows.Scan(&user.ID, &user.Email, &user.IsActive, &user.CreatedAt); err != nil {
			return nil, err
		}

		users = append(users, user)
	}

	if err := rows.Err(); err != nil {
		return nil, err
	}

	return users, nil
}

func (r *FollowRepository) CountFollowing(ctx context.Context, userID int) (int, error) {
	var count int
	err := r.conn.QueryRow(ctx, "SELECT COUNT(*) FROM follows WHERE follower_id = $1", userID).Scan(&count)
	return count, err
}

func (r *FollowRepository) ListFollowers(ctx context.Context, userID int, limit int, offset int) ([]User, error) {
	rows, err := r.conn.Query(
		ctx,
		`
		SELECT u.id, u.email, u.is_active, u.created_at
		FROM follows f
		INNER JOIN users u ON u.id = f.follower_id
		WHERE f.followee_id = $1
		ORDER BY f.created_at DESC, f.id DESC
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

	users := make([]User, 0)
	for rows.Next() {
		var user User
		if err := rows.Scan(&user.ID, &user.Email, &user.IsActive, &user.CreatedAt); err != nil {
			return nil, err
		}

		users = append(users, user)
	}

	if err := rows.Err(); err != nil {
		return nil, err
	}

	return users, nil
}

func (r *FollowRepository) CountFollowers(ctx context.Context, userID int) (int, error) {
	var count int
	err := r.conn.QueryRow(ctx, "SELECT COUNT(*) FROM follows WHERE followee_id = $1", userID).Scan(&count)
	return count, err
}
