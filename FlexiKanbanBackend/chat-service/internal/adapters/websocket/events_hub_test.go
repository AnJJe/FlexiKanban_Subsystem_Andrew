package websocket

import (
	"testing"
	"time"

	"github.com/flexi-kanban/chat-service/internal/domain"
)

func TestEventBuilders(t *testing.T) {
	msg := domain.Message{
		ID:               "m1",
		ChatID:           "c1",
		ChatType:         domain.ChatTypeTask,
		EditedAt:         time.Date(2026, 1, 1, 0, 0, 0, 0, time.UTC),
		Content:          "hello",
		ModerationStatus: domain.ModerationStatusPending,
		Attachments:      []domain.MessageAttachment{{ID: "a1", Kind: domain.AttachmentKindFile, FileName: "doc.txt"}},
	}
	event := NewMessageEvent(msg)
	if event.Type != "message.created" {
		t.Fatal("expected message.created type")
	}
	if event.Message == nil {
		t.Fatal("expected message payload")
	}
	if len(event.Message.Attachments) != 1 {
		t.Fatal("expected one attachment")
	}
	if event.Message.ModerationStatus != domain.ModerationStatusPending {
		t.Fatal("expected moderation status in websocket payload")
	}
	if !event.Message.ModerationPending {
		t.Fatal("expected moderation pending in websocket payload")
	}
	editedEvent := NewEditedMessageEvent(msg)
	if editedEvent.Type != "message.edited" {
		t.Fatal("expected message.edited type")
	}
	errEvent := NewErrorEvent("boom")
	if errEvent.Type != "error" {
		t.Fatal("expected error type")
	}
	if errEvent.Error != "boom" {
		t.Fatal("expected error payload")
	}
	safeModeEvent := NewSafeModeUpdatedEvent(true)
	if safeModeEvent.Type != "viewer.safe_mode.updated" {
		t.Fatal("expected viewer.safe_mode.updated type")
	}
	if safeModeEvent.Data["safe_mode"] != true {
		t.Fatal("expected safe mode payload")
	}
	profileEvent := NewUserProfileUpdatedEvent(domain.UserProfile{
		UserID:      "user-1",
		DisplayName: "Alice",
		AvatarURL:   "/avatars/user-1/a.png",
	})
	if profileEvent.Type != "user.profile.updated" {
		t.Fatal("expected user.profile.updated type")
	}
	if profileEvent.UserProfile == nil || profileEvent.UserProfile.UserID != "user-1" {
		t.Fatal("expected user profile payload")
	}
}

func TestHubJoinLeaveAndBroadcast(t *testing.T) {
	hub := NewHub()
	room := ChatRoom("chat-1")
	if room != "chat:chat-1" {
		t.Fatal("unexpected room name")
	}
	client := &Client{send: make(chan []byte, 2), closed: make(chan struct{})}
	hub.Join(room, client)
	hub.SetRoomInfo(room, RoomInfo{ChatID: "chat-1", ChatType: "task"})
	hub.Broadcast(room, []byte("payload"))
	if len(client.send) != 1 {
		t.Fatal("expected payload in queue")
	}
	hub.BroadcastJSON(room, map[string]string{"type": "ok"})
	if len(client.send) != 2 {
		t.Fatal("expected json payload in queue")
	}
	hub.Leave(room, client)
	if len(hub.rooms) != 0 {
		t.Fatal("expected empty rooms after leave")
	}
	if len(hub.Rooms()) != 0 {
		t.Fatal("expected empty room metadata after leave")
	}
}
