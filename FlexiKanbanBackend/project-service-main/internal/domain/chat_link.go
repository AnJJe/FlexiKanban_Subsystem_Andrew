package domain

import (
	"errors"
	"strings"
	"time"

	"github.com/google/uuid"
)

// ChatType describes chat scope.
type ChatType string

const (
	ChatTypeTask    ChatType = "task"
	ChatTypeKanban  ChatType = "kanban"
	ChatTypeProject ChatType = "project"
	ChatTypeUser    ChatType = "user"
)

var ErrInvalidChatType = errors.New("invalid chat type")

// ParseChatType validates and normalizes the chat type.
func ParseChatType(raw string) (ChatType, error) {
	value := strings.TrimSpace(raw)
	if value == "" {
		return "", ErrInvalidChatType
	}
	chatType := ChatType(strings.ToLower(value))
	if err := chatType.Validate(); err != nil {
		return "", err
	}
	return chatType, nil
}

// Validate ensures chat type is supported.
func (t ChatType) Validate() error {
	switch t {
	case ChatTypeTask, ChatTypeKanban, ChatTypeProject, ChatTypeUser:
		return nil
	default:
		return ErrInvalidChatType
	}
}

// ChatLink ties a chat to a project/board/task.
type ChatLink struct {
	ID        uuid.UUID  `json:"id"`
	ChatID    string     `json:"chat_id"`
	ChatType  ChatType   `json:"chat_type"`
	ProjectID uuid.UUID  `json:"project_id"`
	BoardID   *uuid.UUID `json:"board_id,omitempty"`
	TaskID    *uuid.UUID `json:"task_id,omitempty"`
	CreatedBy uuid.UUID  `json:"created_by"`
	CreatedAt time.Time  `json:"created_at"`
}
