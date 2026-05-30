package domain

import "github.com/google/uuid"

// UserDirectoryEntry stores basic user profile data used by project chat flows.
type UserDirectoryEntry struct {
	ID          uuid.UUID
	DisplayName string
	AvatarURL   string
	Email       string
}

// SharedProjectSummary describes a project both users can access, including nested relations.
type SharedProjectSummary struct {
	ProjectID        uuid.UUID   `json:"project_id"`
	Title            string      `json:"title"`
	ParentProjectIDs []uuid.UUID `json:"parent_project_ids,omitempty"`
	IsNested         bool        `json:"is_nested,omitempty"`
}

// UserChatParticipant describes a project participant available for direct chats.
type UserChatParticipant struct {
	ChatID         string                 `json:"chat_id"`
	UserID         uuid.UUID              `json:"user_id"`
	DisplayName    string                 `json:"display_name"`
	AvatarURL      string                 `json:"avatar_url,omitempty"`
	Email          string                 `json:"email,omitempty"`
	SharedProjects []SharedProjectSummary `json:"shared_projects,omitempty"`
}

// DirectUserChat describes an ensured direct user chat inside a project.
type DirectUserChat struct {
	ChatID      string              `json:"chat_id"`
	ChatType    ChatType            `json:"chat_type"`
	ProjectID   uuid.UUID           `json:"project_id"`
	Participant UserChatParticipant `json:"participant"`
}
