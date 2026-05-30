package websocket

import (
	"encoding/json"
	"testing"

	"github.com/google/uuid"
)

func TestSafeModeNotifierBroadcastsOnlyToUserRoom(t *testing.T) {
	t.Parallel()

	hub := NewHub()
	notifier := NewSafeModeNotifier(hub)
	userID := uuid.New()

	targetClient := &Client{
		send:   make(chan []byte, 1),
		closed: make(chan struct{}),
	}
	otherClient := &Client{
		send:   make(chan []byte, 1),
		closed: make(chan struct{}),
	}

	hub.Join(UserRoom(userID.String()), targetClient)
	hub.Join(ProjectRoom(uuid.New().String()), otherClient)

	notifier.NotifySafeModeChanged(userID, true)

	select {
	case payload := <-targetClient.send:
		var event Event
		if err := json.Unmarshal(payload, &event); err != nil {
			t.Fatalf("decode event: %v", err)
		}
		if event.Type != "viewer.safe_mode.updated" {
			t.Fatalf("expected.type=viewer.safe_mode.updated actual.type=%s", event.Type)
		}
		if event.EntityID != userID.String() {
			t.Fatalf("expected.entityID=%s actual.entityID=%s", userID, event.EntityID)
		}
		if event.Data["safe_mode"] != true {
			t.Fatalf("expected.safe_mode=true actual.safe_mode=%v", event.Data["safe_mode"])
		}
		if event.Data["content_state"] != "censored" {
			t.Fatalf("expected.content_state=censored actual.content_state=%v", event.Data["content_state"])
		}
	default:
		t.Fatalf("expected websocket payload for target user room")
	}

	select {
	case payload := <-otherClient.send:
		t.Fatalf("unexpected payload for unrelated room: %s", string(payload))
	default:
	}
}
