package handlers

import (
	"errors"
	"net/http"

	"golang_twitter/internal/services"
	"golang_twitter/internal/validation"

	"github.com/gin-gonic/gin"
)

type AuthHandler struct {
	authService    *services.AuthService
	sessionService *services.SessionService
}

func NewAuthHandler(authService *services.AuthService, sessionService *services.SessionService) *AuthHandler {
	return &AuthHandler{
		authService:    authService,
		sessionService: sessionService,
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
	if err := validation.ValidateSignup(input.Email, input.Password); err != nil {
		ctx.JSON(400, gin.H{
			"error": err.Error(),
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

	if errors.Is(err, services.ErrActivationMailFailed) {
		ctx.JSON(500, gin.H{
			"error": "failed to send activation mail",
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

func (h *AuthHandler) Activate(ctx *gin.Context) {
	token := ctx.Query("token")

	err := h.authService.Activate(ctx.Request.Context(), token)

	if errors.Is(err, services.ErrInvalidActivationToken) {
		ctx.JSON(400, gin.H{
			"error": "invalid activation token",
		})
		return
	}

	if err != nil {
		ctx.JSON(500, gin.H{
			"error": "failed to activate user",
		})
		return
	}

	ctx.JSON(200, gin.H{
		"message": "activation successful",
	})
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

	userID, err := h.authService.Login(ctx.Request.Context(), input.Email, input.Password)

	if errors.Is(err, services.ErrInvalidEmailOrPassword) {
		ctx.JSON(401, gin.H{
			"error": "invalid email or password",
		})
		return
	}

	if errors.Is(err, services.ErrUserNotActivated) {
		ctx.JSON(401, gin.H{
			"error": "please activate your account before logging in",
		})
		return
	}

	if err != nil {
		ctx.JSON(500, gin.H{
			"error": "failed to login",
		})
		return
	}

	sessionID, err := h.sessionService.Create(ctx.Request.Context(), userID)
	if err != nil {
		ctx.JSON(500, gin.H{
			"error": "failed to create session",
		})
		return
	}

	ctx.SetSameSite(http.SameSiteLaxMode)
	ctx.SetCookie(
		"session_id",
		sessionID,
		h.sessionService.MaxAgeSeconds(),
		"/",
		"",
		false,
		true,
	)

	ctx.JSON(200, gin.H{
		"message": "login successful",
		"email":   input.Email,
	})
}
