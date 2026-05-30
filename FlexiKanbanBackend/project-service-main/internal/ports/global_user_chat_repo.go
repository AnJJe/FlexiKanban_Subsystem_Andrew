package ports

import (
	"context"

	"github.com/google/uuid"
	"project-service-main/internal/domain"
)

// GlobalUserChatRepository stores site-wide direct-message links between users.
type GlobalUserChatRepository interface {
	Create(ctx context.Context, link *domain.GlobalUserChatLink) error
	GetByChatIDForUser(ctx context.Context, chatID string, userID uuid.UUID) (*domain.GlobalUserChatLink, error)
	ListRecentByUser(ctx context.Context, userID uuid.UUID) ([]domain.RecentGlobalUserChat, error)
	WithScopeLock(ctx context.Context, scopeKey string, fn func(context.Context) error) error
}
