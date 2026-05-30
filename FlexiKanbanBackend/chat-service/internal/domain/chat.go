package domain

import (
	"errors"
	"time"
)

// ChatType - тип чата, который определяет область применения.
type ChatType string

const (
	// ChatTypeTask - чат задачи.
	ChatTypeTask ChatType = "task"
	// ChatTypeKanban - чат доски.
	ChatTypeKanban ChatType = "kanban"
	// ChatTypeProject - чат проекта.
	ChatTypeProject ChatType = "project"
	// ChatTypeUser - чат пользователя.
	ChatTypeUser ChatType = "user"
)

var (
	// ErrUnknownChatType - ошибка неизвестного типа чата.
	ErrUnknownChatType = errors.New("unknown chat type")
	// ErrNotFound - ошибка отсутствия чата.
	ErrNotFound = errors.New("chat not found")
	// ErrInvalidMessage - ошибка пустого сообщения.
	ErrInvalidMessage = errors.New("content or attachments are required")
	// ErrMessageAuthorMismatch - редактирование доступно только автору сообщения.
	ErrMessageAuthorMismatch = errors.New("message author mismatch")
)

// Chat - метаданные чата.
type Chat struct {
	// ID - уникальный идентификатор чата.
	ID string
	// Type - тип чата.
	Type ChatType
	// ExternalParentID - идентификатор родительской сущности во внешней системе.
	ExternalParentID string
	// Title - заголовок чата.
	Title string
	// AvatarURL - ссылка на аватар чата.
	AvatarURL string
	// Members - список участников.
	Members []Member
	// SocialNetwork - дополнительная информация о социальной сети.
	SocialNetwork map[string]string
	// Extra - произвольные дополнительные поля.
	Extra map[string]string
}

// Member - метаданные участника чата.
type Member struct {
	// UserID - идентификатор пользователя.
	UserID string
	// Role - роль пользователя в чате.
	Role string
	// DisplayName - отображаемое имя.
	DisplayName string
	// AvatarURL - ссылка на аватар пользователя.
	AvatarURL string
}

// UserInterlocutor - собеседник в пользовательском чате.
type UserInterlocutor struct {
	// ChatID - идентификатор user-чата.
	ChatID string
	// UserID - идентификатор собеседника.
	UserID string
	// Role - роль собеседника в чате.
	Role string
	// DisplayName - отображаемое имя собеседника.
	DisplayName string
	// AvatarURL - ссылка на аватар собеседника.
	AvatarURL string
}

// MessageSender - сведения об отправителе сообщения.
type MessageSender struct {
	// UserID - идентификатор пользователя.
	UserID string
	// DisplayName - отображаемое имя.
	DisplayName string
	// AvatarURL - ссылка на аватар.
	AvatarURL string
	// Role - роль отправителя.
	Role string
}

// AttachmentKind - тип вложения сообщения.
type AttachmentKind string

const (
	// AttachmentKindImage - изображение.
	AttachmentKindImage AttachmentKind = "image"
	// AttachmentKindFile - файл.
	AttachmentKindFile AttachmentKind = "file"
)

// MessageAttachment - вложение сообщения.
type MessageAttachment struct {
	// ID - уникальный идентификатор вложения.
	ID string `json:"id"`
	// Kind - тип вложения.
	Kind AttachmentKind `json:"kind"`
	// FileName - исходное имя файла после нормализации.
	FileName string `json:"file_name"`
	// URL - ссылка на скачивание файла.
	URL string `json:"url"`
	// ContentType - mime-тип файла.
	ContentType string `json:"content_type"`
	// SizeBytes - размер файла.
	SizeBytes int64 `json:"size_bytes"`
	// SHA256 - контрольная сумма содержимого.
	SHA256 string `json:"sha256"`
	// NeedsBlur - признак, что клиенту стоит скрывать изображение в safe-mode.
	NeedsBlur bool `json:"needs_blur,omitempty"`
	// ModerationPending - результат image moderation еще не применен.
	ModerationPending bool `json:"moderation_pending,omitempty"`
	// ModerationHash - внутренний hash для сверки результата модерации.
	ModerationHash string `json:"moderation_hash,omitempty"`
}

// Message - доменная модель сообщения.
type Message struct {
	// ID - идентификатор сообщения.
	ID string
	// ChatID - идентификатор чата.
	ChatID string
	// ChatType - тип чата.
	ChatType ChatType
	// Sender - данные отправителя.
	Sender MessageSender
	// EditedAt - время редактирования.
	EditedAt time.Time
	// Content - текст сообщения.
	Content string
	// Attachments - вложения сообщения.
	Attachments []MessageAttachment
	// ModeratedContent - текст после модерации (для safe-mode).
	ModeratedContent *string
	// ModerationStatus - состояние модерации.
	ModerationStatus string
	// Status - статус сообщения.
	Status string
	// Attributes - дополнительная мета-информация.
	Attributes map[string]string
}

// Validate - проверяет, что тип чата поддерживается.
func (t ChatType) Validate() error {
	switch t {
	case ChatTypeTask, ChatTypeKanban, ChatTypeProject, ChatTypeUser:
		return nil
	default:
		return ErrUnknownChatType
	}
}
