package websocket

import (
	"strings"

	"github.com/google/uuid"
)

// RecentGlobalUserChatNotifier notifies user-room subscribers that the recent global DM list changed.
type RecentGlobalUserChatNotifier struct {
	hub *Hub
}

func NewRecentGlobalUserChatNotifier(hub *Hub) *RecentGlobalUserChatNotifier {
	return &RecentGlobalUserChatNotifier{hub: hub}
}

func (n *RecentGlobalUserChatNotifier) NotifyRecentGlobalUserChatUpdated(chatID string, actorUserID uuid.UUID, userIDs []uuid.UUID) {
	if n == nil || n.hub == nil {
		return
	}

	trimmedChatID := strings.TrimSpace(chatID)
	if trimmedChatID == "" || len(userIDs) == 0 {
		return
	}

	event := NewEvent(
		"chat.user.recent.updated",
		"",
		"",
		trimmedChatID,
		uuidToString(actorUserID),
		map[string]interface{}{
			"chat_id":          trimmedChatID,
			"chat_type":        "user",
			"scope":            "global",
			"refresh_required": true,
		},
	)

	seen := make(map[uuid.UUID]struct{}, len(userIDs))
	for _, userID := range userIDs {
		if userID == uuid.Nil {
			continue
		}
		if _, exists := seen[userID]; exists {
			continue
		}
		seen[userID] = struct{}{}
		n.hub.BroadcastJSON(UserRoom(userID.String()), event)
	}
}
