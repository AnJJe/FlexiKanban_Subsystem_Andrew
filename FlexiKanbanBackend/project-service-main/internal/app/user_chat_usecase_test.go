package app

import (
	"context"
	"errors"
	"testing"

	"github.com/google/uuid"
	"project-service-main/internal/domain"
	"project-service-main/internal/ports"
)

type userChatAccessRepoMock struct {
	hasProjectAccess func(context.Context, uuid.UUID, uuid.UUID) (bool, error)
}

func (m *userChatAccessRepoMock) HasProjectAccess(ctx context.Context, projectID, userID uuid.UUID) (bool, error) {
	if m.hasProjectAccess == nil {
		return false, nil
	}
	return m.hasProjectAccess(ctx, projectID, userID)
}

func (m *userChatAccessRepoMock) HasBoardAccess(context.Context, uuid.UUID, uuid.UUID, uuid.UUID) (bool, error) {
	return false, nil
}

func (m *userChatAccessRepoMock) HasTaskAccess(context.Context, uuid.UUID, uuid.UUID, uuid.UUID, uuid.UUID) (bool, error) {
	return false, nil
}

type userDirectoryRepoMock struct {
	getByID                 func(context.Context, uuid.UUID) (*domain.UserDirectoryEntry, error)
	searchUsers             func(context.Context, string, int) ([]domain.UserDirectoryEntry, error)
	listProjectParticipants func(context.Context, uuid.UUID) ([]domain.UserDirectoryEntry, error)
	getProjectParticipant   func(context.Context, uuid.UUID, uuid.UUID) (*domain.UserDirectoryEntry, error)
	listSharedProjects      func(context.Context, uuid.UUID, uuid.UUID) ([]domain.SharedProjectSummary, error)
}

func (m *userDirectoryRepoMock) GetByID(ctx context.Context, userID uuid.UUID) (*domain.UserDirectoryEntry, error) {
	if m.getByID == nil {
		return nil, domain.ErrNotFound
	}
	return m.getByID(ctx, userID)
}

func (m *userDirectoryRepoMock) SearchUsers(ctx context.Context, query string, limit int) ([]domain.UserDirectoryEntry, error) {
	if m.searchUsers == nil {
		return nil, nil
	}
	return m.searchUsers(ctx, query, limit)
}

func (m *userDirectoryRepoMock) ListProjectParticipants(ctx context.Context, projectID uuid.UUID) ([]domain.UserDirectoryEntry, error) {
	if m.listProjectParticipants == nil {
		return nil, nil
	}
	return m.listProjectParticipants(ctx, projectID)
}

func (m *userDirectoryRepoMock) GetProjectParticipant(ctx context.Context, projectID, userID uuid.UUID) (*domain.UserDirectoryEntry, error) {
	if m.getProjectParticipant == nil {
		return nil, domain.ErrNotFound
	}
	return m.getProjectParticipant(ctx, projectID, userID)
}

func (m *userDirectoryRepoMock) ListSharedProjects(ctx context.Context, viewerID, userID uuid.UUID) ([]domain.SharedProjectSummary, error) {
	if m.listSharedProjects == nil {
		return nil, nil
	}
	return m.listSharedProjects(ctx, viewerID, userID)
}

type userChatLinkRepoMock struct {
	getByChatIDForUser func(context.Context, string, uuid.UUID) (*domain.ChatLink, error)
	create             func(context.Context, *domain.ChatLink) error
	withScopeLock      func(context.Context, string, func(context.Context) error) error
}

func (m *userChatLinkRepoMock) Create(ctx context.Context, link *domain.ChatLink) error {
	if m.create == nil {
		return nil
	}
	return m.create(ctx, link)
}

func (m *userChatLinkRepoMock) ListByProject(context.Context, uuid.UUID, uuid.UUID) ([]*domain.ChatLink, error) {
	return nil, nil
}

func (m *userChatLinkRepoMock) ListByBoard(context.Context, uuid.UUID, uuid.UUID, uuid.UUID) ([]*domain.ChatLink, error) {
	return nil, nil
}

func (m *userChatLinkRepoMock) ListByTask(context.Context, uuid.UUID, uuid.UUID, uuid.UUID, uuid.UUID) ([]*domain.ChatLink, error) {
	return nil, nil
}

func (m *userChatLinkRepoMock) GetByChatIDForUser(ctx context.Context, chatID string, userID uuid.UUID) (*domain.ChatLink, error) {
	if m.getByChatIDForUser == nil {
		return nil, domain.ErrNotFound
	}
	return m.getByChatIDForUser(ctx, chatID, userID)
}

func (m *userChatLinkRepoMock) GetByScopeForUser(context.Context, domain.ChatType, uuid.UUID, *uuid.UUID, *uuid.UUID, uuid.UUID) (*domain.ChatLink, error) {
	return nil, domain.ErrNotFound
}

func (m *userChatLinkRepoMock) WithScopeLock(ctx context.Context, scopeKey string, fn func(context.Context) error) error {
	if m.withScopeLock == nil {
		return fn(ctx)
	}
	return m.withScopeLock(ctx, scopeKey, fn)
}

type userChatProvisionerMock struct {
	inputs []ports.CreateChatInput
	err    error
}

func (m *userChatProvisionerMock) CreateChat(ctx context.Context, input ports.CreateChatInput) error {
	m.inputs = append(m.inputs, input)
	return m.err
}

func TestUserChatUseCaseEnsureDirectChatCreatesDeterministicChat(t *testing.T) {
	t.Parallel()

	projectID := uuid.New()
	viewerID := uuid.MustParse("11111111-1111-1111-1111-111111111111")
	peerID := uuid.MustParse("22222222-2222-2222-2222-222222222222")

	directory := &userDirectoryRepoMock{
		getByID: func(_ context.Context, userID uuid.UUID) (*domain.UserDirectoryEntry, error) {
			if userID != viewerID {
				t.Fatalf("unexpected viewer id: %s", userID)
			}
			return &domain.UserDirectoryEntry{ID: viewerID, DisplayName: "Alice", AvatarURL: "/a.png", Email: "alice@example.com"}, nil
		},
		getProjectParticipant: func(_ context.Context, gotProjectID, userID uuid.UUID) (*domain.UserDirectoryEntry, error) {
			if gotProjectID != projectID {
				t.Fatalf("unexpected project id: %s", gotProjectID)
			}
			if userID != peerID {
				t.Fatalf("unexpected peer id: %s", userID)
			}
			return &domain.UserDirectoryEntry{ID: peerID, DisplayName: "Bob", AvatarURL: "/b.png", Email: "bob@example.com"}, nil
		},
	}

	var createdLink *domain.ChatLink
	links := &userChatLinkRepoMock{
		getByChatIDForUser: func(_ context.Context, _ string, _ uuid.UUID) (*domain.ChatLink, error) {
			return nil, domain.ErrNotFound
		},
		create: func(_ context.Context, link *domain.ChatLink) error {
			createdLink = link
			return nil
		},
	}

	provisioner := &userChatProvisionerMock{}
	uc := NewUserChatUseCase(
		NewAccessUseCase(&userChatAccessRepoMock{
			hasProjectAccess: func(context.Context, uuid.UUID, uuid.UUID) (bool, error) { return true, nil },
		}),
		directory,
		links,
		provisioner,
	)

	chat, err := uc.EnsureDirectChat(context.Background(), projectID, viewerID, peerID)
	if err != nil {
		t.Fatalf("ensure direct chat: %v", err)
	}
	if chat == nil {
		t.Fatal("expected direct chat result")
	}
	if chat.ChatType != domain.ChatTypeUser {
		t.Fatalf("expected chat type user, got %s", chat.ChatType)
	}
	if chat.ProjectID != projectID {
		t.Fatalf("expected project id %s, got %s", projectID, chat.ProjectID)
	}
	expectedChatID := directUserChatID(projectID, viewerID, peerID).String()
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
	if provisioner.inputs[0].ExternalParentID != projectID.String() {
		t.Fatalf("expected project external parent id, got %s", provisioner.inputs[0].ExternalParentID)
	}
	if len(provisioner.inputs[0].Members) != 2 {
		t.Fatalf("expected 2 direct chat members, got %d", len(provisioner.inputs[0].Members))
	}
	if provisioner.inputs[0].Members[0].UserID >= provisioner.inputs[0].Members[1].UserID {
		t.Fatalf("expected deterministic sorted member ordering, got %+v", provisioner.inputs[0].Members)
	}
	if provisioner.inputs[0].Extra["project_id"] != projectID.String() {
		t.Fatalf("expected project id in chat extra metadata")
	}
}

func TestUserChatUseCaseEnsureDirectChatReusesExistingLink(t *testing.T) {
	t.Parallel()

	projectID := uuid.New()
	viewerID := uuid.New()
	peerID := uuid.New()
	existing := &domain.ChatLink{
		ID:        uuid.New(),
		ChatID:    "chat-1",
		ChatType:  domain.ChatTypeUser,
		ProjectID: projectID,
		CreatedBy: viewerID,
	}

	uc := NewUserChatUseCase(
		NewAccessUseCase(&userChatAccessRepoMock{
			hasProjectAccess: func(context.Context, uuid.UUID, uuid.UUID) (bool, error) { return true, nil },
		}),
		&userDirectoryRepoMock{
			getByID: func(_ context.Context, _ uuid.UUID) (*domain.UserDirectoryEntry, error) {
				return &domain.UserDirectoryEntry{ID: viewerID, DisplayName: "Alice"}, nil
			},
			getProjectParticipant: func(_ context.Context, _ uuid.UUID, _ uuid.UUID) (*domain.UserDirectoryEntry, error) {
				return &domain.UserDirectoryEntry{ID: peerID, DisplayName: "Bob"}, nil
			},
		},
		&userChatLinkRepoMock{
			getByChatIDForUser: func(_ context.Context, _ string, _ uuid.UUID) (*domain.ChatLink, error) {
				return existing, nil
			},
		},
		&userChatProvisionerMock{},
	)

	chat, err := uc.EnsureDirectChat(context.Background(), projectID, viewerID, peerID)
	if err != nil {
		t.Fatalf("ensure direct chat: %v", err)
	}
	if chat.ChatID != existing.ChatID {
		t.Fatalf("expected existing chat id %s, got %s", existing.ChatID, chat.ChatID)
	}
}

func TestUserChatUseCaseSearchProjectParticipantsRanksMatches(t *testing.T) {
	t.Parallel()

	projectID := uuid.New()
	viewerID := uuid.MustParse("11111111-1111-1111-1111-111111111111")
	aliceID := uuid.MustParse("aaaaaaaa-aaaa-aaaa-aaaa-aaaaaaaaaaaa")
	bobID := uuid.MustParse("bbbbbbbb-bbbb-bbbb-bbbb-bbbbbbbbbbbb")

	uc := NewUserChatUseCase(
		NewAccessUseCase(&userChatAccessRepoMock{
			hasProjectAccess: func(context.Context, uuid.UUID, uuid.UUID) (bool, error) { return true, nil },
		}),
		&userDirectoryRepoMock{
			listProjectParticipants: func(context.Context, uuid.UUID) ([]domain.UserDirectoryEntry, error) {
				return []domain.UserDirectoryEntry{
					{ID: viewerID, DisplayName: "Viewer", Email: "viewer@example.com"},
					{ID: bobID, DisplayName: "Bob", Email: "bob@example.com"},
					{ID: aliceID, DisplayName: "Alice", Email: "alice@example.com"},
				}, nil
			},
			listSharedProjects: func(_ context.Context, gotViewerID, gotUserID uuid.UUID) ([]domain.SharedProjectSummary, error) {
				if gotViewerID != viewerID {
					t.Fatalf("unexpected viewer id for shared projects: %s", gotViewerID)
				}
				if gotUserID != aliceID {
					t.Fatalf("unexpected shared-project target: %s", gotUserID)
				}
				return []domain.SharedProjectSummary{
					{ProjectID: projectID, Title: "Current Project"},
				}, nil
			},
		},
		&userChatLinkRepoMock{},
		&userChatProvisionerMock{},
	)

	items, err := uc.SearchProjectParticipants(context.Background(), projectID, viewerID, "ali", 10)
	if err != nil {
		t.Fatalf("search project participants: %v", err)
	}
	if len(items) != 1 {
		t.Fatalf("expected 1 participant, got %d", len(items))
	}
	if items[0].UserID != aliceID {
		t.Fatalf("expected alice first, got %s", items[0].UserID)
	}
	if items[0].ChatID == "" {
		t.Fatal("expected deterministic chat id in participant search result")
	}
	if len(items[0].SharedProjects) != 1 || items[0].SharedProjects[0].ProjectID != projectID {
		t.Fatalf("expected shared current project, got %+v", items[0].SharedProjects)
	}
}

func TestUserChatUseCaseListProjectUsersIncludesViewerAndSharedProjects(t *testing.T) {
	t.Parallel()

	projectID := uuid.New()
	viewerID := uuid.MustParse("11111111-1111-1111-1111-111111111111")
	peerID := uuid.MustParse("22222222-2222-2222-2222-222222222222")
	nestedProjectID := uuid.New()

	uc := NewUserChatUseCase(
		NewAccessUseCase(&userChatAccessRepoMock{
			hasProjectAccess: func(context.Context, uuid.UUID, uuid.UUID) (bool, error) { return true, nil },
		}),
		&userDirectoryRepoMock{
			listProjectParticipants: func(context.Context, uuid.UUID) ([]domain.UserDirectoryEntry, error) {
				return []domain.UserDirectoryEntry{
					{ID: viewerID, DisplayName: "Alice", Email: "alice@example.com"},
					{ID: peerID, DisplayName: "Bob", Email: "bob@example.com"},
				}, nil
			},
			listSharedProjects: func(_ context.Context, gotViewerID, gotUserID uuid.UUID) ([]domain.SharedProjectSummary, error) {
				if gotViewerID != viewerID {
					t.Fatalf("unexpected viewer id for shared projects: %s", gotViewerID)
				}
				if gotUserID != peerID {
					t.Fatalf("unexpected shared-project target: %s", gotUserID)
				}
				return []domain.SharedProjectSummary{
					{ProjectID: projectID, Title: "Root Project"},
					{
						ProjectID:        nestedProjectID,
						Title:            "Nested Project",
						ParentProjectIDs: []uuid.UUID{projectID},
						IsNested:         true,
					},
				}, nil
			},
		},
		&userChatLinkRepoMock{},
		&userChatProvisionerMock{},
	)

	items, err := uc.ListProjectUsers(context.Background(), projectID, viewerID, "", 10)
	if err != nil {
		t.Fatalf("list project users: %v", err)
	}
	if len(items) != 2 {
		t.Fatalf("expected 2 users including viewer, got %d", len(items))
	}
	if items[0].UserID != viewerID {
		t.Fatalf("expected viewer first by name, got %s", items[0].UserID)
	}
	if len(items[0].SharedProjects) != 0 {
		t.Fatalf("expected no shared projects for viewer self, got %+v", items[0].SharedProjects)
	}
	if items[1].UserID != peerID {
		t.Fatalf("expected peer second, got %s", items[1].UserID)
	}
	if len(items[1].SharedProjects) != 2 {
		t.Fatalf("expected 2 shared projects for peer, got %+v", items[1].SharedProjects)
	}
	if !items[1].SharedProjects[1].IsNested {
		t.Fatalf("expected nested shared project marker, got %+v", items[1].SharedProjects[1])
	}
}

func TestUserChatUseCaseEnsureDirectChatRejectsSelf(t *testing.T) {
	t.Parallel()

	projectID := uuid.New()
	viewerID := uuid.New()

	uc := NewUserChatUseCase(
		NewAccessUseCase(&userChatAccessRepoMock{
			hasProjectAccess: func(context.Context, uuid.UUID, uuid.UUID) (bool, error) { return true, nil },
		}),
		&userDirectoryRepoMock{},
		&userChatLinkRepoMock{},
		&userChatProvisionerMock{},
	)

	_, err := uc.EnsureDirectChat(context.Background(), projectID, viewerID, viewerID)
	if !errors.Is(err, domain.ErrInvalidInput) {
		t.Fatalf("expected invalid input for self chat, got %v", err)
	}
}
