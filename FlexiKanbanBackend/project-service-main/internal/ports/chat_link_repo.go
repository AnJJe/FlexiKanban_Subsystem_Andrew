package ports

import (
	"context"

	"github.com/google/uuid"
	"project-service-main/internal/domain"
)

// ChatLinkRepository stores relations between chats and project entities.
type ChatLinkRepository interface {
	Create(ctx context.Context, link *domain.ChatLink) error
	ListByProject(ctx context.Context, projectID, userID uuid.UUID) ([]*domain.ChatLink, error)
	ListByBoard(ctx context.Context, projectID, boardID, userID uuid.UUID) ([]*domain.ChatLink, error)
	ListByTask(ctx context.Context, projectID, boardID, taskID, userID uuid.UUID) ([]*domain.ChatLink, error)
	GetByChatIDForUser(ctx context.Context, chatID string, userID uuid.UUID) (*domain.ChatLink, error)
	GetByScopeForUser(ctx context.Context, chatType domain.ChatType, projectID uuid.UUID, boardID, taskID *uuid.UUID, userID uuid.UUID) (*domain.ChatLink, error)
	WithScopeLock(ctx context.Context, scopeKey string, fn func(context.Context) error) error
}
