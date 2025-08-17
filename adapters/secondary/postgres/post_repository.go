package postgres

import (
	"1337b04rd/domain/entities"
	"1337b04rd/ports/repositories"
	"context"
	"database/sql"

	_ "github.com/lib/pq"
)

type PostgresPostRepository struct {
	db *sql.DB
}

func NewPostgresPostRepository(db *sql.DB) repositories.PostRepository {
	return &PostgresPostRepository{db: db}
}

func (r *PostgresPostRepository) Create(ctx context.Context, post *entities.Post) error {
	_, err := r.db.Exec(
		"INSERT INTO posts (id, title, content, image_url, user_session_id, avatar_url, username, created_at, last_comment_at, is_archived, archived_at) VALUES ($1, $2, $3, $4, $5, $6, $7, $8, $9, $10, $11)",
		post.ID, post.Title, post.Content, post.ImageURL, post.UserSessionID, post.AvatarURL, post.Username, post.CreatedAt, post.LastCommentAt, post.IsArchived, post.ArchivedAt,
	)
	return err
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
	rows, err := r.db.Query("SELECT id, title, content, created_at FROM posts")
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var posts []*entities.Post
	for rows.Next() {
		var p entities.Post
		if err := rows.Scan(&p.ID, &p.Title, &p.Content, &p.CreatedAt); err != nil {
			return nil, err
		}
		posts = append(posts, &p)
	}

	return posts, nil
}

func (r *PostgresPostRepository) Delete(ctx context.Context, id string) error {
	_, err := r.db.Exec("DELETE FROM posts WHERE id = $1", id)
	return err
}
