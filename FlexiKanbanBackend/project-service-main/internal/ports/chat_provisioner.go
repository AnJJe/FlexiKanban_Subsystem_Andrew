package ports

import (
	"context"

	"project-service-main/internal/domain"
)

// CreateChatInput contains metadata needed to create a chat in chat-service.
type CreateChatInput struct {
	ChatID           string
	ChatType         domain.ChatType
	ExternalParentID string
	Title            string
	AvatarURL        string
	Members          []ChatMemberInput
	Extra            map[string]string
}

// ChatMemberInput contains chat member metadata for provisioned chats.
type ChatMemberInput struct {
	UserID      string
	Role        string
	DisplayName string
	AvatarURL   string
}

// ChatProvisioner creates chats in the external chat-service.
type ChatProvisioner interface {
	CreateChat(ctx context.Context, input CreateChatInput) error
}
