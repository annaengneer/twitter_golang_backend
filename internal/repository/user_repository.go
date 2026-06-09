package repository

import (
	"context"
	"time"

	"github.com/jackc/pgx/v5"
)

type UserRepository struct {
	conn *pgx.Conn
}

type LoginUser struct {
	ID       int
	Password string
	IsActive bool
}

type User struct {
	ID        int       `json:"id"`
	Email     string    `json:"email"`
	IsActive  bool      `json:"is_active"`
	CreatedAt time.Time `json:"created_at"`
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

func (r *UserRepository) FindIsActiveByEmail(ctx context.Context, email string) (bool, error) {
	var isActive bool
	err := r.conn.QueryRow(ctx, "SELECT is_active FROM users WHERE email = $1", email).Scan(&isActive)
	return isActive, err
}

func (r *UserRepository) FindUserByEmail(ctx context.Context, email string) (LoginUser, error) {
	var user LoginUser
	err := r.conn.QueryRow(
		ctx,
		"SELECT id, password, is_active FROM users WHERE email = $1",
		email,
	).Scan(&user.ID, &user.Password, &user.IsActive)
	return user, err
}

func (r *UserRepository) FindByID(ctx context.Context, id int) (User, error) {
	var user User
	err := r.conn.QueryRow(
		ctx,
		"SELECT id, email, is_active, created_at FROM users WHERE id = $1",
		id,
	).Scan(&user.ID, &user.Email, &user.IsActive, &user.CreatedAt)
	return user, err
}

func (r *UserRepository) FindIDByActivationToken(ctx context.Context, activationToken string) (int, error) {
	var id int
	err := r.conn.QueryRow(ctx, "SELECT id FROM users WHERE activation_token = $1", activationToken).Scan(&id)
	return id, err
}

func (r *UserRepository) Create(ctx context.Context, email string, hashedPassword string, activationToken string) error {
	_, err := r.conn.Exec(
		ctx,
		"INSERT INTO users (email, password, is_active, activation_token) VALUES ($1, $2, $3, $4)",
		email,
		hashedPassword,
		false,
		activationToken,
	)
	return err
}

func (r *UserRepository) ActivateByToken(ctx context.Context, activationToken string) error {
	_, err := r.conn.Exec(
		ctx,
		"UPDATE users SET is_active = true, activation_token = NULL WHERE activation_token = $1",
		activationToken,
	)
	return err
}

func (r *UserRepository) DeactivateByID(ctx context.Context, id int) error {
	_, err := r.conn.Exec(
		ctx,
		"UPDATE users SET is_active = false WHERE id = $1",
		id,
	)
	return err
}
