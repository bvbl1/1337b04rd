package entities

import (
	"time"

	"github.com/google/uuid"
)

type Comment struct {
	ID              string    `json:"id" db:"id"`                                         // string как в базе
	PostID          string    `json:"post_id" db:"post_id"`                               // string как в базе
	ParentCommentID *string   `json:"parent_comment_id,omitempty" db:"parent_comment_id"` // Pointer для NULL, исправил "parrent"
	Content         string    `json:"content" db:"content"`
	UserSessionID   uuid.UUID `json:"user_session_id" db:"user_session_id"` // UUID как в базе
	AvatarURL       string    `json:"avatar_url" db:"avatar_url"`           // Denormalized
	Username        string    `json:"username" db:"username"`               // Denormalized
	CreatedAt       time.Time `json:"created_at" db:"created_at"`
}
