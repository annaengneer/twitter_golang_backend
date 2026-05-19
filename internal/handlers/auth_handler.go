package handlers

import (
	"context"
	"errors"
	"regexp"

	"github.com/gin-gonic/gin"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgconn"
	"golang.org/x/crypto/bcrypt"
)

type AuthHandler struct {
	conn           *pgx.Conn
	lowercaseRegex *regexp.Regexp
	uppercaseRegex *regexp.Regexp
	numberRegex    *regexp.Regexp
	symbolRegex    *regexp.Regexp
	emailRegex     *regexp.Regexp
}

func NewAuthHandler(conn *pgx.Conn) *AuthHandler {
	return &AuthHandler{
		conn:           conn,
		lowercaseRegex: regexp.MustCompile(`[a-z]`),
		uppercaseRegex: regexp.MustCompile(`[A-Z]`),
		numberRegex:    regexp.MustCompile(`[0-9]`),
		symbolRegex:    regexp.MustCompile(`[!?_-]`),
		emailRegex:     regexp.MustCompile(`^[^\s@]+@[^\s@]+\.[^\s@]+$`),
	}
}

func (h *AuthHandler) Signup(ctx *gin.Context) {
	var input SignupInput
	if err := ctx.ShouldBindJSON(&input); err != nil {
		ctx.JSON(400, gin.H{
			"error": "invalid request body",
		})
		return
	}
	if input.Email == "" {
		ctx.JSON(
			400,
			gin.H{
				"error": "email is required",
			},
		)
		return
	}

	if input.Password == "" {
		ctx.JSON(
			400,
			gin.H{
				"error": "password is required",
			},
		)
		return
	}

	if len(input.Password) < 8 {
		ctx.JSON(
			400,
			gin.H{
				"error": "password must be at least 8 characters",
			},
		)
		return
	}

	if !h.emailRegex.MatchString(input.Email) {
		ctx.JSON(
			400,
			gin.H{
				"error": "invalid email format",
			},
		)
		return
	}

	if !h.lowercaseRegex.MatchString(input.Password) {
		ctx.JSON(400, gin.H{
			"error": "password must contain at least one lowercase letter",
		})
		return
	}

	if !h.uppercaseRegex.MatchString(input.Password) {
		ctx.JSON(400, gin.H{
			"error": "password must contain at least one uppercase letter",
		})
		return
	}

	if !h.numberRegex.MatchString(input.Password) {
		ctx.JSON(400, gin.H{
			"error": "password must contain at least one number",
		})
		return
	}

	if !h.symbolRegex.MatchString(input.Password) {
		ctx.JSON(400, gin.H{
			"error": "password must contain at least one symbol: ! ? - _",
		})
		return
	}

	var existingUserID int

	err := h.conn.QueryRow(context.Background(), "SELECT id FROM users WHERE email = $1", input.Email).Scan(&existingUserID)

	if err == nil {
		ctx.JSON(400, gin.H{
			"error": "email already exists",
		})
		return
	}

	if err != pgx.ErrNoRows {
		ctx.JSON(500, gin.H{
			"error": "failed to check email",
		})
		return
	}

	hashedPassword, err := bcrypt.GenerateFromPassword(
		[]byte(input.Password),
		bcrypt.DefaultCost,
	)

	if err != nil {
		ctx.JSON(
			500,
			gin.H{
				"error": "failed to hash password",
			},
		)

		return
	}
	_, err = h.conn.Exec(
		context.Background(),
		"INSERT INTO users (email, password) VALUES ($1, $2)",
		input.Email,
		string(hashedPassword),
	)

	if err != nil {
		var pgErr *pgconn.PgError
		if errors.As(err, &pgErr) && pgErr.Code == "23505" {
			ctx.JSON(400, gin.H{
				"error": "email already exists",
			})
			return
		}

		ctx.JSON(500, gin.H{
			"error": "failed to create user",
		})
		return
	}
	ctx.JSON(
		200,
		gin.H{
			"message": "signup",
			"email":   input.Email,
		},
	)
}

func (h *AuthHandler) Login(ctx *gin.Context) {
	var input LoginInput

	if err := ctx.ShouldBindJSON(&input); err != nil {
		ctx.JSON(400, gin.H{
			"error": "invalid request body",
		})
		return
	}

	if input.Email == "" {
		ctx.JSON(400, gin.H{
			"error": "email is required",
		})
		return
	}

	if input.Password == "" {
		ctx.JSON(400, gin.H{
			"error": "password is required",
		})
		return
	}

	var hashedPassword string
	err := h.conn.QueryRow(
		context.Background(),
		"SELECT password FROM users WHERE email = $1",
		input.Email,
	).Scan(&hashedPassword)

	if err == pgx.ErrNoRows {
		ctx.JSON(401, gin.H{
			"error": "invalid email or password",
		})
		return
	}

	if err != nil {
		ctx.JSON(500, gin.H{
			"error": "failed to login",
		})
		return
	}

	if err := bcrypt.CompareHashAndPassword(
		[]byte(hashedPassword),
		[]byte(input.Password),
	); err != nil {
		ctx.JSON(401, gin.H{
			"error": "invalid email or password",
		})
		return
	}

	ctx.JSON(200, gin.H{
		"message": "login successful",
		"email":   input.Email,
	})
}
