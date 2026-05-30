package domain

import (
	"time"

	"github.com/google/uuid"
)

// GlobalUserChatLink stores a site-wide direct chat relation between two users.
type GlobalUserChatLink struct {
	ID            uuid.UUID `json:"id"`
	ChatID        string    `json:"chat_id"`
	ChatType      ChatType  `json:"chat_type"`
	MemberAUserID uuid.UUID `json:"member_a_user_id"`
	MemberBUserID uuid.UUID `json:"member_b_user_id"`
	CreatedBy     uuid.UUID `json:"created_by"`
	CreatedAt     time.Time `json:"created_at"`
}

// GlobalDirectUserChat describes an ensured site-wide direct user chat.
type GlobalDirectUserChat struct {
	ChatID      string              `json:"chat_id"`
	ChatType    ChatType            `json:"chat_type"`
	Participant UserChatParticipant `json:"participant"`
}

// RecentGlobalUserChat describes a site-wide direct chat counterpart for Recent lists.
type RecentGlobalUserChat struct {
	ChatID         string    `json:"chat_id"`
	UserID         uuid.UUID `json:"user_id"`
	DisplayName    string    `json:"display_name"`
	AvatarURL      string    `json:"avatar_url,omitempty"`
	Email          string    `json:"email,omitempty"`
	LastActivityAt time.Time `json:"last_activity_at"`
}
