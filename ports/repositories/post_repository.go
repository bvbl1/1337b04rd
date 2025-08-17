package repositories

import (
	"1337b04rd/domain/entities"
	"context"
)

type PostRepository interface {
	Create(ctx context.Context, post *entities.Post) error
	GetById(ctx context.Context, id string) (*entities.Post, error)
	List(ctx context.Context) ([]*entities.Post, error)
	Delete(ctx context.Context, id string) error
}
