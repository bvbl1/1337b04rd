package entities

import (
	"errors"
	"time"

	"github.com/google/uuid"
)

type Session struct {
	ID             uuid.UUID `json:"id" db:"id"`                 // UUID соответствует базе
	SessionID      string    `json:"session_id" db:"session_id"` // Исправил тип с int на string
	AvatarURL      string    `json:"avatar_url" db:"avatar_url"` // Исправил naming convention
	CharacterName  string    `json:"character_name" db:"character_name"`
	CustomUsername *string   `json:"custom_username,omitempty" db:"custom_username"` // Pointer для NULL в базе
	CharacterID    int       `json:"character_id" db:"character_id"`
	CreatedAt      time.Time `json:"created_at" db:"created_at"`
	ExpiresAt      time.Time `json:"expires_at" db:"expires_at"`
	LastAccessed   time.Time `json:"last_accessed" db:"last_accessed"`
}

func (s *Session) Validate() error {
	if s.SessionID == "" {
		return errors.New("session ID required")
	}
	// Add more (e.g., avatar not empty)
	return nil
}
