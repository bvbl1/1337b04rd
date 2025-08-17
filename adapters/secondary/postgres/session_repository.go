package postgres

import (
	"1337b04rd/domain/entities"
	"1337b04rd/ports/repositories"
	"context"
	"database/sql"
	"log/slog"

	_ "github.com/lib/pq"
)

type PostgresSessionRepository struct {
	db *sql.DB
}

func NewPostgresSessionRepository(db *sql.DB) repositories.SessionRepository {
	return &PostgresSessionRepository{db: db}
}

func (r *PostgresSessionRepository) Save(ctx context.Context, s *entities.Session) error {
	query := `
        INSERT INTO sessions (id, session_id, avatar_url, character_name, custom_username, character_id, created_at, expires_at, last_accessed)
        VALUES ($1, $2, $3, $4, $5, $6, $7, $8, $9)
    `
	_, err := r.db.ExecContext(ctx, query, s.ID, s.SessionID, s.AvatarURL, s.CharacterName, s.CustomUsername, s.CharacterID, s.CreatedAt, s.ExpiresAt, s.LastAccessed)
	if err != nil {
		slog.Error("Failed to insert session into sessions table", "error", err, "session_id", s.SessionID)
		return err
	}
	slog.Info("Session saved to DB", "session_id", s.SessionID, "id", s.ID)
	return nil
}

func (r *PostgresSessionRepository) FindBySessionId(ctx context.Context, sessionID string) (*entities.Session, error) {
	query := `
        SELECT id, session_id, avatar_url, character_name, custom_username, character_id, created_at, expires_at, last_accessed
        FROM sessions WHERE session_id = $1
    `
	row := r.db.QueryRowContext(ctx, query, sessionID)
	session := &entities.Session{}
	err := row.Scan(&session.ID, &session.SessionID, &session.AvatarURL, &session.CharacterName, &session.CustomUsername, &session.CharacterID, &session.CreatedAt, &session.ExpiresAt, &session.LastAccessed)
	if err == sql.ErrNoRows {
		slog.Info("No session found in sessions table", "session_id", sessionID)
		return nil, nil
	}
	if err != nil {
		slog.Error("Failed to query session from sessions table", "error", err, "session_id", sessionID)
		return nil, err
	}
	slog.Info("Session retrieved from DB", "session_id", sessionID, "id", session.ID)
	return session, nil
}

func (r *PostgresSessionRepository) Update(ctx context.Context, s *entities.Session) error {
	query := `
        UPDATE sessions SET last_accessed = $1, custom_username = $2
        WHERE id = $3
    `
	_, err := r.db.ExecContext(ctx, query, s.LastAccessed, s.CustomUsername, s.ID)
	if err != nil {
		slog.Error("Failed to update session in sessions table", "error", err, "session_id", s.SessionID)
		return err
	}
	slog.Info("Session updated in DB", "session_id", s.SessionID, "id", s.ID)
	return nil
}
