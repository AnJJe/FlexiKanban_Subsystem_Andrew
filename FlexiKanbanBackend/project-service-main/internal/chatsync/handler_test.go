package chatsync

import (
	"context"
	"errors"
	"testing"

	"github.com/google/uuid"
	"project-service-main/internal/domain"
	chateventv1 "project-service-main/proto/chat/event/v1"
	chatv1 "project-service-main/proto/chat/v1"
)

type handlerRepoStub struct {
	upsertChatMetadata          func(ctx context.Context, meta ChatMetadata) error
	upsertMapping               func(ctx context.Context, mapping ChatMapping) error
	getMappingByChatID          func(ctx context.Context, chatID string) (*ChatMapping, error)
	getChatLink                 func(ctx context.Context, chatID string) (*ChatLinkRef, error)
	appendRecentMessage         func(ctx context.Context, linkType LinkType, pgID uuid.UUID, msg MessageSnapshot, limit int) error
	listGlobalUserChatMemberIDs func(ctx context.Context, chatID string) ([]uuid.UUID, error)
}

func (s *handlerRepoStub) UpsertChatMetadata(ctx context.Context, meta ChatMetadata) error {
	if s.upsertChatMetadata == nil {
		return nil
	}
	return s.upsertChatMetadata(ctx, meta)
}

func (s *handlerRepoStub) UpsertMapping(ctx context.Context, mapping ChatMapping) error {
	if s.upsertMapping == nil {
		return nil
	}
	return s.upsertMapping(ctx, mapping)
}

func (s *handlerRepoStub) GetMappingByChatID(ctx context.Context, chatID string) (*ChatMapping, error) {
	if s.getMappingByChatID == nil {
		return nil, nil
	}
	return s.getMappingByChatID(ctx, chatID)
}

func (s *handlerRepoStub) GetChatLink(ctx context.Context, chatID string) (*ChatLinkRef, error) {
	if s.getChatLink == nil {
		return nil, nil
	}
	return s.getChatLink(ctx, chatID)
}

func (s *handlerRepoStub) AppendRecentMessage(ctx context.Context, linkType LinkType, pgID uuid.UUID, msg MessageSnapshot, limit int) error {
	if s.appendRecentMessage == nil {
		return nil
	}
	return s.appendRecentMessage(ctx, linkType, pgID, msg, limit)
}

func (s *handlerRepoStub) ListGlobalUserChatMemberIDs(ctx context.Context, chatID string) ([]uuid.UUID, error) {
	if s.listGlobalUserChatMemberIDs == nil {
		return nil, nil
	}
	return s.listGlobalUserChatMemberIDs(ctx, chatID)
}

type recentGlobalUserChatNotifierMock struct {
	chatID      string
	actorUserID uuid.UUID
	userIDs     []uuid.UUID
	calls       int
}

func (m *recentGlobalUserChatNotifierMock) NotifyRecentGlobalUserChatUpdated(chatID string, actorUserID uuid.UUID, userIDs []uuid.UUID) {
	m.chatID = chatID
	m.actorUserID = actorUserID
	m.userIDs = append([]uuid.UUID(nil), userIDs...)
	m.calls++
}

func TestHandleMessageEventNotifiesRecentGlobalUserChatAudience(t *testing.T) {
	t.Parallel()

	chatUUID := uuid.New()
	actorUserID := uuid.New()
	firstUserID := uuid.New()
	secondUserID := uuid.New()
	notifier := &recentGlobalUserChatNotifierMock{}
	appendCalled := false

	handler := NewHandler(&handlerRepoStub{
		getMappingByChatID: func(_ context.Context, chatID string) (*ChatMapping, error) {
			if chatID != chatUUID.String() {
				t.Fatalf("unexpected chat id: %s", chatID)
			}
			return &ChatMapping{
				PGID:     chatUUID,
				LinkType: LinkTypeUser,
			}, nil
		},
		appendRecentMessage: func(_ context.Context, linkType LinkType, pgID uuid.UUID, msg MessageSnapshot, limit int) error {
			appendCalled = true
			if linkType != LinkTypeUser {
				t.Fatalf("expected link type user, got %s", linkType)
			}
			if pgID != chatUUID {
				t.Fatalf("expected pg id %s, got %s", chatUUID, pgID)
			}
			if msg.ChatID != chatUUID.String() {
				t.Fatalf("expected message chat id %s, got %s", chatUUID, msg.ChatID)
			}
			return nil
		},
		listGlobalUserChatMemberIDs: func(_ context.Context, chatID string) ([]uuid.UUID, error) {
			if !appendCalled {
				t.Fatalf("expected recent message append before notifier lookup")
			}
			if chatID != chatUUID.String() {
				t.Fatalf("unexpected chat id: %s", chatID)
			}
			return []uuid.UUID{firstUserID, secondUserID}, nil
		},
	}, Config{}, notifier)

	event := &chateventv1.ChatEvent{
		Type:     chateventv1.EventType_EVENT_TYPE_MESSAGE_SENT,
		ChatId:   chatUUID.String(),
		ChatType: chatv1.ChatType_CHAT_TYPE_USER,
		Message: &chatv1.ChatMessage{
			MessageId: chatUUID.String(),
			ChatId:    chatUUID.String(),
			Sender: &chatv1.MessageSender{
				UserId: actorUserID.String(),
			},
		},
	}

	if err := handler.HandleEvent(context.Background(), event); err != nil {
		t.Fatalf("handle event: %v", err)
	}
	if notifier.calls != 1 {
		t.Fatalf("expected one notifier call, got %d", notifier.calls)
	}
	if notifier.chatID != chatUUID.String() {
		t.Fatalf("expected chat id %s, got %s", chatUUID, notifier.chatID)
	}
	if notifier.actorUserID != actorUserID {
		t.Fatalf("expected actor user id %s, got %s", actorUserID, notifier.actorUserID)
	}
	if len(notifier.userIDs) != 2 || notifier.userIDs[0] != firstUserID || notifier.userIDs[1] != secondUserID {
		t.Fatalf("unexpected notified user ids: %+v", notifier.userIDs)
	}
}

func TestHandleMessageEventSkipsNotifierWhenChatIsNotGlobalRecent(t *testing.T) {
	t.Parallel()

	chatUUID := uuid.New()
	notifier := &recentGlobalUserChatNotifierMock{}

	handler := NewHandler(&handlerRepoStub{
		getMappingByChatID: func(_ context.Context, _ string) (*ChatMapping, error) {
			return &ChatMapping{
				PGID:     chatUUID,
				LinkType: LinkTypeUser,
			}, nil
		},
		appendRecentMessage: func(_ context.Context, _ LinkType, _ uuid.UUID, _ MessageSnapshot, _ int) error {
			return nil
		},
		listGlobalUserChatMemberIDs: func(_ context.Context, _ string) ([]uuid.UUID, error) {
			return nil, nil
		},
	}, Config{}, notifier)

	event := &chateventv1.ChatEvent{
		Type:     chateventv1.EventType_EVENT_TYPE_MESSAGE_SENT,
		ChatId:   chatUUID.String(),
		ChatType: chatv1.ChatType_CHAT_TYPE_USER,
		Message: &chatv1.ChatMessage{
			MessageId: uuid.NewString(),
			ChatId:    chatUUID.String(),
		},
	}

	if err := handler.HandleEvent(context.Background(), event); err != nil {
		t.Fatalf("handle event: %v", err)
	}
	if notifier.calls != 0 {
		t.Fatalf("expected no notifier calls, got %d", notifier.calls)
	}
}

func TestHandleMessageEventDoesNotFailWhenNotifierAudienceLookupFails(t *testing.T) {
	t.Parallel()

	chatUUID := uuid.New()
	notifier := &recentGlobalUserChatNotifierMock{}

	handler := NewHandler(&handlerRepoStub{
		getMappingByChatID: func(_ context.Context, _ string) (*ChatMapping, error) {
			return &ChatMapping{
				PGID:     chatUUID,
				LinkType: LinkTypeUser,
			}, nil
		},
		appendRecentMessage: func(_ context.Context, _ LinkType, _ uuid.UUID, _ MessageSnapshot, _ int) error {
			return nil
		},
		listGlobalUserChatMemberIDs: func(_ context.Context, _ string) ([]uuid.UUID, error) {
			return nil, errors.New("db unavailable")
		},
	}, Config{}, notifier)

	event := &chateventv1.ChatEvent{
		Type:     chateventv1.EventType_EVENT_TYPE_MESSAGE_SENT,
		ChatId:   chatUUID.String(),
		ChatType: chatv1.ChatType_CHAT_TYPE_USER,
		Message: &chatv1.ChatMessage{
			MessageId: uuid.NewString(),
			ChatId:    chatUUID.String(),
		},
	}

	if err := handler.HandleEvent(context.Background(), event); err != nil {
		t.Fatalf("expected notifier lookup failure to be ignored, got %v", err)
	}
	if notifier.calls != 0 {
		t.Fatalf("expected no notifier calls, got %d", notifier.calls)
	}
}

func TestHandleMessageEventResolvesUserChatIDWithoutMapping(t *testing.T) {
	t.Parallel()

	chatUUID := uuid.New()
	notifier := &recentGlobalUserChatNotifierMock{}

	handler := NewHandler(&handlerRepoStub{
		getMappingByChatID: func(_ context.Context, _ string) (*ChatMapping, error) {
			return nil, nil
		},
		appendRecentMessage: func(_ context.Context, linkType LinkType, pgID uuid.UUID, _ MessageSnapshot, _ int) error {
			if linkType != LinkTypeUser {
				t.Fatalf("expected link type user, got %s", linkType)
			}
			if pgID != chatUUID {
				t.Fatalf("expected pg id %s, got %s", chatUUID, pgID)
			}
			return nil
		},
		listGlobalUserChatMemberIDs: func(_ context.Context, _ string) ([]uuid.UUID, error) {
			return nil, nil
		},
	}, Config{}, notifier)

	event := &chateventv1.ChatEvent{
		Type:     chateventv1.EventType_EVENT_TYPE_MESSAGE_SENT,
		ChatId:   chatUUID.String(),
		ChatType: chatv1.ChatType_CHAT_TYPE_USER,
		Message: &chatv1.ChatMessage{
			MessageId: uuid.NewString(),
			ChatId:    chatUUID.String(),
		},
	}

	if err := handler.HandleEvent(context.Background(), event); err != nil {
		t.Fatalf("handle event: %v", err)
	}
}

func TestHandleChatCreatedStillUsesRepositoryContract(t *testing.T) {
	t.Parallel()

	chatUUID := uuid.New()
	upsertChatMetadataCalled := false
	upsertMappingCalled := false

	handler := NewHandler(&handlerRepoStub{
		upsertChatMetadata: func(context.Context, ChatMetadata) error {
			upsertChatMetadataCalled = true
			return nil
		},
		upsertMapping: func(context.Context, ChatMapping) error {
			upsertMappingCalled = true
			return nil
		},
		getChatLink: func(_ context.Context, chatID string) (*ChatLinkRef, error) {
			if chatID != chatUUID.String() {
				t.Fatalf("unexpected chat id: %s", chatID)
			}
			return &ChatLinkRef{
				ChatType:  domain.ChatTypeProject,
				ProjectID: chatUUID,
			}, nil
		},
	}, Config{})

	event := &chateventv1.ChatEvent{
		Type:     chateventv1.EventType_EVENT_TYPE_CHAT_CREATED,
		ChatId:   chatUUID.String(),
		ChatType: chatv1.ChatType_CHAT_TYPE_PROJECT,
		Metadata: &chatv1.ChatMetadata{
			ChatId: chatUUID.String(),
		},
	}

	if err := handler.HandleEvent(context.Background(), event); err != nil {
		t.Fatalf("handle event: %v", err)
	}
	if !upsertChatMetadataCalled {
		t.Fatal("expected metadata upsert")
	}
	if !upsertMappingCalled {
		t.Fatal("expected mapping upsert")
	}
}
