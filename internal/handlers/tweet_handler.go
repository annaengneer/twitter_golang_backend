package handlers

import (
	"errors"
	"strconv"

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

func (h *TweetHandler) Show(ctx *gin.Context) {
	tweetID, err := parsePositiveIntParam(ctx, "id")
	if err != nil {
		ctx.JSON(400, gin.H{
			"error": "tweet id must be a positive integer",
		})
		return
	}

	tweet, err := h.tweetService.FindByID(ctx.Request.Context(), tweetID)
	if errors.Is(err, services.ErrTweetNotFound) {
		ctx.JSON(404, gin.H{
			"error": "tweet not found",
		})
		return
	}

	if errors.Is(err, services.ErrInvalidTweetID) {
		ctx.JSON(400, gin.H{
			"error": "tweet id must be a positive integer",
		})
		return
	}

	if err != nil {
		ctx.JSON(500, gin.H{
			"error": "failed to get tweet",
		})
		return
	}

	ctx.JSON(200, tweet)
}

func (h *TweetHandler) List(ctx *gin.Context) {
	page, err := parsePositiveIntQuery(ctx, "page", 1)
	if err != nil {
		ctx.JSON(400, gin.H{
			"error": "page must be a positive integer",
		})
		return
	}

	limit, err := parsePositiveIntQuery(ctx, "limit", 0)
	if err != nil {
		ctx.JSON(400, gin.H{
			"error": "limit must be a positive integer",
		})
		return
	}

	result, err := h.tweetService.List(ctx.Request.Context(), page, limit)
	if errors.Is(err, services.ErrInvalidPagination) {
		ctx.JSON(400, gin.H{
			"error": "invalid pagination",
		})
		return
	}

	if err != nil {
		ctx.JSON(500, gin.H{
			"error": "failed to list tweets",
		})
		return
	}

	ctx.JSON(200, result)
}

func parsePositiveIntQuery(ctx *gin.Context, key string, defaultValue int) (int, error) {
	value := ctx.Query(key)
	if value == "" {
		return defaultValue, nil
	}

	parsedValue, err := strconv.Atoi(value)
	if err != nil {
		return 0, err
	}

	if parsedValue <= 0 {
		return 0, errors.New("value must be positive")
	}

	return parsedValue, nil
}

func parsePositiveIntParam(ctx *gin.Context, key string) (int, error) {
	value := ctx.Param(key)
	parsedValue, err := strconv.Atoi(value)
	if err != nil {
		return 0, err
	}

	if parsedValue <= 0 {
		return 0, errors.New("value must be positive")
	}

	return parsedValue, nil
}
