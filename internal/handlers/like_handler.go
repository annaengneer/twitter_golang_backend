package handlers

import (
	"errors"

	"golang_twitter/internal/services"

	"github.com/gin-gonic/gin"
)

type LikeHandler struct {
	sessionService *services.SessionService
	likeService    *services.LikeService
}

func NewLikeHandler(sessionService *services.SessionService, likeService *services.LikeService) *LikeHandler {
	return &LikeHandler{
		sessionService: sessionService,
		likeService:    likeService,
	}
}

func (h *LikeHandler) Like(ctx *gin.Context) {
	userID, ok := h.requireLogin(ctx)
	if !ok {
		return
	}

	tweetID, err := parsePositiveIntParam(ctx, "id")
	if err != nil {
		ctx.JSON(400, gin.H{
			"error": "tweet id must be a positive integer",
		})
		return
	}

	if err := h.likeService.Like(ctx.Request.Context(), userID, tweetID); err != nil {
		h.handleLikeError(ctx, err)
		return
	}

	ctx.JSON(200, gin.H{
		"message": "liked",
	})
}

func (h *LikeHandler) Unlike(ctx *gin.Context) {
	userID, ok := h.requireLogin(ctx)
	if !ok {
		return
	}

	tweetID, err := parsePositiveIntParam(ctx, "id")
	if err != nil {
		ctx.JSON(400, gin.H{
			"error": "tweet id must be a positive integer",
		})
		return
	}

	if err := h.likeService.Unlike(ctx.Request.Context(), userID, tweetID); err != nil {
		h.handleLikeError(ctx, err)
		return
	}

	ctx.JSON(200, gin.H{
		"message": "unliked",
	})
}

func (h *LikeHandler) requireLogin(ctx *gin.Context) (int, bool) {
	sessionID, err := ctx.Cookie("session_id")
	if err != nil {
		ctx.JSON(401, gin.H{
			"error": "login is required",
		})
		return 0, false
	}

	userID, err := h.sessionService.FindUserID(ctx.Request.Context(), sessionID)
	if errors.Is(err, services.ErrInvalidSession) {
		ctx.JSON(401, gin.H{
			"error": "login is required",
		})
		return 0, false
	}

	if err != nil {
		ctx.JSON(500, gin.H{
			"error": "failed to check session",
		})
		return 0, false
	}

	return userID, true
}

func (h *LikeHandler) handleLikeError(ctx *gin.Context, err error) {
	if errors.Is(err, services.ErrInvalidTweetID) {
		ctx.JSON(400, gin.H{
			"error": "tweet id must be a positive integer",
		})
		return
	}

	if errors.Is(err, services.ErrTweetNotFound) {
		ctx.JSON(404, gin.H{
			"error": "tweet not found",
		})
		return
	}

	ctx.JSON(500, gin.H{
		"error": "failed to update like",
	})
}
