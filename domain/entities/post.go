package entities

import (
	"errors"
	"strings"
	"time"

	"github.com/google/uuid"
)

type Post struct {
	ID            string     `json:"id" db:"id"` // string как в базе
	Title         string     `json:"title" db:"title"`
	Content       string     `json:"content" db:"content"`
	ImageURL      *string    `json:"image_url,omitempty" db:"image_url"`   // Pointer для NULL
	UserSessionID uuid.UUID  `json:"user_session_id" db:"user_session_id"` // UUID как в базе
	AvatarURL     string     `json:"avatar_url" db:"avatar_url"`           // Denormalized
	Username      string     `json:"username" db:"username"`               // Denormalized
	CreatedAt     time.Time  `json:"created_at" db:"created_at"`
	LastCommentAt *time.Time `json:"last_comment_at,omitempty" db:"last_comment_at"` // Pointer для NULL
	IsArchived    bool       `json:"is_archived" db:"is_archived"`
	ArchivedAt    *time.Time `json:"archived_at,omitempty" db:"archived_at"` // Pointer для NULL
}

func (p *Post) Validate() error {
	if strings.TrimSpace(p.Title) == "" {
		return errors.New("post title is required")
	}
	if strings.TrimSpace(p.Content) == "" {
		return errors.New("post content is required")
	}
	if p.UserSessionID == uuid.Nil {
		return errors.New("user session ID is required")
	}
	if strings.TrimSpace(p.AvatarURL) == "" {
		return errors.New("avatar URL is required")
	}
	if strings.TrimSpace(p.Username) == "" {
		return errors.New("username is required")
	}
	return nil
}
