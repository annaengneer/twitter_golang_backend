package handlers

import (
	"errors"
	"strconv"

	"golang_twitter/internal/services"

	"github.com/gin-gonic/gin"
)

type UserHandler struct {
	userService *services.UserService
}

func NewUserHandler(userService *services.UserService) *UserHandler {
	return &UserHandler{
		userService: userService,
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
