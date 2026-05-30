package websocket

import "github.com/google/uuid"

type SafeModeNotificationMetrics interface {
	ObserveSafeModeNotification(result string)
}

// SafeModeNotifier sends refresh instructions to websocket clients of a specific user.
type SafeModeNotifier struct {
	hub     *Hub
	metrics SafeModeNotificationMetrics
}

func NewSafeModeNotifier(hub *Hub, metrics ...SafeModeNotificationMetrics) *SafeModeNotifier {
	var observer SafeModeNotificationMetrics
	if len(metrics) > 0 {
		observer = metrics[0]
	}
	return &SafeModeNotifier{hub: hub, metrics: observer}
}

func (n *SafeModeNotifier) NotifySafeModeChanged(userID uuid.UUID, safeMode bool) {
	if n == nil || n.hub == nil || userID == uuid.Nil {
		if n != nil && n.metrics != nil {
			n.metrics.ObserveSafeModeNotification("skipped")
		}
		return
	}

	contentState := "uncensored"
	if safeMode {
		contentState = "censored"
	}

	event := NewEvent(
		"viewer.safe_mode.updated",
		"",
		"",
		userID.String(),
		userID.String(),
		map[string]interface{}{
			"safe_mode":        safeMode,
			"content_state":    contentState,
			"refresh_required": true,
		},
	)

	n.hub.BroadcastJSON(UserRoom(userID.String()), event)
	if n.metrics != nil {
		n.metrics.ObserveSafeModeNotification("success")
	}
}
