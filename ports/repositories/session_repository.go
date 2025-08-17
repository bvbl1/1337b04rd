package repositories

import (
	"1337b04rd/domain/entities"
	"context"
)

type SessionRepository interface {
	Save(ctx context.Context, session *entities.Session) error
	FindBySessionId(ctx context.Context, sessionId string) (*entities.Session, error)
	Update(ctx context.Context, session *entities.Session) error
}
