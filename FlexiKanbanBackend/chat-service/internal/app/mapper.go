package app

import (
	"github.com/flexi-kanban/chat-service/internal/domain"
	chatv1 "github.com/flexi-kanban/chat-service/proto/gen/chat/v1"
	"google.golang.org/protobuf/types/known/timestamppb"
)

// ToProtoMetadata - преобразует доменный чат в protobuf метаданные.
func ToProtoMetadata(chat domain.Chat) *chatv1.ChatMetadata {
	// Преобразуем участников в protobuf формат.
	members := make([]*chatv1.ChatMember, 0, len(chat.Members))
	for _, member := range chat.Members {
		members = append(members, &chatv1.ChatMember{
			UserId:      member.UserID,
			Role:        member.Role,
			DisplayName: member.DisplayName,
			AvatarUrl:   member.AvatarURL,
		})
	}

	return &chatv1.ChatMetadata{
		ChatId:           chat.ID,
		ChatType:         ToProtoChatType(chat.Type),
		ExternalParentId: chat.ExternalParentID,
		Title:            chat.Title,
		AvatarUrl:        chat.AvatarURL,
		Members:          members,
		SocialNetwork:    chat.SocialNetwork,
		Extra:            chat.Extra,
	}
}

// ToProtoMessage - преобразует доменное сообщение в protobuf.
func ToProtoMessage(msg domain.Message) *chatv1.ChatMessage {
	attrs := encodeAttachmentsToAttributes(msg.Attributes, msg.Attachments)
	return &chatv1.ChatMessage{
		MessageId: msg.ID,
		ChatId:    msg.ChatID,
		ChatType:  ToProtoChatType(msg.ChatType),
		Sender: &chatv1.MessageSender{
			UserId:      msg.Sender.UserID,
			DisplayName: msg.Sender.DisplayName,
			AvatarUrl:   msg.Sender.AvatarURL,
			Role:        msg.Sender.Role,
		},
		EditedAt:   timestamppb.New(msg.EditedAt),
		Content:    msg.Content,
		Status:     msg.Status,
		Attributes: attrs,
	}
}

// ToProtoChatType - преобразует доменный тип в protobuf тип.
func ToProtoChatType(t domain.ChatType) chatv1.ChatType {
	switch t {
	case domain.ChatTypeTask:
		return chatv1.ChatType_CHAT_TYPE_TASK
	case domain.ChatTypeKanban:
		return chatv1.ChatType_CHAT_TYPE_KANBAN
	case domain.ChatTypeProject:
		return chatv1.ChatType_CHAT_TYPE_PROJECT
	case domain.ChatTypeUser:
		return chatv1.ChatType_CHAT_TYPE_USER
	default:
		return chatv1.ChatType_CHAT_TYPE_UNSPECIFIED
	}
}
