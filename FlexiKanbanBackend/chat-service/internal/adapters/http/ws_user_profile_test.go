package http

import (
	"context"
	"encoding/json"
	"testing"

	wsadapter "github.com/flexi-kanban/chat-service/internal/adapters/websocket"
	"github.com/flexi-kanban/chat-service/internal/domain"
)

type profileBroadcastChatServiceMock struct {
	chats    map[string]*domain.Chat
	messages map[string][]domain.Message
}

func (m *profileBroadcastChatServiceMock) InitializeSchema(context.Context) error { return nil }

func (m *profileBroadcastChatServiceMock) CreateChat(context.Context, domain.Chat) (*domain.Chat, error) {
	return nil, nil
}

func (m *profileBroadcastChatServiceMock) GetChat(_ context.Context, chatType domain.ChatType, chatID string) (*domain.Chat, error) {
	if chat, ok := m.chats[string(chatType)+":"+chatID]; ok {
		copyChat := *chat
		return &copyChat, nil
	}
	return nil, domain.ErrNotFound
}

func (m *profileBroadcastChatServiceMock) PostMessage(context.Context, domain.Message) (*domain.Message, error) {
	return nil, nil
}

func (m *profileBroadcastChatServiceMock) EditMessage(context.Context, domain.ChatType, string, string, string, string) (*domain.Message, error) {
	return nil, nil
}

func (m *profileBroadcastChatServiceMock) ListMessages(_ context.Context, chatType domain.ChatType, chatID string, _ int, _ string) ([]domain.Message, string, error) {
	items := m.messages[string(chatType)+":"+chatID]
	cloned := make([]domain.Message, 0, len(items))
	cloned = append(cloned, items...)
	return cloned, "", nil
}

func (m *profileBroadcastChatServiceMock) SearchUserInterlocutors(context.Context, string, string, int) ([]domain.UserInterlocutor, error) {
	return nil, nil
}

func TestBroadcastUserProfileUpdateTargetsRelevantChatRoom(t *testing.T) {
	svc := &profileBroadcastChatServiceMock{
		chats: map[string]*domain.Chat{
			"task:chat-1": {
				ID:   "chat-1",
				Type: domain.ChatTypeTask,
				Members: []domain.Member{
					{UserID: "user-1"},
				},
			},
			"task:chat-2": {
				ID:   "chat-2",
				Type: domain.ChatTypeTask,
				Members: []domain.Member{
					{UserID: "user-2"},
				},
			},
		},
	}
	hub := wsadapter.NewHub()
	clientRelevant := wsadapter.NewClient(nil)
	clientIrrelevant := wsadapter.NewClient(nil)

	roomRelevant := wsadapter.ChatRoom("chat-1")
	roomIrrelevant := wsadapter.ChatRoom("chat-2")
	hub.Join(roomRelevant, clientRelevant)
	hub.SetRoomInfo(roomRelevant, wsadapter.RoomInfo{ChatID: "chat-1", ChatType: string(domain.ChatTypeTask)})
	hub.Join(roomIrrelevant, clientIrrelevant)
	hub.SetRoomInfo(roomIrrelevant, wsadapter.RoomInfo{ChatID: "chat-2", ChatType: string(domain.ChatTypeTask)})

	server := NewServer(Config{}, svc, nil, "", hub, nil)
	server.BroadcastUserProfileUpdate(domain.UserProfile{
		UserID:      "user-1",
		DisplayName: "Alice",
		AvatarURL:   "/avatars/user-1/new.jpg",
	})

	if payload, ok := clientRelevant.NextQueuedMessage(); ok {
		var event wsadapter.Event
		if err := json.Unmarshal(payload, &event); err != nil {
			t.Fatalf("decode websocket event: %v", err)
		}
		if event.Type != "user.profile.updated" {
			t.Fatalf("expected user.profile.updated event, got %s", event.Type)
		}
		if event.UserProfile == nil || event.UserProfile.UserID != "user-1" {
			t.Fatalf("unexpected user profile payload: %#v", event.UserProfile)
		}
	} else {
		t.Fatal("expected websocket event in relevant room")
	}

	if payload, ok := clientIrrelevant.NextQueuedMessage(); ok {
		t.Fatalf("did not expect websocket event in irrelevant room: %s", string(payload))
	}
}
