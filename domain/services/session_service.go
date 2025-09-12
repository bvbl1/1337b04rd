package services

import (
	rickandmorty "1337b04rd/adapters/secondary/rickmorty"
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
	repo       repositories.SessionRepository
	rickClient *rickandmorty.RickAndMortyClient
}

func NewSessionService(repo repositories.SessionRepository, rickClient *rickandmorty.RickAndMortyClient) *SessionService {
	return &SessionService{
		repo:       repo,
		rickClient: rickClient,
	}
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

	character, err := s.rickClient.GetRandomCharacter(ctx)
	if err != nil {
		slog.Error("Failed to fetch random character", "error", err)
		return nil, err
	}

	session := &entities.Session{
		ID:            uuid.New(),
		SessionID:     sessionID,
		AvatarURL:     character.ImageURL,
		CharacterName: character.Name,
		CharacterID:   character.ID,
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
