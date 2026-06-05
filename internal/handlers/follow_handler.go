package handlers

import (
	"errors"

	"golang_twitter/internal/services"

	"github.com/gin-gonic/gin"
)

type FollowHandler struct {
	sessionService *services.SessionService
	followService  *services.FollowService
}

func NewFollowHandler(sessionService *services.SessionService, followService *services.FollowService) *FollowHandler {
	return &FollowHandler{
		sessionService: sessionService,
		followService:  followService,
	}
}

func (h *FollowHandler) Follow(ctx *gin.Context) {
	followerID, ok := h.requireLogin(ctx)
	if !ok {
		return
	}

	followeeID, err := parsePositiveIntParam(ctx, "id")
	if err != nil {
		ctx.JSON(400, gin.H{
			"error": "user id must be a positive integer",
		})
		return
	}

	if err := h.followService.Follow(ctx.Request.Context(), followerID, followeeID); err != nil {
		h.handleFollowError(ctx, err)
		return
	}

	ctx.JSON(200, gin.H{
		"message": "followed",
	})
}

func (h *FollowHandler) Unfollow(ctx *gin.Context) {
	followerID, ok := h.requireLogin(ctx)
	if !ok {
		return
	}

	followeeID, err := parsePositiveIntParam(ctx, "id")
	if err != nil {
		ctx.JSON(400, gin.H{
			"error": "user id must be a positive integer",
		})
		return
	}

	if err := h.followService.Unfollow(ctx.Request.Context(), followerID, followeeID); err != nil {
		h.handleFollowError(ctx, err)
		return
	}

	ctx.JSON(200, gin.H{
		"message": "unfollowed",
	})
}

func (h *FollowHandler) ListFollowing(ctx *gin.Context) {
	userID, page, limit, ok := h.parseUserListParams(ctx)
	if !ok {
		return
	}

	result, err := h.followService.ListFollowing(ctx.Request.Context(), userID, page, limit)
	if err != nil {
		h.handleUserListError(ctx, err, "failed to list following")
		return
	}

	ctx.JSON(200, result)
}

func (h *FollowHandler) ListFollowers(ctx *gin.Context) {
	userID, page, limit, ok := h.parseUserListParams(ctx)
	if !ok {
		return
	}

	result, err := h.followService.ListFollowers(ctx.Request.Context(), userID, page, limit)
	if err != nil {
		h.handleUserListError(ctx, err, "failed to list followers")
		return
	}

	ctx.JSON(200, result)
}

func (h *FollowHandler) parseUserListParams(ctx *gin.Context) (int, int, int, bool) {
	userID, err := parsePositiveIntParam(ctx, "id")
	if err != nil {
		ctx.JSON(400, gin.H{
			"error": "user id must be a positive integer",
		})
		return 0, 0, 0, false
	}

	page, err := parsePositiveIntQuery(ctx, "page", 1)
	if err != nil {
		ctx.JSON(400, gin.H{
			"error": "page must be a positive integer",
		})
		return 0, 0, 0, false
	}

	limit, err := parsePositiveIntQuery(ctx, "limit", 0)
	if err != nil {
		ctx.JSON(400, gin.H{
			"error": "limit must be a positive integer",
		})
		return 0, 0, 0, false
	}

	return userID, page, limit, true
}

func (h *FollowHandler) requireLogin(ctx *gin.Context) (int, bool) {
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

func (h *FollowHandler) handleFollowError(ctx *gin.Context, err error) {
	if errors.Is(err, services.ErrInvalidUserID) {
		ctx.JSON(400, gin.H{
			"error": "user id must be a positive integer",
		})
		return
	}

	if errors.Is(err, services.ErrCannotFollowSelf) {
		ctx.JSON(400, gin.H{
			"error": "cannot follow yourself",
		})
		return
	}

	if errors.Is(err, services.ErrUserNotFound) {
		ctx.JSON(404, gin.H{
			"error": "user not found",
		})
		return
	}

	ctx.JSON(500, gin.H{
		"error": "failed to update follow",
	})
}

func (h *FollowHandler) handleUserListError(ctx *gin.Context, err error, internalMessage string) {
	if errors.Is(err, services.ErrInvalidUserID) {
		ctx.JSON(400, gin.H{
			"error": "user id must be a positive integer",
		})
		return
	}

	if errors.Is(err, services.ErrInvalidPagination) {
		ctx.JSON(400, gin.H{
			"error": "invalid pagination",
		})
		return
	}

	if errors.Is(err, services.ErrUserNotFound) {
		ctx.JSON(404, gin.H{
			"error": "user not found",
		})
		return
	}

	ctx.JSON(500, gin.H{
		"error": internalMessage,
	})
}
