package http

import (
	"testing"
	"time"

	projectservice "github.com/flexi-kanban/chat-service/internal/adapters/projectservice"
	"github.com/flexi-kanban/chat-service/internal/domain"
)

func TestParseChatType(t *testing.T) {
	chatType, err := parseChatType(" TASK ")
	if err != nil {
		t.Fatal(err)
	}
	if chatType != domain.ChatTypeTask {
		t.Fatal("expected task type")
	}
	_, err = parseChatType("bad")
	if err == nil {
		t.Fatal("expected invalid chat type error")
	}
}

func TestDomainMappers(t *testing.T) {
	members := toDomainMembers([]memberPayload{{UserID: "  u1  ", Role: " admin "}})
	if len(members) != 1 {
		t.Fatal("expected one member")
	}
	if members[0].UserID != "u1" {
		t.Fatal("expected trimmed user id")
	}
	if members[0].Role != "admin" {
		t.Fatal("expected trimmed role")
	}
}

func TestToMessageResponseSafeMode(t *testing.T) {
	moderated := "safe"
	msg := domain.Message{
		ID:               "m1",
		ChatID:           "c1",
		ChatType:         domain.ChatTypeTask,
		EditedAt:         time.Now().UTC(),
		Content:          "raw",
		ModeratedContent: &moderated,
		Attachments:      []domain.MessageAttachment{{ID: "a1", Kind: domain.AttachmentKindFile, FileName: "doc.txt"}},
	}
	safe := toMessageResponse(msg, true)
	if safe.Content != "safe" {
		t.Fatal("expected moderated content in safe mode")
	}
	normal := toMessageResponse(msg, false)
	if normal.Content != "raw" {
		t.Fatal("expected raw content outside safe mode")
	}
	if len(normal.Attachments) != 1 {
		t.Fatal("expected attachment mapping")
	}

	pending := domain.Message{
		ID:       "m2",
		ChatID:   "c1",
		ChatType: domain.ChatTypeTask,
		EditedAt: time.Now().UTC(),
		Content:  "raw forbidden",
	}
	pendingResp := toMessageResponse(pending, true)
	if pendingResp.Content != "Content is being moderated" {
		t.Fatal("expected placeholder content in safe mode while moderation is pending")
	}
}

func TestIsMultipartContentType(t *testing.T) {
	if !isMultipartContentType("multipart/form-data; boundary=x") {
		t.Fatal("expected multipart detection")
	}
	if isMultipartContentType("application/json") {
		t.Fatal("expected non-multipart detection")
	}
}

func TestApplySenderDefaults(t *testing.T) {
	msg := domain.Message{
		Sender: domain.MessageSender{
			Role: "member",
		},
	}
	claims := &projectservice.TokenClaims{
		UserID:      "user-1",
		DisplayName: "Alice",
		AvatarURL:   "/avatars/user-1/avatar.png",
	}

	applySenderDefaults(&msg, claims)

	if msg.Sender.UserID != "user-1" {
		t.Fatalf("expected sender user id to be filled")
	}
	if msg.Sender.DisplayName != "Alice" {
		t.Fatalf("expected sender display name to be filled")
	}
	if msg.Sender.AvatarURL != "/avatars/user-1/avatar.png" {
		t.Fatalf("expected sender avatar url to be filled")
	}
	if msg.Sender.Role != "member" {
		t.Fatalf("expected sender role to remain unchanged")
	}
}

func TestMessageForViewer(t *testing.T) {
	moderated := "safe"
	msg := domain.Message{
		Content:          "raw",
		ModeratedContent: &moderated,
	}

	visible := messageForViewer(msg, false)
	if visible.Content != "raw" {
		t.Fatalf("expected raw content outside safe mode")
	}

	censored := messageForViewer(msg, true)
	if censored.Content != "safe" {
		t.Fatalf("expected moderated content in safe mode")
	}

	pending := messageForViewer(domain.Message{Content: "raw"}, true)
	if pending.Content != "Content is being moderated" {
		t.Fatalf("expected placeholder while moderation is pending")
	}
}
