package ports

import (
	"context"

	chatevent "github.com/flexi-kanban/chat-service/proto/gen/chat/event/v1"
)

// ChatEventPublisher - контракт публикации чат-событий в поток.
type ChatEventPublisher interface {
	// Publish - публикует событие в поток событий.
	Publish(ctx context.Context, event *chatevent.ChatEvent) error
	// Close - корректно завершает работу публикатора.
	Close(ctx context.Context) error
}
