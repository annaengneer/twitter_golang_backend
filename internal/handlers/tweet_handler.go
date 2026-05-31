package handlers

import (
	"errors"

	"golang_twitter/internal/services"

	"github.com/gin-gonic/gin"
)

type TweetHandler struct {
	sessionService *services.SessionService
	tweetService   *services.TweetService
}

func NewTweetHandler(sessionService *services.SessionService, tweetService *services.TweetService) *TweetHandler {
	return &TweetHandler{
		sessionService: sessionService,
		tweetService:   tweetService,
	}
}

func (h *TweetHandler) Create(ctx *gin.Context) {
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

	var input TweetInput
	if err := ctx.ShouldBindJSON(&input); err != nil {
		ctx.JSON(400, gin.H{
			"error": "invalid request body",
		})
		return
	}

	body, err := h.tweetService.Create(ctx.Request.Context(), userID, input.Body)
	if err != nil {
		if errors.Is(err, services.ErrTweetBodyRequired) || errors.Is(err, services.ErrTweetBodyTooLong) {
			ctx.JSON(400, gin.H{
				"error": err.Error(),
			})
			return
		}

		ctx.JSON(500, gin.H{
			"error": "failed to create tweet",
		})
		return
	}

	ctx.JSON(201, gin.H{
		"user_id": userID,
		"body":    body,
	})
}
