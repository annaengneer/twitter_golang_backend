package services

import (
	"context"
	"crypto/rand"
	"fmt"
	"time"

	"golang_twitter/internal/repository"

	"github.com/redis/go-redis/v9"
)

const sessionTTL = 24 * time.Hour

type SessionService struct {
	sessionRepository *repository.SessionRepository
}

func NewSessionService(sessionRepository *repository.SessionRepository) *SessionService {
	return &SessionService{
		sessionRepository: sessionRepository,
	}
}

func (s *SessionService) Create(ctx context.Context, userID int) (string, error) {
	sessionID, err := generateUUID()
	if err != nil {
		return "", err
	}

	if err := s.sessionRepository.Create(ctx, sessionID, userID, sessionTTL); err != nil {
		return "", err
	}

	return sessionID, nil
}

func (s *SessionService) FindUserID(ctx context.Context, sessionID string) (int, error) {
	if sessionID == "" {
		return 0, ErrInvalidSession
	}

	userID, err := s.sessionRepository.FindUserID(ctx, sessionID)
	if err == redis.Nil {
		return 0, ErrInvalidSession
	}

	if err != nil {
		return 0, err
	}

	return userID, nil
}

func (s *SessionService) Delete(ctx context.Context, sessionID string) error {
	if sessionID == "" {
		return ErrInvalidSession
	}

	return s.sessionRepository.Delete(ctx, sessionID)
}

func (s *SessionService) MaxAgeSeconds() int {
	return int(sessionTTL.Seconds())
}

func generateUUID() (string, error) {
	var b [16]byte
	if _, err := rand.Read(b[:]); err != nil {
		return "", err
	}

	b[6] = (b[6] & 0x0f) | 0x40
	b[8] = (b[8] & 0x3f) | 0x80

	return fmt.Sprintf(
		"%08x-%04x-%04x-%04x-%012x",
		b[0:4],
		b[4:6],
		b[6:8],
		b[8:10],
		b[10:16],
	), nil
}
