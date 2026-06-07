package handlers

import (
	"errors"

	"golang_twitter/internal/services"

	"github.com/gin-gonic/gin"
)

type MessageHandler struct {
	sessionService *services.SessionService
	messageService *services.MessageService
}

func NewMessageHandler(sessionService *services.SessionService, messageService *services.MessageService) *MessageHandler {
	return &MessageHandler{
		sessionService: sessionService,
		messageService: messageService,
	}
}

func (h *MessageHandler) CreateGroup(ctx *gin.Context) {
	userID, ok := h.requireLogin(ctx)
	if !ok {
		return
	}

	var input MessageGroupInput
	if err := ctx.ShouldBindJSON(&input); err != nil {
		ctx.JSON(400, gin.H{
			"error": "invalid request body",
		})
		return
	}

	group, err := h.messageService.CreateGroup(ctx.Request.Context(), userID, input.Name, input.MemberIDs)
	if err != nil {
		h.handleMessageError(ctx, err)
		return
	}

	ctx.JSON(201, group)
}

func (h *MessageHandler) ListGroups(ctx *gin.Context) {
	userID, ok := h.requireLogin(ctx)
	if !ok {
		return
	}

	page, limit, ok := h.parsePagination(ctx)
	if !ok {
		return
	}

	result, err := h.messageService.ListGroups(ctx.Request.Context(), userID, page, limit)
	if err != nil {
		h.handleMessageError(ctx, err)
		return
	}

	ctx.JSON(200, result)
}

func (h *MessageHandler) CreateMessage(ctx *gin.Context) {
	userID, ok := h.requireLogin(ctx)
	if !ok {
		return
	}

	groupID, err := parsePositiveIntParam(ctx, "id")
	if err != nil {
		ctx.JSON(400, gin.H{
			"error": "group id must be a positive integer",
		})
		return
	}

	var input MessageInput
	if err := ctx.ShouldBindJSON(&input); err != nil {
		ctx.JSON(400, gin.H{
			"error": "invalid request body",
		})
		return
	}

	message, err := h.messageService.CreateMessage(ctx.Request.Context(), userID, groupID, input.Body)
	if err != nil {
		h.handleMessageError(ctx, err)
		return
	}

	ctx.JSON(201, message)
}

func (h *MessageHandler) ListMessages(ctx *gin.Context) {
	userID, ok := h.requireLogin(ctx)
	if !ok {
		return
	}

	groupID, err := parsePositiveIntParam(ctx, "id")
	if err != nil {
		ctx.JSON(400, gin.H{
			"error": "group id must be a positive integer",
		})
		return
	}

	page, limit, ok := h.parsePagination(ctx)
	if !ok {
		return
	}

	result, err := h.messageService.ListMessages(ctx.Request.Context(), userID, groupID, page, limit)
	if err != nil {
		h.handleMessageError(ctx, err)
		return
	}

	ctx.JSON(200, result)
}

func (h *MessageHandler) parsePagination(ctx *gin.Context) (int, int, bool) {
	page, err := parsePositiveIntQuery(ctx, "page", 1)
	if err != nil {
		ctx.JSON(400, gin.H{
			"error": "page must be a positive integer",
		})
		return 0, 0, false
	}

	limit, err := parsePositiveIntQuery(ctx, "limit", 0)
	if err != nil {
		ctx.JSON(400, gin.H{
			"error": "limit must be a positive integer",
		})
		return 0, 0, false
	}

	return page, limit, true
}

func (h *MessageHandler) requireLogin(ctx *gin.Context) (int, bool) {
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

func (h *MessageHandler) handleMessageError(ctx *gin.Context, err error) {
	if errors.Is(err, services.ErrInvalidPagination) {
		ctx.JSON(400, gin.H{
			"error": "invalid pagination",
		})
		return
	}

	if errors.Is(err, services.ErrInvalidUserID) {
		ctx.JSON(400, gin.H{
			"error": "user id must be a positive integer",
		})
		return
	}

	if errors.Is(err, services.ErrUserNotFound) {
		ctx.JSON(404, gin.H{
			"error": "user not found",
		})
		return
	}

	if errors.Is(err, services.ErrInvalidGroupID) {
		ctx.JSON(400, gin.H{
			"error": "group id must be a positive integer",
		})
		return
	}

	if errors.Is(err, services.ErrGroupNotFound) {
		ctx.JSON(404, gin.H{
			"error": "group not found",
		})
		return
	}

	if errors.Is(err, services.ErrNotGroupMember) {
		ctx.JSON(403, gin.H{
			"error": "only group members can access messages",
		})
		return
	}

	if errors.Is(err, services.ErrGroupNameRequired) ||
		errors.Is(err, services.ErrGroupNameTooLong) ||
		errors.Is(err, services.ErrMessageBodyRequired) ||
		errors.Is(err, services.ErrMessageBodyTooLong) {
		ctx.JSON(400, gin.H{
			"error": err.Error(),
		})
		return
	}

	ctx.JSON(500, gin.H{
		"error": "failed to handle message",
	})
}
