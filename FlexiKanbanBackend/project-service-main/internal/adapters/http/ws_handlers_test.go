package http

import (
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"github.com/go-chi/chi/v5"
	"github.com/google/uuid"
	wsadapter "project-service-main/internal/adapters/websocket"
	"project-service-main/internal/app"
	"project-service-main/internal/domain"
	"project-service-main/internal/ports"
)

func TestIssueUserChatToken(t *testing.T) {
	t.Parallel()

	expectedUserID := uuid.New()
	projectID := uuid.New()
	link := &domain.ChatLink{
		ID:        uuid.New(),
		ChatID:    "dm-chat-id",
		ChatType:  domain.ChatTypeUser,
		ProjectID: projectID,
		CreatedBy: expectedUserID,
		CreatedAt: time.Now().UTC(),
	}

	repo := &stubChatLinkRepository{
		getByChatIDForUser: func(_ context.Context, chatID string, userID uuid.UUID) (*domain.ChatLink, error) {
			if chatID != link.ChatID {
				t.Fatalf("input.chatID=%s expected.chatID=%s actual.chatID=%s", link.ChatID, link.ChatID, chatID)
			}
			if userID != expectedUserID {
				t.Fatalf("input.userID=%s expected.userID=%s actual.userID=%s", expectedUserID, expectedUserID, userID)
			}
			return link, nil
		},
	}

	wsTokens, err := wsadapter.NewTokenManager([]byte("test-secret"), time.Minute, false)
	if err != nil {
		t.Fatalf("token manager: %v", err)
	}

	handler := &ProjectHandler{
		chatLinks: app.NewChatLinkUseCase(nil, repo),
		wsTokens:  wsTokens,
	}

	req := httptest.NewRequest(http.MethodPost, "http://example.com/chats/user/"+link.ChatID+"/token", strings.NewReader(`{}`))
	req.Header.Set("Content-Type", "application/json")
	req = withRouteParam(req, "chatID", link.ChatID)
	req = req.WithContext(withRequestSafeMode(withRequestUserID(req.Context(), expectedUserID), true))

	rec := httptest.NewRecorder()
	handler.IssueUserChatToken(rec, req)

	if rec.Code != http.StatusOK {
		t.Fatalf("expected status=%d actual=%d body=%s", http.StatusOK, rec.Code, rec.Body.String())
	}

	var resp WSTokenResponse
	if err := json.Unmarshal(rec.Body.Bytes(), &resp); err != nil {
		t.Fatalf("decode response: %v", err)
	}
	if resp.ChatID != link.ChatID {
		t.Fatalf("expected.chatID=%s actual.chatID=%s", link.ChatID, resp.ChatID)
	}
	if resp.ChatType != string(domain.ChatTypeUser) {
		t.Fatalf("expected.chatType=%s actual.chatType=%s", domain.ChatTypeUser, resp.ChatType)
	}
	if strings.TrimSpace(resp.Token) == "" {
		t.Fatalf("expected non-empty websocket token")
	}

	claims, err := wsTokens.Validate(resp.Token, "")
	if err != nil {
		t.Fatalf("validate token: %v", err)
	}
	if claims.Scope != "chat" {
		t.Fatalf("expected.scope=chat actual.scope=%s", claims.Scope)
	}
	if claims.Subject != expectedUserID.String() {
		t.Fatalf("expected.subject=%s actual.subject=%s", expectedUserID, claims.Subject)
	}
	if claims.ProjectID != projectID.String() {
		t.Fatalf("expected.projectID=%s actual.projectID=%s", projectID, claims.ProjectID)
	}
	if claims.ChatID != link.ChatID {
		t.Fatalf("expected.chatID=%s actual.chatID=%s", link.ChatID, claims.ChatID)
	}
	if claims.ChatType != string(domain.ChatTypeUser) {
		t.Fatalf("expected.chatType=%s actual.chatType=%s", domain.ChatTypeUser, claims.ChatType)
	}
	if !claims.SafeMode {
		t.Fatalf("expected safe_mode=true actual=false")
	}
}

func TestIssueUserChatTokenEmbedsAccessSessionID(t *testing.T) {
	t.Parallel()

	expectedUserID := uuid.New()
	expectedSessionID := uuid.New()
	projectID := uuid.New()
	link := &domain.ChatLink{
		ID:        uuid.New(),
		ChatID:    "dm-chat-id",
		ChatType:  domain.ChatTypeUser,
		ProjectID: projectID,
		CreatedBy: expectedUserID,
		CreatedAt: time.Now().UTC(),
	}

	repo := &stubChatLinkRepository{
		getByChatIDForUser: func(_ context.Context, _ string, _ uuid.UUID) (*domain.ChatLink, error) {
			return link, nil
		},
	}

	wsTokens, err := wsadapter.NewTokenManager([]byte("test-secret"), time.Minute, false)
	if err != nil {
		t.Fatalf("token manager: %v", err)
	}

	handler := &ProjectHandler{
		chatLinks: app.NewChatLinkUseCase(nil, repo),
		wsTokens:  wsTokens,
	}

	req := httptest.NewRequest(http.MethodPost, "http://example.com/chats/user/"+link.ChatID+"/token", strings.NewReader(`{}`))
	req.Header.Set("Content-Type", "application/json")
	req = withRouteParam(req, "chatID", link.ChatID)
	req = req.WithContext(
		withRequestAccessSessionID(
			withRequestSafeMode(
				withRequestUserID(req.Context(), expectedUserID),
				true,
			),
			expectedSessionID,
		),
	)

	rec := httptest.NewRecorder()
	handler.IssueUserChatToken(rec, req)

	if rec.Code != http.StatusOK {
		t.Fatalf("expected status=%d actual=%d body=%s", http.StatusOK, rec.Code, rec.Body.String())
	}

	var resp WSTokenResponse
	if err := json.Unmarshal(rec.Body.Bytes(), &resp); err != nil {
		t.Fatalf("decode response: %v", err)
	}

	claims, err := wsTokens.Validate(resp.Token, "")
	if err != nil {
		t.Fatalf("validate token: %v", err)
	}
	if claims.SessionID != expectedSessionID.String() {
		t.Fatalf("expected.sessionID=%s actual.sessionID=%s", expectedSessionID, claims.SessionID)
	}
}

func TestIssueUserChatTokenRejectsNonUserChat(t *testing.T) {
	t.Parallel()

	expectedUserID := uuid.New()
	link := &domain.ChatLink{
		ID:        uuid.New(),
		ChatID:    "project-chat-id",
		ChatType:  domain.ChatTypeProject,
		ProjectID: uuid.New(),
		CreatedBy: expectedUserID,
		CreatedAt: time.Now().UTC(),
	}

	repo := &stubChatLinkRepository{
		getByChatIDForUser: func(_ context.Context, _ string, _ uuid.UUID) (*domain.ChatLink, error) {
			return link, nil
		},
	}

	wsTokens, err := wsadapter.NewTokenManager([]byte("test-secret"), time.Minute, false)
	if err != nil {
		t.Fatalf("token manager: %v", err)
	}

	handler := &ProjectHandler{
		chatLinks: app.NewChatLinkUseCase(nil, repo),
		wsTokens:  wsTokens,
	}

	req := httptest.NewRequest(http.MethodPost, "http://example.com/chats/user/"+link.ChatID+"/token", strings.NewReader(`{}`))
	req.Header.Set("Content-Type", "application/json")
	req = withRouteParam(req, "chatID", link.ChatID)
	req = req.WithContext(withRequestUserID(req.Context(), expectedUserID))

	rec := httptest.NewRecorder()
	handler.IssueUserChatToken(rec, req)

	if rec.Code != http.StatusNotFound {
		t.Fatalf("expected status=%d actual=%d body=%s", http.StatusNotFound, rec.Code, rec.Body.String())
	}
}

func TestIssueUserChatTokenSupportsGlobalUserChats(t *testing.T) {
	t.Parallel()

	expectedUserID := uuid.New()
	link := &domain.GlobalUserChatLink{
		ID:            uuid.New(),
		ChatID:        "global-dm-chat-id",
		ChatType:      domain.ChatTypeUser,
		MemberAUserID: expectedUserID,
		MemberBUserID: uuid.New(),
		CreatedBy:     expectedUserID,
		CreatedAt:     time.Now().UTC(),
	}

	wsTokens, err := wsadapter.NewTokenManager([]byte("test-secret"), time.Minute, false)
	if err != nil {
		t.Fatalf("token manager: %v", err)
	}

	handler := &ProjectHandler{
		chatLinks: app.NewChatLinkUseCase(nil, &stubChatLinkRepository{
			getByChatIDForUser: func(_ context.Context, _ string, _ uuid.UUID) (*domain.ChatLink, error) {
				return nil, domain.ErrNotFound
			},
		}),
		wsTokens: wsTokens,
	}

	handler.globalUserChats = app.NewGlobalUserChatUseCase(
		stubGlobalUserDirectoryRepository{},
		&stubGlobalUserChatRepository{
			getByChatIDForUser: func(_ context.Context, chatID string, userID uuid.UUID) (*domain.GlobalUserChatLink, error) {
				if chatID != link.ChatID {
					t.Fatalf("input.chatID=%s expected.chatID=%s actual.chatID=%s", link.ChatID, link.ChatID, chatID)
				}
				if userID != expectedUserID {
					t.Fatalf("input.userID=%s expected.userID=%s actual.userID=%s", expectedUserID, expectedUserID, userID)
				}
				return link, nil
			},
		},
		stubGlobalChatProvisioner{},
	)

	req := httptest.NewRequest(http.MethodPost, "http://example.com/chats/user/"+link.ChatID+"/token", strings.NewReader(`{}`))
	req.Header.Set("Content-Type", "application/json")
	req = withRouteParam(req, "chatID", link.ChatID)
	req = req.WithContext(withRequestSafeMode(withRequestUserID(req.Context(), expectedUserID), true))

	rec := httptest.NewRecorder()
	handler.IssueUserChatToken(rec, req)

	if rec.Code != http.StatusOK {
		t.Fatalf("expected status=%d actual=%d body=%s", http.StatusOK, rec.Code, rec.Body.String())
	}

	var resp WSTokenResponse
	if err := json.Unmarshal(rec.Body.Bytes(), &resp); err != nil {
		t.Fatalf("decode response: %v", err)
	}

	claims, err := wsTokens.Validate(resp.Token, "")
	if err != nil {
		t.Fatalf("validate token: %v", err)
	}
	if claims.ProjectID != "" {
		t.Fatalf("expected empty projectID for global user chat actual=%s", claims.ProjectID)
	}
	if claims.ChatID != link.ChatID {
		t.Fatalf("expected.chatID=%s actual.chatID=%s", link.ChatID, claims.ChatID)
	}
	if claims.ChatType != string(domain.ChatTypeUser) {
		t.Fatalf("expected.chatType=%s actual.chatType=%s", domain.ChatTypeUser, claims.ChatType)
	}
}

func TestValidateChatTokenUsesCurrentProfileData(t *testing.T) {
	t.Parallel()

	userID := uuid.New()
	projectID := uuid.New()

	wsTokens, err := wsadapter.NewTokenManager([]byte("test-secret"), time.Minute, false)
	if err != nil {
		t.Fatalf("token manager: %v", err)
	}
	token, _, err := wsTokens.IssueChatToken(userID, projectID, nil, nil, "chat-1", string(domain.ChatTypeUser), false, "")
	if err != nil {
		t.Fatalf("issue token: %v", err)
	}

	handler := &ProjectHandler{
		wsTokens:         wsTokens,
		wsInternalToken:  "internal-token",
		chatUserProfiles: stubChatUserProfileLookup{profile: ChatUserProfile{DisplayName: "Alice", AvatarURL: "/avatars/u/a.png", SafeMode: true}, found: true},
	}

	req := httptest.NewRequest(http.MethodPost, "http://example.com/projects/internal/chats/token/validate", strings.NewReader(`{"token":"`+token+`"}`))
	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("X-Internal-Token", "internal-token")

	rec := httptest.NewRecorder()
	handler.ValidateChatToken(rec, req)

	if rec.Code != http.StatusOK {
		t.Fatalf("expected status=%d actual=%d body=%s", http.StatusOK, rec.Code, rec.Body.String())
	}

	var resp ValidateChatTokenResponse
	if err := json.Unmarshal(rec.Body.Bytes(), &resp); err != nil {
		t.Fatalf("decode response: %v", err)
	}
	if !resp.SafeMode {
		t.Fatalf("expected safe_mode=true actual=false")
	}
	if resp.DisplayName != "Alice" {
		t.Fatalf("expected display_name=Alice actual=%s", resp.DisplayName)
	}
	if resp.AvatarURL != "/avatars/u/a.png" {
		t.Fatalf("expected avatar_url=/avatars/u/a.png actual=%s", resp.AvatarURL)
	}
}

func TestValidateChatTokenRejectsRevokedAccessSession(t *testing.T) {
	t.Parallel()

	userID := uuid.New()
	projectID := uuid.New()
	sessionID := uuid.New()

	wsTokens, err := wsadapter.NewTokenManager([]byte("test-secret"), time.Minute, false)
	if err != nil {
		t.Fatalf("token manager: %v", err)
	}
	token, _, err := wsTokens.IssueChatTokenWithSession(userID, sessionID, projectID, nil, nil, "chat-1", string(domain.ChatTypeUser), false, "")
	if err != nil {
		t.Fatalf("issue token: %v", err)
	}

	handler := &ProjectHandler{
		wsTokens:               wsTokens,
		wsInternalToken:        "internal-token",
		accessSessionValidator: stubAccessSessionValidator{active: false},
	}

	req := httptest.NewRequest(http.MethodPost, "http://example.com/projects/internal/chats/token/validate", strings.NewReader(`{"token":"`+token+`"}`))
	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("X-Internal-Token", "internal-token")

	rec := httptest.NewRecorder()
	handler.ValidateChatToken(rec, req)

	if rec.Code != http.StatusUnauthorized {
		t.Fatalf("expected status=%d actual=%d body=%s", http.StatusUnauthorized, rec.Code, rec.Body.String())
	}
}

func withRouteParam(req *http.Request, key, value string) *http.Request {
	routeCtx := chi.NewRouteContext()
	routeCtx.URLParams.Add(key, value)
	return req.WithContext(context.WithValue(req.Context(), chi.RouteCtxKey, routeCtx))
}

type stubChatLinkRepository struct {
	getByChatIDForUser func(context.Context, string, uuid.UUID) (*domain.ChatLink, error)
}

type stubGlobalUserDirectoryRepository struct{}

type stubGlobalUserChatRepository struct {
	getByChatIDForUser func(context.Context, string, uuid.UUID) (*domain.GlobalUserChatLink, error)
	listRecentByUser   func(context.Context, uuid.UUID) ([]domain.RecentGlobalUserChat, error)
}

type stubGlobalChatProvisioner struct{}

type stubChatUserProfileLookup struct {
	profile ChatUserProfile
	found   bool
	err     error
}

type stubAccessSessionValidator struct {
	active bool
	err    error
}

func (s stubChatUserProfileLookup) LookupChatUserProfile(context.Context, uuid.UUID) (ChatUserProfile, bool, error) {
	return s.profile, s.found, s.err
}

func (s stubAccessSessionValidator) IsAccessSessionActive(context.Context, uuid.UUID, uuid.UUID) (bool, error) {
	return s.active, s.err
}

func (s *stubChatLinkRepository) Create(context.Context, *domain.ChatLink) error {
	return nil
}

func (s *stubChatLinkRepository) ListByProject(context.Context, uuid.UUID, uuid.UUID) ([]*domain.ChatLink, error) {
	return nil, nil
}

func (s *stubChatLinkRepository) ListByBoard(context.Context, uuid.UUID, uuid.UUID, uuid.UUID) ([]*domain.ChatLink, error) {
	return nil, nil
}

func (s *stubChatLinkRepository) ListByTask(context.Context, uuid.UUID, uuid.UUID, uuid.UUID, uuid.UUID) ([]*domain.ChatLink, error) {
	return nil, nil
}

func (s *stubChatLinkRepository) GetByChatIDForUser(ctx context.Context, chatID string, userID uuid.UUID) (*domain.ChatLink, error) {
	if s.getByChatIDForUser == nil {
		return nil, domain.ErrNotFound
	}
	return s.getByChatIDForUser(ctx, chatID, userID)
}

func (s *stubChatLinkRepository) GetByScopeForUser(context.Context, domain.ChatType, uuid.UUID, *uuid.UUID, *uuid.UUID, uuid.UUID) (*domain.ChatLink, error) {
	return nil, domain.ErrNotFound
}

func (s *stubChatLinkRepository) WithScopeLock(ctx context.Context, _ string, fn func(context.Context) error) error {
	if fn == nil {
		return nil
	}
	return fn(ctx)
}

func (stubGlobalUserDirectoryRepository) GetByID(context.Context, uuid.UUID) (*domain.UserDirectoryEntry, error) {
	return nil, domain.ErrNotFound
}

func (stubGlobalUserDirectoryRepository) SearchUsers(context.Context, string, int) ([]domain.UserDirectoryEntry, error) {
	return nil, nil
}

func (stubGlobalUserDirectoryRepository) ListProjectParticipants(context.Context, uuid.UUID) ([]domain.UserDirectoryEntry, error) {
	return nil, nil
}

func (stubGlobalUserDirectoryRepository) GetProjectParticipant(context.Context, uuid.UUID, uuid.UUID) (*domain.UserDirectoryEntry, error) {
	return nil, domain.ErrNotFound
}

func (stubGlobalUserDirectoryRepository) ListSharedProjects(context.Context, uuid.UUID, uuid.UUID) ([]domain.SharedProjectSummary, error) {
	return nil, nil
}

func (s *stubGlobalUserChatRepository) Create(context.Context, *domain.GlobalUserChatLink) error {
	return nil
}

func (s *stubGlobalUserChatRepository) GetByChatIDForUser(ctx context.Context, chatID string, userID uuid.UUID) (*domain.GlobalUserChatLink, error) {
	if s.getByChatIDForUser == nil {
		return nil, domain.ErrNotFound
	}
	return s.getByChatIDForUser(ctx, chatID, userID)
}

func (s *stubGlobalUserChatRepository) ListRecentByUser(ctx context.Context, userID uuid.UUID) ([]domain.RecentGlobalUserChat, error) {
	if s.listRecentByUser == nil {
		return nil, nil
	}
	return s.listRecentByUser(ctx, userID)
}

func (s *stubGlobalUserChatRepository) WithScopeLock(ctx context.Context, _ string, fn func(context.Context) error) error {
	if fn == nil {
		return nil
	}
	return fn(ctx)
}

func (stubGlobalChatProvisioner) CreateChat(context.Context, ports.CreateChatInput) error {
	return nil
}
