package ports

import (
	"context"
	"time"

	"github.com/flexi-kanban/chat-service/internal/domain"
)

// ChatRepository - контракт для хранилища метаданных и сообщений чата.
type ChatRepository interface {
	// InitializeSchema - создает ключевое пространство и таблицы в хранилище.
	InitializeSchema(ctx context.Context) error
	// CreateChat - сохраняет метаданные чата.
	CreateChat(ctx context.Context, chat domain.Chat) error
	// GetChat - возвращает метаданные чата по идентификатору.
	GetChat(ctx context.Context, chatType domain.ChatType, chatID string) (*domain.Chat, error)
	// StoreMessage - сохраняет сообщение.
	StoreMessage(ctx context.Context, msg domain.Message) error
	// GetMessage - возвращает одно сообщение по идентификатору внутри чата.
	GetMessage(ctx context.Context, chatType domain.ChatType, chatID string, messageID string) (*domain.Message, error)
	// ReplaceMessage - сохраняет новую версию сообщения и удаляет предыдущую.
	ReplaceMessage(ctx context.Context, previous domain.Message, updated domain.Message) error
	// ListMessages - возвращает список сообщений с пагинацией.
	ListMessages(ctx context.Context, chatType domain.ChatType, chatID string, limit int, pagingToken string) ([]domain.Message, string, error)
	// ListUserInterlocutors - возвращает список собеседников пользователя по user-чатам.
	ListUserInterlocutors(ctx context.Context, ownerUserID string) ([]domain.UserInterlocutor, error)
	// UpdateMessageModeration - сохраняет результат модерации сообщения.
	UpdateMessageModeration(ctx context.Context, chatType domain.ChatType, chatID string, messageID string, editedAt time.Time, moderatedContent string, moderationStatus string) error
	// UpdateMessageAttachmentModeration - сохраняет результат image moderation для вложения.
	UpdateMessageAttachmentModeration(ctx context.Context, chatType domain.ChatType, chatID string, messageID string, editedAt time.Time, attachmentID string, needsBlur bool, imageHash string) error
}
