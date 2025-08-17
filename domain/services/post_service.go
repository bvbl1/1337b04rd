package services

import (
	"1337b04rd/domain/entities"
	"1337b04rd/ports/repositories"
	"context"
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
