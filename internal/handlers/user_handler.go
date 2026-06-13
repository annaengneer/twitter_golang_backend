package handlers

import (
	"errors"
	"strconv"

	"golang_twitter/internal/services"

	"github.com/gin-gonic/gin"
)

type UserHandler struct {
	userService    *services.UserService
	sessionService *services.SessionService
}

func NewUserHandler(userService *services.UserService, sessionService *services.SessionService) *UserHandler {
	return &UserHandler{
		userService:    userService,
		sessionService: sessionService,
	}
}

func (h *UserHandler) Show(ctx *gin.Context) {
	userID, err := strconv.Atoi(ctx.Param("id"))
	if err != nil || userID <= 0 {
		ctx.JSON(400, gin.H{
			"error": "user id must be a positive integer",
		})
		return
	}

	user, err := h.userService.FindByID(ctx.Request.Context(), userID)
	if errors.Is(err, services.ErrUserNotFound) {
		ctx.JSON(404, gin.H{
			"error": "user not found",
		})
		return
	}

	if errors.Is(err, services.ErrInvalidUserID) {
		ctx.JSON(400, gin.H{
			"error": "user id must be a positive integer",
		})
		return
	}

	if err != nil {
		ctx.JSON(500, gin.H{
			"error": "failed to get user",
		})
		return
	}

	ctx.JSON(200, user)
}

func (h *UserHandler) Withdraw(ctx *gin.Context) {
	sessionID, err := ctx.Cookie("session_id")
	if err != nil {
		ctx.JSON(401, gin.H{
			"error": "login is required",
		})
		return
	}

	userID, err := h.sessionService.FindUserID(ctx.Request.Context(), sessionID)
	if errors.Is(err, services.ErrInvalidSession) {
		ctx.JSON(401, gin.H{
			"error": "login is required",
		})
		return
	}

	if err != nil {
		ctx.JSON(500, gin.H{
			"error": "failed to check session",
		})
		return
	}

	if err := h.userService.Withdraw(ctx.Request.Context(), userID); err != nil {
		if errors.Is(err, services.ErrUserNotFound) {
			ctx.JSON(404, gin.H{
				"error": "user not found",
			})
			return
		}

		if errors.Is(err, services.ErrInvalidUserID) {
			ctx.JSON(400, gin.H{
				"error": "user id must be a positive integer",
			})
			return
		}

		ctx.JSON(500, gin.H{
			"error": "failed to withdraw",
		})
		return
	}

	if err := h.sessionService.Delete(ctx.Request.Context(), sessionID); err != nil {
		ctx.JSON(500, gin.H{
			"error": "failed to delete session",
		})
		return
	}

	ctx.SetCookie("session_id", "", -1, "/", "", false, true)
	ctx.JSON(200, gin.H{
		"message": "withdrawn",
	})
}
