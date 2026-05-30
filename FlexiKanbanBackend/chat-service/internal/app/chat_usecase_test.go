package app

import (
	"context"
	"errors"
	"strings"
	"testing"
	"time"

	"github.com/flexi-kanban/chat-service/internal/domain"
	chatevent "github.com/flexi-kanban/chat-service/proto/gen/chat/event/v1"
	"github.com/google/uuid"
)

type repoMock struct {
	createCalls       int
	storeCalls        int
	getMessageCalls   int
	replaceCalls      int
	listCalls         int
	interlocutorCalls int
	updateCalls       int

	lastChat               domain.Chat
	lastMessage            domain.Message
	currentMessage         domain.Message
	replacedPrevious       domain.Message
	replacedUpdated        domain.Message
	lastLimit              int
	lastStatus             string
	lastModeratedContent   string
	lastModerationEditedAt time.Time

	createErr     error
	getMessageErr error
	replaceErr    error
	listItems     []domain.Message
	listNext      string
	interlocutors []domain.UserInterlocutor
	profiles      map[string]domain.UserProfile
}

func (m *repoMock) InitializeSchema(context.Context) error { return nil }
func (m *repoMock) CreateChat(_ context.Context, chat domain.Chat) error {
	m.createCalls++
	m.lastChat = chat
	return m.createErr
}
func (m *repoMock) GetChat(context.Context, domain.ChatType, string) (*domain.Chat, error) {
	return nil, nil
}
func (m *repoMock) StoreMessage(_ context.Context, msg domain.Message) error {
	m.storeCalls++
	m.lastMessage = msg
	return nil
}
func (m *repoMock) GetMessage(_ context.Context, _ domain.ChatType, _ string, _ string) (*domain.Message, error) {
	m.getMessageCalls++
	if m.getMessageErr != nil {
		return nil, m.getMessageErr
	}
	msg := m.currentMessage
	return &msg, nil
}
func (m *repoMock) ReplaceMessage(_ context.Context, previous domain.Message, updated domain.Message) error {
	m.replaceCalls++
	m.replacedPrevious = previous
	m.replacedUpdated = updated
	return m.replaceErr
}
func (m *repoMock) ListMessages(_ context.Context, _ domain.ChatType, _ string, limit int, _ string) ([]domain.Message, string, error) {
	m.listCalls++
	m.lastLimit = limit
	return m.listItems, m.listNext, nil
}
func (m *repoMock) ListUserInterlocutors(_ context.Context, _ string) ([]domain.UserInterlocutor, error) {
	m.interlocutorCalls++
	return m.interlocutors, nil
}
func (m *repoMock) UpdateMessageModeration(_ context.Context, _ domain.ChatType, _ string, _ string, editedAt time.Time, moderatedContent string, status string) error {
	m.updateCalls++
	m.lastStatus = status
	m.lastModerationEditedAt = editedAt
	m.lastModeratedContent = moderatedContent
	if editedAt.Equal(m.currentMessage.EditedAt) {
		m.currentMessage.ModerationStatus = status
		value := m.lastModeratedContent
		m.currentMessage.ModeratedContent = &value
	}
	return nil
}
func (m *repoMock) UpdateMessageAttachmentModeration(_ context.Context, _ domain.ChatType, _ string, _ string, editedAt time.Time, attachmentID string, needsBlur bool, imageHash string) error {
	if !editedAt.Equal(m.currentMessage.EditedAt) {
		return domain.ErrNotFound
	}
	for idx := range m.currentMessage.Attachments {
		if m.currentMessage.Attachments[idx].ID != attachmentID {
			continue
		}
		if strings.TrimSpace(imageHash) != "" &&
			strings.TrimSpace(m.currentMessage.Attachments[idx].ModerationHash) != "" &&
			strings.TrimSpace(m.currentMessage.Attachments[idx].ModerationHash) != strings.TrimSpace(imageHash) {
			return domain.ErrNotFound
		}
		m.currentMessage.Attachments[idx].NeedsBlur = needsBlur
		m.currentMessage.Attachments[idx].ModerationPending = false
		return nil
	}
	return domain.ErrNotFound
}
func (m *repoMock) UpsertUserProfile(_ context.Context, profile domain.UserProfile) error {
	if m.profiles == nil {
		m.profiles = map[string]domain.UserProfile{}
	}
	m.profiles[profile.UserID] = profile
	return nil
}
func (m *repoMock) GetUserProfile(_ context.Context, userID string) (*domain.UserProfile, error) {
	if profile, ok := m.profiles[userID]; ok {
		copyProfile := profile
		return &copyProfile, nil
	}
	return nil, domain.ErrNotFound
}
func (m *repoMock) GetUserProfiles(_ context.Context, userIDs []string) (map[string]domain.UserProfile, error) {
	out := map[string]domain.UserProfile{}
	for _, userID := range userIDs {
		if profile, ok := m.profiles[userID]; ok {
			out[userID] = profile
		}
	}
	return out, nil
}

type eventPublisherMock struct {
	events []*chatevent.ChatEvent
}

func (m *eventPublisherMock) Publish(_ context.Context, event *chatevent.ChatEvent) error {
	m.events = append(m.events, event)
	return nil
}
func (m *eventPublisherMock) Close(context.Context) error { return nil }

type moderationPublisherMock struct {
	jobs []domain.ModerationJob
}

func (m *moderationPublisherMock) PublishModeration(_ context.Context, job domain.ModerationJob) error {
	m.jobs = append(m.jobs, job)
	return nil
}
func (m *moderationPublisherMock) Close(context.Context) error { return nil }

func TestCreateChatGeneratesIDAndPublishesEvent(t *testing.T) {
	repo := &repoMock{}
	publisher := &eventPublisherMock{}
	uc := NewChatUseCase(repo, publisher, nil, nil)

	created, err := uc.CreateChat(context.Background(), domain.Chat{Type: domain.ChatTypeTask})
	if err != nil {
		t.Fatal(err)
	}
	if created == nil {
		t.Fatal("expected created chat")
	}
	if created.ID == "" {
		t.Fatal("expected generated id")
	}
	if _, parseErr := uuid.Parse(created.ID); parseErr != nil {
		t.Fatal(parseErr)
	}
	if repo.createCalls != 1 {
		t.Fatal("expected one create call")
	}
	if len(publisher.events) != 1 {
		t.Fatal("expected one published event")
	}
	if publisher.events[0].GetType() != chatevent.EventType_EVENT_TYPE_CHAT_CREATED {
		t.Fatal("unexpected event type")
	}
}

func TestCreateChatRejectsInvalidType(t *testing.T) {
	repo := &repoMock{}
	uc := NewChatUseCase(repo, nil, nil, nil)

	_, err := uc.CreateChat(context.Background(), domain.Chat{Type: domain.ChatType("bad")})
	if !errors.Is(err, domain.ErrUnknownChatType) {
		t.Fatal("expected unknown type error")
	}
	if repo.createCalls != 0 {
		t.Fatal("repo should not be called")
	}
}

func TestPostMessageRejectsInvalidPayload(t *testing.T) {
	repo := &repoMock{}
	uc := NewChatUseCase(repo, nil, nil, nil)

	_, err := uc.PostMessage(context.Background(), domain.Message{
		ChatID:   "chat",
		ChatType: domain.ChatTypeTask,
		Content:  "   ",
	})
	if !errors.Is(err, domain.ErrInvalidMessage) {
		t.Fatal("expected invalid message")
	}
}

func TestPostMessagePublishesEventAndModeration(t *testing.T) {
	repo := &repoMock{}
	publisher := &eventPublisherMock{}
	moderation := &moderationPublisherMock{}
	uc := NewChatUseCase(repo, publisher, moderation, nil)

	created, err := uc.PostMessage(context.Background(), domain.Message{
		ChatID:   uuid.NewString(),
		ChatType: domain.ChatTypeProject,
		Content:  "broken payload",
	})
	if err != nil {
		t.Fatal(err)
	}
	if created == nil {
		t.Fatal("expected created message")
	}
	if repo.storeCalls != 1 {
		t.Fatal("expected one store call")
	}
	if len(publisher.events) != 1 {
		t.Fatal("expected one event")
	}
	if publisher.events[0].GetType() != chatevent.EventType_EVENT_TYPE_MESSAGE_SENT {
		t.Fatal("unexpected message event")
	}
	if len(moderation.jobs) != 1 {
		t.Fatal("expected moderation job")
	}
	if moderation.jobs[0].Metadata["chat_id"] != created.ChatID {
		t.Fatal("expected chat id in metadata")
	}
	if moderation.jobs[0].Metadata["edited_at"] == "" {
		t.Fatal("expected edited_at in moderation metadata")
	}
}

func TestPostMessageFillsSenderFromLocalProfile(t *testing.T) {
	repo := &repoMock{
		profiles: map[string]domain.UserProfile{
			"user-1": {
				UserID:      "user-1",
				DisplayName: "Alice",
				AvatarURL:   "/avatars/user-1/current.jpg",
			},
		},
	}
	uc := NewChatUseCase(repo, nil, nil, nil)

	created, err := uc.PostMessage(context.Background(), domain.Message{
		ChatID:   uuid.NewString(),
		ChatType: domain.ChatTypeProject,
		Sender: domain.MessageSender{
			UserID: "user-1",
		},
		Content: "hello",
	})
	if err != nil {
		t.Fatal(err)
	}
	if created.Sender.DisplayName != "Alice" {
		t.Fatalf("expected display name from profile actual=%s", created.Sender.DisplayName)
	}
	if created.Sender.AvatarURL != "/avatars/user-1/current.jpg" {
		t.Fatalf("expected avatar from profile actual=%s", created.Sender.AvatarURL)
	}
	if repo.lastMessage.Sender.AvatarURL != "/avatars/user-1/current.jpg" {
		t.Fatalf("expected stored avatar from profile actual=%s", repo.lastMessage.Sender.AvatarURL)
	}
}

func TestEditMessageRequiresAuthorAndPublishesUpdate(t *testing.T) {
	repo := &repoMock{
		currentMessage: domain.Message{
			ID:       uuid.NewString(),
			ChatID:   uuid.NewString(),
			ChatType: domain.ChatTypeTask,
			Sender: domain.MessageSender{
				UserID: "author-1",
			},
			EditedAt:   time.Date(2026, 1, 1, 10, 0, 0, 0, time.UTC),
			Content:    "old",
			Status:     "sent",
			Attributes: map[string]string{"source": "web"},
		},
	}
	publisher := &eventPublisherMock{}
	moderation := &moderationPublisherMock{}
	uc := NewChatUseCase(repo, publisher, moderation, nil)

	_, err := uc.EditMessage(context.Background(), domain.ChatTypeTask, repo.currentMessage.ChatID, repo.currentMessage.ID, "someone-else", "new")
	if !errors.Is(err, domain.ErrMessageAuthorMismatch) {
		t.Fatal("expected author mismatch")
	}
	if repo.replaceCalls != 0 {
		t.Fatal("unexpected replace call")
	}

	updated, err := uc.EditMessage(context.Background(), domain.ChatTypeTask, repo.currentMessage.ChatID, repo.currentMessage.ID, "author-1", "new text")
	if err != nil {
		t.Fatal(err)
	}
	if updated == nil {
		t.Fatal("expected updated message")
	}
	if repo.replaceCalls != 1 {
		t.Fatal("expected one replace call")
	}
	if repo.replacedUpdated.Content != "new text" {
		t.Fatal("expected updated content")
	}
	if repo.replacedUpdated.Attributes["source"] != "web" {
		t.Fatal("expected attributes to be preserved")
	}
	if repo.replacedUpdated.EditedAt.Equal(repo.currentMessage.EditedAt) {
		t.Fatal("expected edited_at to change")
	}
	if repo.replacedUpdated.ModerationStatus != domain.ModerationStatusPending {
		t.Fatal("expected pending moderation after edit")
	}
	if len(publisher.events) != 1 {
		t.Fatal("expected one update event")
	}
	if publisher.events[0].GetType() != chatevent.EventType_EVENT_TYPE_MESSAGE_UPDATED {
		t.Fatal("expected message updated event")
	}
	if len(moderation.jobs) != 1 {
		t.Fatal("expected moderation job")
	}
	if moderation.jobs[0].Cause != "edit" {
		t.Fatal("expected edit moderation cause")
	}
	if moderation.jobs[0].Metadata["edited_at"] == "" {
		t.Fatal("expected edited_at in moderation metadata")
	}
}

func TestListMessagesHydratesSenderAvatarFromCurrentProfile(t *testing.T) {
	repo := &repoMock{
		profiles: map[string]domain.UserProfile{
			"user-1": {
				UserID:      "user-1",
				DisplayName: "Alice New",
				AvatarURL:   "/avatars/user-1/new.jpg",
			},
		},
		listItems: []domain.Message{
			{
				ID:       uuid.NewString(),
				ChatID:   uuid.NewString(),
				ChatType: domain.ChatTypeKanban,
				Sender: domain.MessageSender{
					UserID:      "user-1",
					DisplayName: "",
					AvatarURL:   "/avatars/user-1/old.jpg",
				},
				Content: "msg",
			},
		},
	}
	uc := NewChatUseCase(repo, nil, nil, nil)

	items, _, err := uc.ListMessages(context.Background(), domain.ChatTypeKanban, uuid.NewString(), 20, "")
	if err != nil {
		t.Fatal(err)
	}
	if len(items) != 1 {
		t.Fatalf("expected one item actual=%d", len(items))
	}
	if items[0].Sender.DisplayName != "Alice New" {
		t.Fatalf("expected hydrated display name actual=%s", items[0].Sender.DisplayName)
	}
	if items[0].Sender.AvatarURL != "/avatars/user-1/new.jpg" {
		t.Fatalf("expected hydrated avatar actual=%s", items[0].Sender.AvatarURL)
	}
}

func TestListMessagesUsesDefaultLimit(t *testing.T) {
	repo := &repoMock{listItems: []domain.Message{{ID: "m1"}}, listNext: "next"}
	uc := NewChatUseCase(repo, nil, nil, nil)

	items, next, err := uc.ListMessages(context.Background(), domain.ChatTypeTask, "chat", 0, "")
	if err != nil {
		t.Fatal(err)
	}
	if len(items) != 1 {
		t.Fatal("expected one message")
	}
	if next != "next" {
		t.Fatal("expected next token")
	}
	if repo.lastLimit != 50 {
		t.Fatal("expected default limit")
	}
}

func TestSearchUserInterlocutorsRanksAndLimits(t *testing.T) {
	repo := &repoMock{
		interlocutors: []domain.UserInterlocutor{
			{ChatID: "chat-1", UserID: "user-2", DisplayName: "Alice", AvatarURL: "/avatars/user-2/alice.png"},
			{ChatID: "chat-2", UserID: "user-3", DisplayName: "Kalisa", AvatarURL: "/avatars/user-3/kalisa.png"},
			{ChatID: "chat-3", UserID: "user-4", DisplayName: "Bob", AvatarURL: "/avatars/user-4/bob.png"},
			{ChatID: "chat-4", UserID: "viewer-1", DisplayName: "Viewer"},
		},
	}
	uc := NewChatUseCase(repo, nil, nil, nil)

	items, err := uc.SearchUserInterlocutors(context.Background(), "viewer-1", "ali", 2)
	if err != nil {
		t.Fatal(err)
	}
	if repo.interlocutorCalls != 1 {
		t.Fatal("expected one interlocutor query")
	}
	if len(items) != 2 {
		t.Fatalf("expected 2 items, got %d", len(items))
	}
	if items[0].DisplayName != "Alice" {
		t.Fatalf("expected prefix match first, got %s", items[0].DisplayName)
	}
	if items[1].DisplayName != "Kalisa" {
		t.Fatalf("expected substring match second, got %s", items[1].DisplayName)
	}
}

func TestApplyModerationResultUsesPendingStatus(t *testing.T) {
	editedAt := time.Date(2026, 1, 2, 3, 4, 5, 0, time.UTC)
	repo := &repoMock{
		currentMessage: domain.Message{
			ID:       "message",
			ChatID:   "chat",
			ChatType: domain.ChatTypeTask,
			Content:  "safe",
			EditedAt: editedAt,
		},
	}
	uc := NewChatUseCase(repo, nil, nil, nil)

	err := uc.ApplyModerationResult(context.Background(), domain.ModerationResult{
		EntityType:    domain.ModerationEntityChatMessage,
		OriginalText:  "safe",
		ModeratedText: "safe",
		Metadata: map[string]string{
			"chat_id":    "chat",
			"chat_type":  string(domain.ChatTypeTask),
			"message_id": "message",
		},
	})
	if err != nil {
		t.Fatal(err)
	}
	if repo.updateCalls != 1 {
		t.Fatal("expected one moderation update")
	}
	if repo.lastStatus != domain.ModerationStatusPending {
		t.Fatal("expected default pending status")
	}
	if !repo.lastModerationEditedAt.Equal(editedAt) {
		t.Fatal("expected current edited_at to be used")
	}
}

func TestApplyModerationResultSkipsStaleContent(t *testing.T) {
	repo := &repoMock{
		currentMessage: domain.Message{
			ID:       "message",
			ChatID:   "chat",
			ChatType: domain.ChatTypeTask,
			Content:  "new text",
			EditedAt: time.Now().UTC(),
		},
	}
	uc := NewChatUseCase(repo, nil, nil, nil)

	err := uc.ApplyModerationResult(context.Background(), domain.ModerationResult{
		EntityType:    domain.ModerationEntityChatMessage,
		OriginalText:  "old text",
		ModeratedText: "old text",
		Metadata: map[string]string{
			"chat_id":    "chat",
			"chat_type":  string(domain.ChatTypeTask),
			"message_id": "message",
		},
	})
	if err != nil {
		t.Fatal(err)
	}
	if repo.updateCalls != 0 {
		t.Fatal("expected stale moderation result to be ignored")
	}
}

func TestApplyModerationResultNotifiesHandler(t *testing.T) {
	editedAt := time.Date(2026, 1, 2, 3, 4, 5, 0, time.UTC)
	repo := &repoMock{
		currentMessage: domain.Message{
			ID:       "message",
			ChatID:   "chat",
			ChatType: domain.ChatTypeTask,
			Content:  "safe",
			EditedAt: editedAt,
		},
	}
	uc := NewChatUseCase(repo, nil, nil, nil)

	var notified *domain.Message
	uc.SetModerationResultHandler(func(msg domain.Message) {
		cloned := msg
		notified = &cloned
	})

	err := uc.ApplyModerationResult(context.Background(), domain.ModerationResult{
		EntityType:    domain.ModerationEntityChatMessage,
		OriginalText:  "safe",
		ModeratedText: "masked",
		Status:        domain.ModerationStatusReady,
		Metadata: map[string]string{
			"chat_id":    "chat",
			"chat_type":  string(domain.ChatTypeTask),
			"message_id": "message",
		},
	})
	if err != nil {
		t.Fatal(err)
	}
	if notified == nil {
		t.Fatal("expected moderation callback")
	}
	if notified.ModeratedContent == nil || *notified.ModeratedContent != "masked" {
		t.Fatal("expected callback to receive moderated content")
	}
	if notified.ModerationStatus != domain.ModerationStatusReady {
		t.Fatal("expected callback to receive updated moderation status")
	}
}

func TestApplyModerationResultPublishesMessageUpdatedEvent(t *testing.T) {
	editedAt := time.Date(2026, 1, 2, 3, 4, 5, 0, time.UTC)
	repo := &repoMock{
		currentMessage: domain.Message{
			ID:       "message",
			ChatID:   "chat",
			ChatType: domain.ChatTypeTask,
			Content:  "safe",
			EditedAt: editedAt,
		},
	}
	publisher := &eventPublisherMock{}
	uc := NewChatUseCase(repo, publisher, nil, nil)

	err := uc.ApplyModerationResult(context.Background(), domain.ModerationResult{
		EntityType:    domain.ModerationEntityChatMessage,
		OriginalText:  "safe",
		ModeratedText: "masked",
		Status:        domain.ModerationStatusReady,
		Metadata: map[string]string{
			"chat_id":    "chat",
			"chat_type":  string(domain.ChatTypeTask),
			"message_id": "message",
		},
	})
	if err != nil {
		t.Fatal(err)
	}
	if len(publisher.events) != 1 {
		t.Fatalf("expected one update event actual=%d", len(publisher.events))
	}
	if publisher.events[0].GetType() != chatevent.EventType_EVENT_TYPE_MESSAGE_UPDATED {
		t.Fatal("expected message updated event")
	}
	if publisher.events[0].GetMessage() == nil || publisher.events[0].GetMessage().GetMessageId() != "message" {
		t.Fatal("expected event to contain updated message")
	}
}
