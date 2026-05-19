package repository

import (
	"context"

	"github.com/jackc/pgx/v5"
)

type UserRepository struct {
	conn *pgx.Conn
}

func NewUserRepository(conn *pgx.Conn) *UserRepository {
	return &UserRepository{
		conn: conn,
	}
}

func (r *UserRepository) FindIDByEmail(ctx context.Context, email string) (int, error) {
	var id int
	err := r.conn.QueryRow(ctx, "SELECT id FROM users WHERE email = $1", email).Scan(&id)
	return id, err
}

func (r *UserRepository) FindPasswordByEmail(ctx context.Context, email string) (string, error) {
	var password string
	err := r.conn.QueryRow(ctx, "SELECT password FROM users WHERE email = $1", email).Scan(&password)
	return password, err
}

func (r *UserRepository) Create(ctx context.Context, email string, hashedPassword string) error {
	_, err := r.conn.Exec(
		ctx,
		"INSERT INTO users (email, password) VALUES ($1, $2)",
		email,
		hashedPassword,
	)
	return err
}
