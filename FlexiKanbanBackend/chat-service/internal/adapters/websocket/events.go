package websocket

import (
	"strings"
	"time"

	"github.com/flexi-kanban/chat-service/internal/domain"
)

// Event - пейлоад вебсокета для клиентов.
type Event struct {
	// Type - тип события.
	Type string `json:"type"`
	// Message - пейлоад сообщения, если есть.
	Message *MessagePayload `json:"message,omitempty"`
	// UserProfile - пейлоад обновления данных пользователя.
	UserProfile *UserProfilePayload `json:"user_profile,omitempty"`
	// Data - дополнительные данные для служебных websocket-событий.
	Data map[string]any `json:"data,omitempty"`
	// Error - описание ошибки, если есть.
	Error string `json:"error,omitempty"`
}

// MessagePayload - пейлоад сообщения для вебсокета.
type MessagePayload struct {
	// ID - идентификатор сообщения.
	ID string `json:"id"`
	// ChatID - идентификатор чата.
	ChatID string `json:"chat_id"`
	// ChatType - тип чата.
	ChatType string `json:"chat_type"`
	// Sender - данные отправителя.
	Sender MessageSenderPayload `json:"sender"`
	// EditedAt - время редактирования.
	EditedAt time.Time `json:"edited_at"`
	// Content - текст сообщения.
	Content string `json:"content"`
	// Attachments - вложения сообщения.
	Attachments []MessageAttachmentPayload `json:"attachments,omitempty"`
	// ModerationStatus - состояние текстовой модерации.
	ModerationStatus string `json:"moderation_status,omitempty"`
	// Status - статус сообщения.
	Status string `json:"status"`
	// Attributes - дополнительные данные.
	Attributes map[string]string `json:"attributes"`
	// ModerationPending - true пока text moderation ещё не завершилась.
	ModerationPending bool `json:"moderation_pending"`
	// ModerationNotice - подсказка для клиента при длительном ожидании.
	ModerationNotice string `json:"moderation_notice"`
}

// MessageAttachmentPayload - вложение сообщения для вебсокета.
type MessageAttachmentPayload struct {
	// ID - идентификатор вложения.
	ID string `json:"id"`
	// Kind - тип вложения.
	Kind string `json:"kind"`
	// FileName - имя файла.
	FileName string `json:"file_name"`
	// URL - ссылка на скачивание.
	URL string `json:"url"`
	// ContentType - mime-тип.
	ContentType string `json:"content_type"`
	// SizeBytes - размер файла.
	SizeBytes int64 `json:"size_bytes"`
	// SHA256 - контрольная сумма.
	SHA256 string `json:"sha256"`
	// NeedsBlur - вложение нужно блюрить в safe-mode.
	NeedsBlur bool `json:"needs_blur,omitempty"`
	// ModerationPending - image moderation еще не завершена.
	ModerationPending bool `json:"moderation_pending,omitempty"`
}

// MessageSenderPayload - пейлоад отправителя для вебсокета.
type MessageSenderPayload struct {
	// UserID - идентификатор пользователя.
	UserID string `json:"user_id"`
	// DisplayName - отображаемое имя.
	DisplayName string `json:"display_name"`
	// AvatarURL - ссылка на аватар.
	AvatarURL string `json:"avatar_url"`
	// Role - роль в чате.
	Role string `json:"role"`
}

// UserProfilePayload - пейлоад обновления профиля пользователя в чате.
type UserProfilePayload struct {
	// UserID - идентификатор пользователя.
	UserID string `json:"user_id"`
	// DisplayName - отображаемое имя.
	DisplayName string `json:"display_name"`
	// AvatarURL - ссылка на аватар.
	AvatarURL string `json:"avatar_url"`
}

// NewMessageEvent - собирает событие вебсокета по сообщению.
func NewMessageEvent(msg domain.Message) Event {
	return newMessageEvent("message.created", msg)
}

// NewEditedMessageEvent - собирает событие редактирования сообщения.
func NewEditedMessageEvent(msg domain.Message) Event {
	return newMessageEvent("message.edited", msg)
}

func newMessageEvent(eventType string, msg domain.Message) Event {
	// Перепаковываем доменное сообщение в пейлоад.
	payload := MessagePayload{
		ID:       msg.ID,
		ChatID:   msg.ChatID,
		ChatType: string(msg.ChatType),
		Sender: MessageSenderPayload{
			UserID:      msg.Sender.UserID,
			DisplayName: msg.Sender.DisplayName,
			AvatarURL:   msg.Sender.AvatarURL,
			Role:        msg.Sender.Role,
		},
		EditedAt: msg.EditedAt,
		Content:  msg.Content,
		Attachments: func() []MessageAttachmentPayload {
			if len(msg.Attachments) == 0 {
				return nil
			}
			items := make([]MessageAttachmentPayload, 0, len(msg.Attachments))
			for _, item := range msg.Attachments {
				items = append(items, MessageAttachmentPayload{
					ID:                item.ID,
					Kind:              string(item.Kind),
					FileName:          item.FileName,
					URL:               item.URL,
					ContentType:       item.ContentType,
					SizeBytes:         item.SizeBytes,
					SHA256:            item.SHA256,
					NeedsBlur:         item.NeedsBlur,
					ModerationPending: item.ModerationPending,
				})
			}
			return items
		}(),
		ModerationStatus:  msg.ModerationStatus,
		Status:            msg.Status,
		Attributes:        msg.Attributes,
		ModerationPending: messageTextModerationPending(msg),
	}
	return Event{Type: eventType, Message: &payload}
}

func messageTextModerationPending(msg domain.Message) bool {
	if strings.TrimSpace(msg.Content) == "" {
		return false
	}
	if msg.ModerationStatus != domain.ModerationStatusPending {
		return false
	}
	return msg.ModeratedContent == nil || strings.TrimSpace(*msg.ModeratedContent) == ""
}

// NewErrorEvent - собирает событие ошибки для вебсокета.
func NewErrorEvent(message string) Event {
	return Event{Type: "error", Error: message}
}

// NewSafeModeUpdatedEvent builds a websocket event notifying a viewer about safe-mode change.
func NewSafeModeUpdatedEvent(safeMode bool) Event {
	contentState := "uncensored"
	if safeMode {
		contentState = "censored"
	}
	return Event{
		Type: "viewer.safe_mode.updated",
		Data: map[string]any{
			"safe_mode":        safeMode,
			"content_state":    contentState,
			"refresh_required": true,
		},
	}
}

// NewUserProfileUpdatedEvent builds a websocket event notifying chat viewers about a user profile change.
func NewUserProfileUpdatedEvent(profile domain.UserProfile) Event {
	return Event{
		Type: "user.profile.updated",
		UserProfile: &UserProfilePayload{
			UserID:      profile.UserID,
			DisplayName: profile.DisplayName,
			AvatarURL:   profile.AvatarURL,
		},
		Data: map[string]any{
			"refresh_required": false,
		},
	}
}
