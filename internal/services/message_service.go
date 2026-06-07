package services

import (
	"context"
	"strings"
	"unicode/utf8"

	"golang_twitter/internal/repository"

	"github.com/jackc/pgx/v5"
)

const maxGroupNameLength = 100
const maxMessageBodyLength = 1000

type MessageService struct {
	messageRepository *repository.MessageRepository
	userRepository    *repository.UserRepository
}

type MessageGroupListResult struct {
	Groups     []repository.MessageGroup `json:"groups"`
	Pagination Pagination                `json:"pagination"`
}

type MessageListResult struct {
	Messages   []repository.Message `json:"messages"`
	Pagination Pagination           `json:"pagination"`
}

func NewMessageService(messageRepository *repository.MessageRepository, userRepository *repository.UserRepository) *MessageService {
	return &MessageService{
		messageRepository: messageRepository,
		userRepository:    userRepository,
	}
}

func (s *MessageService) CreateGroup(ctx context.Context, userID int, name string, memberIDs []int) (repository.MessageGroup, error) {
	name = strings.TrimSpace(name)
	if name == "" {
		return repository.MessageGroup{}, ErrGroupNameRequired
	}

	if utf8.RuneCountInString(name) > maxGroupNameLength {
		return repository.MessageGroup{}, ErrGroupNameTooLong
	}

	memberIDs = uniqueInts(append(memberIDs, userID))
	for _, memberID := range memberIDs {
		if memberID <= 0 {
			return repository.MessageGroup{}, ErrInvalidUserID
		}

		if err := s.ensureUserExists(ctx, memberID); err != nil {
			return repository.MessageGroup{}, err
		}
	}

	return s.messageRepository.CreateGroup(ctx, name, userID, memberIDs)
}

func (s *MessageService) ListGroups(ctx context.Context, userID int, page int, limit int) (MessageGroupListResult, error) {
	limit, err := validatePagination(page, limit)
	if err != nil {
		return MessageGroupListResult{}, err
	}

	totalCount, err := s.messageRepository.CountGroupsByUserID(ctx, userID)
	if err != nil {
		return MessageGroupListResult{}, err
	}

	offset := (page - 1) * limit
	groups, err := s.messageRepository.ListGroupsByUserID(ctx, userID, limit, offset)
	if err != nil {
		return MessageGroupListResult{}, err
	}

	return MessageGroupListResult{
		Groups:     groups,
		Pagination: newPagination(page, limit, totalCount),
	}, nil
}

func (s *MessageService) CreateMessage(ctx context.Context, userID int, groupID int, body string) (repository.Message, error) {
	if groupID <= 0 {
		return repository.Message{}, ErrInvalidGroupID
	}

	body = strings.TrimSpace(body)
	if body == "" {
		return repository.Message{}, ErrMessageBodyRequired
	}

	if utf8.RuneCountInString(body) > maxMessageBodyLength {
		return repository.Message{}, ErrMessageBodyTooLong
	}

	if err := s.ensureGroupMember(ctx, groupID, userID); err != nil {
		return repository.Message{}, err
	}

	return s.messageRepository.CreateMessage(ctx, groupID, userID, body)
}

func (s *MessageService) ListMessages(ctx context.Context, userID int, groupID int, page int, limit int) (MessageListResult, error) {
	if groupID <= 0 {
		return MessageListResult{}, ErrInvalidGroupID
	}

	limit, err := validatePagination(page, limit)
	if err != nil {
		return MessageListResult{}, err
	}

	if err := s.ensureGroupMember(ctx, groupID, userID); err != nil {
		return MessageListResult{}, err
	}

	totalCount, err := s.messageRepository.CountMessagesByGroupID(ctx, groupID)
	if err != nil {
		return MessageListResult{}, err
	}

	offset := (page - 1) * limit
	messages, err := s.messageRepository.ListMessagesByGroupID(ctx, groupID, limit, offset)
	if err != nil {
		return MessageListResult{}, err
	}

	return MessageListResult{
		Messages:   messages,
		Pagination: newPagination(page, limit, totalCount),
	}, nil
}

func (s *MessageService) ensureUserExists(ctx context.Context, userID int) error {
	_, err := s.userRepository.FindByID(ctx, userID)
	if err == pgx.ErrNoRows {
		return ErrUserNotFound
	}

	return err
}

func (s *MessageService) ensureGroupMember(ctx context.Context, groupID int, userID int) error {
	_, err := s.messageRepository.FindGroupByID(ctx, groupID)
	if err == pgx.ErrNoRows {
		return ErrGroupNotFound
	}

	if err != nil {
		return err
	}

	isMember, err := s.messageRepository.IsGroupMember(ctx, groupID, userID)
	if err != nil {
		return err
	}

	if !isMember {
		return ErrNotGroupMember
	}

	return nil
}

func validatePagination(page int, limit int) (int, error) {
	if page <= 0 {
		return 0, ErrInvalidPagination
	}

	if limit == 0 {
		limit = defaultTweetListLimit
	}

	if limit <= 0 || limit > maxTweetListLimit {
		return 0, ErrInvalidPagination
	}

	return limit, nil
}

func newPagination(page int, limit int, totalCount int) Pagination {
	totalPages := 0
	if totalCount > 0 {
		totalPages = (totalCount + limit - 1) / limit
	}

	return Pagination{
		CurrentPage: page,
		Limit:       limit,
		TotalCount:  totalCount,
		TotalPages:  totalPages,
		HasNext:     page < totalPages,
		HasPrevious: page > 1,
	}
}

func uniqueInts(values []int) []int {
	seen := make(map[int]struct{}, len(values))
	result := make([]int, 0, len(values))
	for _, value := range values {
		if _, ok := seen[value]; ok {
			continue
		}

		seen[value] = struct{}{}
		result = append(result, value)
	}

	return result
}
