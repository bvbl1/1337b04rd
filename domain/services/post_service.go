package services

import (
	"1337b04rd/domain/entities"
	"1337b04rd/ports/repositories"
	"context"
	"errors"
	"log/slog"
)

type PostService struct {
	postRepo repositories.PostRepository
}

func NewPostgresPostService(postRepo repositories.PostRepository) *PostService {
	return &PostService{postRepo: postRepo}
}

func (s *PostService) CreatePost(ctx context.Context, post *entities.Post) error {
	if err := post.Validate(); err != nil {
		return err
	}

	return s.postRepo.Create(ctx, post)
}

func (s *PostService) GetById(ctx context.Context, id string) (*entities.Post, error) {
	if id == "" {
		return nil, errors.New("ID string is empty")
	}
	return s.postRepo.GetById(ctx, id)
}

func (s *PostService) List(ctx context.Context) ([]*entities.Post, error) {
	posts, err := s.postRepo.List(ctx)
	if err != nil {
		slog.Error("Failed to fetch posts from DB", "error", err)
		return nil, err
	}
	return posts, nil
}

func (s *PostService) Delete(ctx context.Context, id string) error {
	if id == "" {
		return errors.New("ID string is empty")
	}
	return s.Delete(ctx, id)
}
