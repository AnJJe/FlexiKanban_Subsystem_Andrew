package chatsync

import (
	"fmt"
	"strings"
)

type LinkType string

const (
	LinkTypeProject LinkType = "project_chat"
	LinkTypeKanban  LinkType = "kanban_chat"
	LinkTypeTask    LinkType = "task_chat"
	LinkTypeUser    LinkType = "user_chat"
)

func ParseLinkType(raw string) (LinkType, error) {
	val := strings.TrimSpace(strings.ToLower(raw))
	switch val {
	case string(LinkTypeProject):
		return LinkTypeProject, nil
	case string(LinkTypeKanban):
		return LinkTypeKanban, nil
	case string(LinkTypeTask):
		return LinkTypeTask, nil
	case string(LinkTypeUser):
		return LinkTypeUser, nil
	default:
		return "", fmt.Errorf("unknown link type: %s", raw)
	}
}

func (lt LinkType) Table() (string, string, error) {
	switch lt {
	case LinkTypeProject:
		return "project_chat_postgres", "project_id", nil
	case LinkTypeKanban:
		return "kanban_chat_postgres", "kanban_id", nil
	case LinkTypeTask:
		return "task_chat_postgres", "task_id", nil
	case LinkTypeUser:
		return "user_chat_postgres", "id", nil
	default:
		return "", "", fmt.Errorf("unknown link type: %s", lt)
	}
}

type MemberSnapshot struct {
	UserID      string `json:"user_id"`
	Role        string `json:"role,omitempty"`
	DisplayName string `json:"display_name,omitempty"`
	AvatarURL   string `json:"avatar_url,omitempty"`
}

type MessageSnapshot struct {
	MessageID  string            `json:"message_id"`
	ChatID     string            `json:"chat_id"`
	ChatType   string            `json:"chat_type"`
	Sender     MemberSnapshot    `json:"sender"`
	EditedAt   string            `json:"edited_at"`
	Content    string            `json:"content"`
	Status     string            `json:"status,omitempty"`
	Attributes map[string]string `json:"attributes,omitempty"`
}
