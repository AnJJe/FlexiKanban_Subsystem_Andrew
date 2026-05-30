package app

import (
	"fmt"
	"time"

	"github.com/flexi-kanban/chat-service/internal/domain"
	chatv1 "github.com/flexi-kanban/chat-service/proto/gen/chat/v1"
)

// FromProtoChatType - преобразует protobuf тип в доменный тип.
func FromProtoChatType(t chatv1.ChatType) (domain.ChatType, error) {
	switch t {
	case chatv1.ChatType_CHAT_TYPE_TASK:
		return domain.ChatTypeTask, nil
	case chatv1.ChatType_CHAT_TYPE_KANBAN:
		return domain.ChatTypeKanban, nil
	case chatv1.ChatType_CHAT_TYPE_PROJECT:
		return domain.ChatTypeProject, nil
	case chatv1.ChatType_CHAT_TYPE_USER:
		return domain.ChatTypeUser, nil
	default:
		return "", fmt.Errorf("unsupported chat type: %v", t)
	}
}

// FromProtoMetadata - преобразует protobuf метаданные в домен.
func FromProtoMetadata(meta *chatv1.ChatMetadata) (domain.Chat, error) {
	if meta == nil {
		return domain.Chat{}, fmt.Errorf("metadata is required")
	}

	// Валидируем тип чата.
	chatType, err := FromProtoChatType(meta.GetChatType())
	if err != nil {
		return domain.Chat{}, err
	}

	// Собираем список участников.
	members := make([]domain.Member, 0, len(meta.GetMembers()))
	for _, m := range meta.GetMembers() {
		if m == nil {
			continue
		}
		members = append(members, domain.Member{
			UserID:      m.GetUserId(),
			Role:        m.GetRole(),
			DisplayName: m.GetDisplayName(),
			AvatarURL:   m.GetAvatarUrl(),
		})
	}

	return domain.Chat{
		ID:               meta.GetChatId(),
		Type:             chatType,
		ExternalParentID: meta.GetExternalParentId(),
		Title:            meta.GetTitle(),
		AvatarURL:        meta.GetAvatarUrl(),
		Members:          members,
		SocialNetwork:    meta.GetSocialNetwork(),
		Extra:            meta.GetExtra(),
	}, nil
}

// FromProtoMessage - преобразует protobuf сообщение в домен.
func FromProtoMessage(msg *chatv1.ChatMessage) (domain.Message, error) {
	if msg == nil {
		return domain.Message{}, fmt.Errorf("message is required")
	}

	// Конвертируем тип чата.
	chatType, err := FromProtoChatType(msg.GetChatType())
	if err != nil {
		return domain.Message{}, err
	}

	// Подготавливаем данные отправителя.
	sender := domain.MessageSender{}
	if msg.GetSender() != nil {
		sender = domain.MessageSender{
			UserID:      msg.GetSender().GetUserId(),
			DisplayName: msg.GetSender().GetDisplayName(),
			AvatarURL:   msg.GetSender().GetAvatarUrl(),
			Role:        msg.GetSender().GetRole(),
		}
	}

	// Обрабатываем временную метку.
	ts := msg.GetEditedAt()
	editedAt := time.Now().UTC()
	if ts != nil {
		editedAt = ts.AsTime()
	}
	attachments, attrs := decodeAttachmentsFromAttributes(msg.GetAttributes())

	return domain.Message{
		ID:          msg.GetMessageId(),
		ChatID:      msg.GetChatId(),
		ChatType:    chatType,
		Sender:      sender,
		EditedAt:    editedAt,
		Content:     msg.GetContent(),
		Attachments: attachments,
		Status:      msg.GetStatus(),
		Attributes:  attrs,
	}, nil
}
