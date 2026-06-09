package handlers

import (
	"errors"

	"golang_twitter/internal/services"

	"github.com/gin-gonic/gin"
)

type BookmarkHandler struct {
	sessionService  *services.SessionService
	bookmarkService *services.BookmarkService
}

func NewBookmarkHandler(sessionService *services.SessionService, bookmarkService *services.BookmarkService) *BookmarkHandler {
	return &BookmarkHandler{
		sessionService:  sessionService,
		bookmarkService: bookmarkService,
	}
}

func (h *BookmarkHandler) Bookmark(ctx *gin.Context) {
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

	if err := h.bookmarkService.Bookmark(ctx.Request.Context(), userID, tweetID); err != nil {
		h.handleBookmarkError(ctx, err)
		return
	}

	ctx.JSON(200, gin.H{
		"message": "bookmarked",
	})
}

func (h *BookmarkHandler) Unbookmark(ctx *gin.Context) {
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

	if err := h.bookmarkService.Unbookmark(ctx.Request.Context(), userID, tweetID); err != nil {
		h.handleBookmarkError(ctx, err)
		return
	}

	ctx.JSON(200, gin.H{
		"message": "unbookmarked",
	})
}

func (h *BookmarkHandler) List(ctx *gin.Context) {
	userID, ok := h.requireLogin(ctx)
	if !ok {
		return
	}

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

	result, err := h.bookmarkService.ListByUserID(ctx.Request.Context(), userID, page, limit)
	if errors.Is(err, services.ErrInvalidPagination) {
		ctx.JSON(400, gin.H{
			"error": "invalid pagination",
		})
		return
	}

	if err != nil {
		ctx.JSON(500, gin.H{
			"error": "failed to list bookmarks",
		})
		return
	}

	ctx.JSON(200, result)
}

func (h *BookmarkHandler) requireLogin(ctx *gin.Context) (int, bool) {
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

func (h *BookmarkHandler) handleBookmarkError(ctx *gin.Context, err error) {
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
		"error": "failed to update bookmark",
	})
}
