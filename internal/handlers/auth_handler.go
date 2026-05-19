package handlers

import (
	"errors"
	"regexp"

	"golang_twitter/internal/services"

	"github.com/gin-gonic/gin"
)

type AuthHandler struct {
	authService    *services.AuthService
	lowercaseRegex *regexp.Regexp
	uppercaseRegex *regexp.Regexp
	numberRegex    *regexp.Regexp
	symbolRegex    *regexp.Regexp
	emailRegex     *regexp.Regexp
}

func NewAuthHandler(authService *services.AuthService) *AuthHandler {
	return &AuthHandler{
		authService:    authService,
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

	err := h.authService.Signup(ctx.Request.Context(), input.Email, input.Password)

	if errors.Is(err, services.ErrEmailAlreadyExists) {
		ctx.JSON(400, gin.H{
			"error": "email already exists",
		})
		return
	}

	if errors.Is(err, services.ErrEmailCheckFailed) {
		ctx.JSON(500, gin.H{
			"error": "failed to check email",
		})
		return
	}

	if errors.Is(err, services.ErrPasswordHashFailed) {
		ctx.JSON(500, gin.H{
			"error": "failed to hash password",
		})
		return
	}

	if err != nil {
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

	err := h.authService.Login(ctx.Request.Context(), input.Email, input.Password)

	if errors.Is(err, services.ErrInvalidEmailOrPassword) {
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

	ctx.JSON(200, gin.H{
		"message": "login successful",
		"email":   input.Email,
	})
}
