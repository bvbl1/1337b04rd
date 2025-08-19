package postgres

import (
	"1337b04rd/domain/entities"
	"1337b04rd/ports/repositories"
	"context"
	"database/sql"
	"log/slog"

	_ "github.com/lib/pq"
)

type PostgresPostRepository struct {
	db *sql.DB
}

func NewPostgresPostRepository(db *sql.DB) repositories.PostRepository {
	return &PostgresPostRepository{db: db}
}

func (r *PostgresPostRepository) Create(ctx context.Context, post *entities.Post) error {
	query := `
		INSERT INTO posts (id, title, content, image_url, user_session_id, avatar_url, username, created_at, last_comment_at, is_archived, archived_at) 
		VALUES ($1, $2, $3, $4, $5, $6, $7, $8, $9, $10, $11)
		`
	_, err := r.db.ExecContext(ctx, query,
		post.ID, post.Title, post.Content, post.ImageURL, post.UserSessionID,
		post.AvatarURL, post.Username, post.CreatedAt, post.LastCommentAt,
		post.IsArchived, post.ArchivedAt)
	if err != nil {
		slog.Error("Failed to insert post into posts table", "error", err, "postID", post.ID)
		return err
	}
	slog.Info("Post saved to DB", "post_id", post.ID, "user_session_id", post.UserSessionID)
	return nil
}

func (r *PostgresPostRepository) GetById(ctx context.Context, id string) (*entities.Post, error) {
	row := r.db.QueryRow("SELECT id, title, content, created_at FROM posts WHERE id = $1", id)

	var p entities.Post
	err := row.Scan(&p.ID, &p.Title, &p.Content, &p.CreatedAt)
	if err != nil {
		return nil, err
	}
	return &p, nil
}

func (r *PostgresPostRepository) List(ctx context.Context) ([]*entities.Post, error) {
	query := `
		SELECT id, title, content, image_url, user_session_id, avatar_url, username, created_at, last_comment_at, is_archived, archived_at
		FROM posts WHERE is_archived = FALSE
		ORDER BY created_at DESC
	`
	rows, err := r.db.QueryContext(ctx, query)
	if err != nil {
		slog.Error("Failed to query posts", "error", err)
		return nil, err
	}
	defer rows.Close()

	var posts []*entities.Post
	for rows.Next() {
		post := &entities.Post{}
		err := rows.Scan(&post.ID, &post.Title, &post.Content, &post.ImageURL, &post.UserSessionID,
			&post.AvatarURL, &post.Username, &post.CreatedAt, &post.LastCommentAt,
			&post.IsArchived, &post.ArchivedAt)
		if err != nil {
			slog.Error("Failed to scan post", "error", err)
			return nil, err
		}
		posts = append(posts, post)
	}
	if err := rows.Err(); err != nil {
		slog.Error("Error iterating posts", "error", err)
		return nil, err
	}
	slog.Info("Fetched posts", "count", len(posts))
	return posts, nil
}

func (r *PostgresPostRepository) Delete(ctx context.Context, id string) error {
	_, err := r.db.Exec("DELETE FROM posts WHERE id = $1", id)
	return err
}
