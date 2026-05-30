package ports

import (
	"context"

	"github.com/flexi-kanban/chat-service/internal/domain"
)

type ModerationPublisher interface {
	PublishModeration(ctx context.Context, job domain.ModerationJob) error
	Close(ctx context.Context) error
}
