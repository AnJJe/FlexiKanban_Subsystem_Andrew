package app

import (
	"context"
	"errors"
	"testing"
	"time"

	"github.com/google/uuid"
	"project-service-main/internal/domain"
	"project-service-main/internal/ports"
)

type globalUserChatLinkRepoMock struct {
	getByChatIDForUser func(context.Context, string, uuid.UUID) (*domain.GlobalUserChatLink, error)
	listRecentByUser   func(context.Context, uuid.UUID) ([]domain.RecentGlobalUserChat, error)
	create             func(context.Context, *domain.GlobalUserChatLink) error
	withScopeLock      func(context.Context, string, func(context.Context) error) error
}

func (m *globalUserChatLinkRepoMock) Create(ctx context.Context, link *domain.GlobalUserChatLink) error {
	if m.create == nil {
		return nil
	}
	return m.create(ctx, link)
}

func (m *globalUserChatLinkRepoMock) GetByChatIDForUser(ctx context.Context, chatID string, userID uuid.UUID) (*domain.GlobalUserChatLink, error) {
	if m.getByChatIDForUser == nil {
		return nil, domain.ErrNotFound
	}
	return m.getByChatIDForUser(ctx, chatID, userID)
}

func (m *globalUserChatLinkRepoMock) ListRecentByUser(ctx context.Context, userID uuid.UUID) ([]domain.RecentGlobalUserChat, error) {
	if m.listRecentByUser == nil {
		return nil, nil
	}
	return m.listRecentByUser(ctx, userID)
}

func (m *globalUserChatLinkRepoMock) WithScopeLock(ctx context.Context, scopeKey string, fn func(context.Context) error) error {
	if m.withScopeLock == nil {
		return fn(ctx)
	}
	return m.withScopeLock(ctx, scopeKey, fn)
}

type globalUserChatProvisionerMock struct {
	inputs []ports.CreateChatInput
	err    error
}

func (m *globalUserChatProvisionerMock) CreateChat(ctx context.Context, input ports.CreateChatInput) error {
	m.inputs = append(m.inputs, input)
	return m.err
}

func TestGlobalUserChatUseCaseEnsureDirectChatCreatesDeterministicChat(t *testing.T) {
	t.Parallel()

	viewerID := uuid.MustParse("11111111-1111-1111-1111-111111111111")
	peerID := uuid.MustParse("22222222-2222-2222-2222-222222222222")

	directory := &userDirectoryRepoMock{
		getByID: func(_ context.Context, userID uuid.UUID) (*domain.UserDirectoryEntry, error) {
			switch userID {
			case viewerID:
				return &domain.UserDirectoryEntry{ID: viewerID, DisplayName: "Alice", AvatarURL: "/a.png", Email: "alice@example.com"}, nil
			case peerID:
				return &domain.UserDirectoryEntry{ID: peerID, DisplayName: "Bob", AvatarURL: "/b.png", Email: "bob@example.com"}, nil
			default:
				t.Fatalf("unexpected user id: %s", userID)
				return nil, domain.ErrNotFound
			}
		},
	}

	var createdLink *domain.GlobalUserChatLink
	links := &globalUserChatLinkRepoMock{
		getByChatIDForUser: func(_ context.Context, _ string, _ uuid.UUID) (*domain.GlobalUserChatLink, error) {
			return nil, domain.ErrNotFound
		},
		create: func(_ context.Context, link *domain.GlobalUserChatLink) error {
			createdLink = link
			return nil
		},
	}

	provisioner := &globalUserChatProvisionerMock{}
	uc := NewGlobalUserChatUseCase(directory, links, provisioner)

	chat, err := uc.EnsureDirectChat(context.Background(), viewerID, peerID)
	if err != nil {
		t.Fatalf("ensure direct chat: %v", err)
	}
	if chat == nil {
		t.Fatal("expected direct chat result")
	}
	if chat.ChatType != domain.ChatTypeUser {
		t.Fatalf("expected chat type user, got %s", chat.ChatType)
	}
	expectedChatID := globalDirectUserChatID(viewerID, peerID).String()
	if chat.ChatID != expectedChatID {
		t.Fatalf("expected deterministic chat id %s, got %s", expectedChatID, chat.ChatID)
	}
	if chat.Participant.UserID != peerID {
		t.Fatalf("expected participant %s, got %s", peerID, chat.Participant.UserID)
	}
	if createdLink == nil || createdLink.ChatID != expectedChatID || createdLink.ChatType != domain.ChatTypeUser {
		t.Fatalf("unexpected created link: %#v", createdLink)
	}
	if len(provisioner.inputs) != 1 {
		t.Fatalf("expected one provisioning call, got %d", len(provisioner.inputs))
	}
	if provisioner.inputs[0].ExternalParentID != "" {
		t.Fatalf("expected empty external parent id for global chat, got %s", provisioner.inputs[0].ExternalParentID)
	}
	if provisioner.inputs[0].Extra["scope"] != "global" {
		t.Fatalf("expected global scope in chat extra metadata")
	}
}

func TestGlobalUserChatUseCaseSearchUsersRanksMatches(t *testing.T) {
	t.Parallel()

	viewerID := uuid.MustParse("11111111-1111-1111-1111-111111111111")
	aliceID := uuid.MustParse("aaaaaaaa-aaaa-aaaa-aaaa-aaaaaaaaaaaa")
	bobID := uuid.MustParse("bbbbbbbb-bbbb-bbbb-bbbb-bbbbbbbbbbbb")

	uc := NewGlobalUserChatUseCase(
		&userDirectoryRepoMock{
			searchUsers: func(context.Context, string, int) ([]domain.UserDirectoryEntry, error) {
				return []domain.UserDirectoryEntry{
					{ID: aliceID, DisplayName: "Alice", Email: "alice@example.com", AvatarURL: "/a.png"},
					{ID: viewerID, DisplayName: "Viewer", Email: "viewer@example.com", AvatarURL: "/self.png"},
					{ID: bobID, DisplayName: "Bob", Email: "bob@example.com", AvatarURL: "/b.png"},
				}, nil
			},
			listSharedProjects: func(_ context.Context, gotViewerID, gotUserID uuid.UUID) ([]domain.SharedProjectSummary, error) {
				if gotViewerID != viewerID {
					t.Fatalf("unexpected viewer id for shared projects: %s", gotViewerID)
				}
				switch gotUserID {
				case aliceID:
					return []domain.SharedProjectSummary{
						{ProjectID: uuid.New(), Title: "Shared Alpha"},
					}, nil
				case bobID:
					return []domain.SharedProjectSummary{
						{ProjectID: uuid.New(), Title: "Shared Beta"},
					}, nil
				default:
					t.Fatalf("unexpected shared-project target: %s", gotUserID)
					return nil, nil
				}
			},
		},
		&globalUserChatLinkRepoMock{},
		&globalUserChatProvisionerMock{},
	)

	items, err := uc.SearchUsers(context.Background(), viewerID, "ali", 10)
	if err != nil {
		t.Fatalf("search users: %v", err)
	}
	if len(items) != 2 {
		t.Fatalf("expected 2 participants excluding self, got %d", len(items))
	}
	if items[0].UserID != aliceID {
		t.Fatalf("expected alice first, got %s", items[0].UserID)
	}
	if items[0].Email != "alice@example.com" {
		t.Fatalf("expected alice email, got %s", items[0].Email)
	}
	if items[0].AvatarURL != "/a.png" {
		t.Fatalf("expected alice avatar, got %s", items[0].AvatarURL)
	}
	if items[0].ChatID == "" {
		t.Fatal("expected deterministic chat id in search result")
	}
	if len(items[0].SharedProjects) != 1 || items[0].SharedProjects[0].Title != "Shared Alpha" {
		t.Fatalf("expected shared project in search result, got %+v", items[0].SharedProjects)
	}
}

func TestGlobalUserChatUseCaseGetParticipantIncludesSharedProjects(t *testing.T) {
	t.Parallel()

	viewerID := uuid.MustParse("11111111-1111-1111-1111-111111111111")
	peerID := uuid.MustParse("22222222-2222-2222-2222-222222222222")
	rootProjectID := uuid.New()

	uc := NewGlobalUserChatUseCase(
		&userDirectoryRepoMock{
			getByID: func(_ context.Context, gotUserID uuid.UUID) (*domain.UserDirectoryEntry, error) {
				if gotUserID != peerID {
					t.Fatalf("unexpected participant id: %s", gotUserID)
				}
				return &domain.UserDirectoryEntry{ID: peerID, DisplayName: "Bob", Email: "bob@example.com"}, nil
			},
			listSharedProjects: func(_ context.Context, gotViewerID, gotUserID uuid.UUID) ([]domain.SharedProjectSummary, error) {
				if gotViewerID != viewerID || gotUserID != peerID {
					t.Fatalf("unexpected shared project request viewer=%s user=%s", gotViewerID, gotUserID)
				}
				return []domain.SharedProjectSummary{
					{ProjectID: rootProjectID, Title: "Shared Root"},
				}, nil
			},
		},
		&globalUserChatLinkRepoMock{},
		&globalUserChatProvisionerMock{},
	)

	participant, err := uc.GetParticipant(context.Background(), viewerID, peerID)
	if err != nil {
		t.Fatalf("get participant: %v", err)
	}
	if participant == nil {
		t.Fatal("expected participant")
	}
	if len(participant.SharedProjects) != 1 || participant.SharedProjects[0].ProjectID != rootProjectID {
		t.Fatalf("expected shared project on detail payload, got %+v", participant.SharedProjects)
	}
}

func TestGlobalUserChatUseCaseEnsureDirectChatRejectsSelf(t *testing.T) {
	t.Parallel()

	viewerID := uuid.New()

	uc := NewGlobalUserChatUseCase(
		&userDirectoryRepoMock{},
		&globalUserChatLinkRepoMock{},
		&globalUserChatProvisionerMock{},
	)

	_, err := uc.EnsureDirectChat(context.Background(), viewerID, viewerID)
	if !errors.Is(err, domain.ErrInvalidInput) {
		t.Fatalf("expected invalid input for self chat, got %v", err)
	}
}

func TestGlobalUserChatUseCaseListRecentChatsDeduplicatesAndKeepsOrder(t *testing.T) {
	t.Parallel()

	viewerID := uuid.MustParse("11111111-1111-1111-1111-111111111111")
	aliceID := uuid.MustParse("aaaaaaaa-aaaa-aaaa-aaaa-aaaaaaaaaaaa")
	bobID := uuid.MustParse("bbbbbbbb-bbbb-bbbb-bbbb-bbbbbbbbbbbb")
	now := time.Now().UTC()

	uc := NewGlobalUserChatUseCase(
		&userDirectoryRepoMock{},
		&globalUserChatLinkRepoMock{
			listRecentByUser: func(_ context.Context, gotUserID uuid.UUID) ([]domain.RecentGlobalUserChat, error) {
				if gotUserID != viewerID {
					t.Fatalf("unexpected viewer id: %s", gotUserID)
				}
				return []domain.RecentGlobalUserChat{
					{
						ChatID:         "chat-bob",
						UserID:         bobID,
						DisplayName:    "Bob",
						AvatarURL:      "/bob.png",
						Email:          "bob@example.com",
						LastActivityAt: now,
					},
					{
						ChatID:         "chat-bob-older",
						UserID:         bobID,
						DisplayName:    "Bob older",
						LastActivityAt: now.Add(-time.Hour),
					},
					{
						ChatID:         "chat-alice",
						UserID:         aliceID,
						DisplayName:    "Alice",
						LastActivityAt: now.Add(-2 * time.Hour),
					},
				}, nil
			},
		},
		&globalUserChatProvisionerMock{},
	)

	items, err := uc.ListRecentChats(context.Background(), viewerID)
	if err != nil {
		t.Fatalf("list recent chats: %v", err)
	}
	if len(items) != 2 {
		t.Fatalf("expected 2 deduplicated chats, got %d", len(items))
	}
	if items[0].UserID != bobID || items[0].ChatID != "chat-bob" {
		t.Fatalf("expected bob first with newest chat, got %+v", items[0])
	}
	if items[1].UserID != aliceID || items[1].ChatID != "chat-alice" {
		t.Fatalf("expected alice second, got %+v", items[1])
	}
}

func TestGlobalUserChatUseCaseListRecentChatsReturnsEmptySlice(t *testing.T) {
	t.Parallel()

	viewerID := uuid.New()

	uc := NewGlobalUserChatUseCase(
		&userDirectoryRepoMock{},
		&globalUserChatLinkRepoMock{
			listRecentByUser: func(context.Context, uuid.UUID) ([]domain.RecentGlobalUserChat, error) {
				return nil, nil
			},
		},
		&globalUserChatProvisionerMock{},
	)

	items, err := uc.ListRecentChats(context.Background(), viewerID)
	if err != nil {
		t.Fatalf("list recent chats: %v", err)
	}
	if len(items) != 0 {
		t.Fatalf("expected empty list, got %d items", len(items))
	}
}
