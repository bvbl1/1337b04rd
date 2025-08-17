package services

import (
	"1337b04rd/domain/entities"
	"1337b04rd/ports/repositories"
	"context"
	"crypto/rand"
	"encoding/hex"
	"errors"
	"log/slog"
	"time"

	"github.com/google/uuid"
)

type SessionService struct {
	repo repositories.SessionRepository
}

func NewSessionService(repo repositories.SessionRepository) *SessionService {
	return &SessionService{repo: repo}
}

// CreateSession creates a new session, fetches avatar from Rick&Morty (stub for now), and saves it.
func (s *SessionService) CreateSession(ctx context.Context) (*entities.Session, error) {
	sessionIDBytes := make([]byte, 32)
	_, err := rand.Read(sessionIDBytes)
	if err != nil {
		slog.Error("Failed to generate session ID", "error", err)
		return nil, err
	}
	sessionID := hex.EncodeToString(sessionIDBytes)
	// For debugging, optionally use fixed ID to match DB:
	// sessionID := "dev-session-123"

	avatarURL := "https://rickandmortyapi.com/api/character/avatar/1.jpeg"
	characterName := "Rick Sanchez"
	characterID := 1

	session := &entities.Session{
		ID:            uuid.New(),
		SessionID:     sessionID,
		AvatarURL:     avatarURL,
		CharacterName: characterName,
		CharacterID:   characterID,
		CreatedAt:     time.Now(),
		ExpiresAt:     time.Now().Add(7 * 24 * time.Hour),
		LastAccessed:  time.Now(),
	}
	if err := session.Validate(); err != nil {
		slog.Error("Session validation failed", "error", err)
		return nil, err
	}
	if err := s.repo.Save(ctx, session); err != nil {
		slog.Error("Failed to save session to DB", "error", err, "session_id", session.SessionID)
		return nil, err
	}
	slog.Info("Session created", "session_id", session.SessionID, "id", session.ID)
	return session, nil
}

func (s *SessionService) GetSessionByID(ctx context.Context, sessionID string) (*entities.Session, error) {
	if sessionID == "" {
		slog.Error("Empty session ID provided")
		return nil, errors.New("session ID required")
	}
	session, err := s.repo.FindBySessionId(ctx, sessionID)
	if err != nil {
		slog.Error("Failed to find session", "error", err, "session_id", sessionID)
		return nil, err
	}
	if session == nil {
		slog.Info("Session not found", "session_id", sessionID)
		return nil, nil
	}
	if session.ExpiresAt.Before(time.Now()) {
		slog.Info("Session expired", "session_id", sessionID, "expires_at", session.ExpiresAt)
		return nil, nil
	}
	session.LastAccessed = time.Now()
	if err := s.repo.Update(ctx, session); err != nil {
		slog.Error("Failed to update session", "error", err, "session_id", sessionID)
		return nil, err
	}
	slog.Info("Session retrieved", "session_id", sessionID, "id", session.ID)
	return session, nil
}

// TODO: Add Update for custom username later.
