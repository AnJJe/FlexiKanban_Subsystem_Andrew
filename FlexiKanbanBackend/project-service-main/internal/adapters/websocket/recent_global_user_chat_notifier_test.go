package websocket

import (
	"encoding/json"
	"testing"

	"github.com/google/uuid"
)

func TestRecentGlobalUserChatNotifierBroadcastsToAllUserRooms(t *testing.T) {
	t.Parallel()

	hub := NewHub()
	notifier := NewRecentGlobalUserChatNotifier(hub)
	actorUserID := uuid.New()
	firstUserID := uuid.New()
	secondUserID := uuid.New()
	chatID := uuid.New().String()

	firstClient := &Client{
		send:   make(chan []byte, 1),
		closed: make(chan struct{}),
	}
	secondClient := &Client{
		send:   make(chan []byte, 1),
		closed: make(chan struct{}),
	}
	otherClient := &Client{
		send:   make(chan []byte, 1),
		closed: make(chan struct{}),
	}

	hub.Join(UserRoom(firstUserID.String()), firstClient)
	hub.Join(UserRoom(secondUserID.String()), secondClient)
	hub.Join(ProjectRoom(uuid.New().String()), otherClient)

	notifier.NotifyRecentGlobalUserChatUpdated(chatID, actorUserID, []uuid.UUID{firstUserID, secondUserID, firstUserID})

	assertRecentChatEvent := func(t *testing.T, client *Client) {
		t.Helper()

		select {
		case payload := <-client.send:
			var event Event
			if err := json.Unmarshal(payload, &event); err != nil {
				t.Fatalf("decode event: %v", err)
			}
			if event.Type != "chat.user.recent.updated" {
				t.Fatalf("expected.type=chat.user.recent.updated actual.type=%s", event.Type)
			}
			if event.EntityID != chatID {
				t.Fatalf("expected.entityID=%s actual.entityID=%s", chatID, event.EntityID)
			}
			if event.ActorID != actorUserID.String() {
				t.Fatalf("expected.actorID=%s actual.actorID=%s", actorUserID, event.ActorID)
			}
			if event.Data["chat_id"] != chatID {
				t.Fatalf("expected.chat_id=%s actual.chat_id=%v", chatID, event.Data["chat_id"])
			}
			if event.Data["chat_type"] != "user" {
				t.Fatalf("expected.chat_type=user actual.chat_type=%v", event.Data["chat_type"])
			}
			if event.Data["scope"] != "global" {
				t.Fatalf("expected.scope=global actual.scope=%v", event.Data["scope"])
			}
			if event.Data["refresh_required"] != true {
				t.Fatalf("expected.refresh_required=true actual.refresh_required=%v", event.Data["refresh_required"])
			}
		default:
			t.Fatalf("expected websocket payload for target user room")
		}
	}

	assertRecentChatEvent(t, firstClient)
	assertRecentChatEvent(t, secondClient)

	select {
	case payload := <-otherClient.send:
		t.Fatalf("unexpected payload for unrelated room: %s", string(payload))
	default:
	}
}
