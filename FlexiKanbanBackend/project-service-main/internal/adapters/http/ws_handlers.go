package http

import (
	"context"
	"errors"
	"net/http"
	"strings"
	"sync"
	"time"

	"github.com/go-chi/chi/v5"
	"github.com/google/uuid"
	"github.com/gorilla/websocket"
	wsadapter "project-service-main/internal/adapters/websocket"
	"project-service-main/internal/app"
	"project-service-main/internal/domain"
	"project-service-main/internal/moderation"
)

const (
	wsAccessSessionRefreshInterval = 3 * time.Second
	wsAccessSessionRefreshTimeout  = 2 * time.Second
)

type WSTokenRequest struct {
	UserID string `json:"-" swaggerignore:"true"`
}

type WSTokenResponse struct {
	Token     string    `json:"token"`
	ExpiresAt time.Time `json:"expires_at"`
	WSURL     string    `json:"ws_url,omitempty"`
	ChatID    string    `json:"chat_id,omitempty"`
	ChatType  string    `json:"chat_type,omitempty"`
}

type CreateChatLinkRequest struct {
	UserID   string  `json:"-" swaggerignore:"true"`
	ChatID   string  `json:"chat_id"`
	ChatType string  `json:"chat_type"`
	BoardID  *string `json:"board_id,omitempty"`
	TaskID   *string `json:"task_id,omitempty"`
}

type ListChatLinksResponse struct {
	Chats []*domain.ChatLink `json:"chats"`
	Total int                `json:"total"`
}

type ValidateChatTokenRequest struct {
	Token  string `json:"token"`
	Origin string `json:"origin,omitempty"`
}

type ValidateChatTokenResponse struct {
	UserID      string    `json:"user_id"`
	ProjectID   string    `json:"project_id"`
	BoardID     string    `json:"board_id,omitempty"`
	TaskID      string    `json:"task_id,omitempty"`
	ChatID      string    `json:"chat_id,omitempty"`
	ChatType    string    `json:"chat_type,omitempty"`
	DisplayName string    `json:"display_name,omitempty"`
	AvatarURL   string    `json:"avatar_url,omitempty"`
	SafeMode    bool      `json:"safe_mode"`
	Scope       string    `json:"scope"`
	ExpiresAt   time.Time `json:"expires_at"`
}

// IssueProjectWSToken godoc
// @Summary Issue websocket token for project
// @Description Returns short-lived token for project websocket access
// @Tags websocket
// @Accept  json
// @Produce  json
// @Param id path string true "Project ID"
// @Param token body WSTokenRequest true "Token request"
// @Success 200 {object} WSTokenResponse
// @Failure 400 {object} errorResponse
// @Failure 403 {object} errorResponse
// @Failure 404 {object} errorResponse
// @Failure 500 {object} errorResponse
// @Router /projects/{id}/ws/token [post]
func (h *ProjectHandler) IssueProjectWSToken(w http.ResponseWriter, r *http.Request) {
	projectID, err := parseUUIDParam(chi.URLParam(r, "id"))
	if err != nil {
		writeError(w, http.StatusBadRequest, domain.ErrInvalidProjectID.Error())
		return
	}
	var req WSTokenRequest
	if err := decodeJSON(w, r, &req); err != nil {
		writeError(w, http.StatusBadRequest, domain.ErrInvalidJSON.Error())
		return
	}
	userID, err := parseUserIDRequest(r, req.UserID)
	if err != nil {
		writeUserIDError(w, err)
		return
	}
	if err := h.access.EnsureProjectAccess(r.Context(), projectID, userID); err != nil {
		status, message := mapError(err)
		writeError(w, status, message)
		return
	}
	token, exp, err := h.wsTokens.IssueProjectTokenWithSession(
		userID,
		requestAccessSessionID(r),
		projectID,
		strings.TrimSpace(r.Header.Get("Origin")),
	)
	if err != nil {
		writeError(w, http.StatusInternalServerError, domain.ErrInternal.Error())
		return
	}
	writeJSON(w, http.StatusOK, WSTokenResponse{
		Token:     token,
		ExpiresAt: exp,
		WSURL:     "/projects/" + projectID.String() + "/ws",
	})
}

// IssueBoardWSToken godoc
// @Summary Issue websocket token for board
// @Description Returns short-lived token for board websocket access
// @Tags websocket
// @Accept  json
// @Produce  json
// @Param id path string true "Project ID"
// @Param boardID path string true "Board ID"
// @Param token body WSTokenRequest true "Token request"
// @Success 200 {object} WSTokenResponse
// @Failure 400 {object} errorResponse
// @Failure 403 {object} errorResponse
// @Failure 404 {object} errorResponse
// @Failure 500 {object} errorResponse
// @Router /projects/{id}/boards/{boardID}/ws/token [post]
func (h *ProjectHandler) IssueBoardWSToken(w http.ResponseWriter, r *http.Request) {
	projectID, err := parseUUIDParam(chi.URLParam(r, "id"))
	if err != nil {
		writeError(w, http.StatusBadRequest, domain.ErrInvalidProjectID.Error())
		return
	}
	boardID, err := parseUUIDParam(chi.URLParam(r, "boardID"))
	if err != nil {
		writeError(w, http.StatusBadRequest, domain.ErrInvalidBoardID.Error())
		return
	}
	var req WSTokenRequest
	if err := decodeJSON(w, r, &req); err != nil {
		writeError(w, http.StatusBadRequest, domain.ErrInvalidJSON.Error())
		return
	}
	userID, err := parseUserIDRequest(r, req.UserID)
	if err != nil {
		writeUserIDError(w, err)
		return
	}
	if err := h.access.EnsureBoardAccess(r.Context(), projectID, boardID, userID); err != nil {
		status, message := mapError(err)
		writeError(w, status, message)
		return
	}
	token, exp, err := h.wsTokens.IssueBoardTokenWithSession(
		userID,
		requestAccessSessionID(r),
		projectID,
		boardID,
		strings.TrimSpace(r.Header.Get("Origin")),
	)
	if err != nil {
		writeError(w, http.StatusInternalServerError, domain.ErrInternal.Error())
		return
	}
	writeJSON(w, http.StatusOK, WSTokenResponse{
		Token:     token,
		ExpiresAt: exp,
		WSURL:     "/projects/" + projectID.String() + "/boards/" + boardID.String() + "/ws",
	})
}

// ServeProjectWS handles websocket upgrade for project room.
// @Summary Project websocket
// @Description Upgrade to websocket for project updates
// @Tags websocket
// @Param id path string true "Project ID"
// @Param token query string true "Websocket token"
// @Success 101 {string} string "Switching Protocols"
// @Failure 401 {object} errorResponse
// @Failure 403 {object} errorResponse
// @Router /projects/{id}/ws [get]
func (h *ProjectHandler) ServeProjectWS(w http.ResponseWriter, r *http.Request) {
	projectID, err := parseUUIDParam(chi.URLParam(r, "id"))
	if err != nil {
		writeError(w, http.StatusBadRequest, domain.ErrInvalidProjectID.Error())
		return
	}
	token := extractWSToken(r)
	claims, err := h.wsTokens.Validate(token, strings.TrimSpace(r.Header.Get("Origin")))
	if err != nil {
		writeError(w, http.StatusUnauthorized, domain.ErrUnauthorized.Error())
		return
	}
	if claims.Scope != "project" || claims.ProjectID != projectID.String() {
		writeError(w, http.StatusForbidden, domain.ErrForbidden.Error())
		return
	}
	userID, err := uuid.Parse(claims.Subject)
	if err != nil {
		writeError(w, http.StatusUnauthorized, domain.ErrUnauthorized.Error())
		return
	}
	sessionID, err := parseOptionalClaimSessionID(claims.SessionID)
	if err != nil {
		writeError(w, http.StatusUnauthorized, domain.ErrUnauthorized.Error())
		return
	}
	if active, ok := h.resolveAccessSessionState(r.Context(), userID, sessionID); ok && !active {
		writeError(w, http.StatusUnauthorized, domain.ErrUnauthorized.Error())
		return
	}

	conn, err := wsUpgrader(h.allowedOrigins).Upgrade(w, r, nil)
	if err != nil {
		return
	}
	client := wsadapter.NewClient(conn)
	projectRoom := wsadapter.ProjectRoom(projectID.String())
	userRoom := wsadapter.UserRoom(claims.Subject)
	if h.metrics != nil {
		h.metrics.IncWebsocketConnection("project")
	}
	h.wsHub.Join(projectRoom, client)
	h.wsHub.Join(userRoom, client)
	stopRefresh := h.startWSAccessSessionRefresh(client, userID, sessionID)
	go client.WritePump()
	go client.ReadPump(func() {
		stopRefresh()
		if h.metrics != nil {
			h.metrics.DecWebsocketConnection("project")
		}
		h.wsHub.Leave(projectRoom, client)
		h.wsHub.Leave(userRoom, client)
	})
}

// ServeBoardWS handles websocket upgrade for board room.
// @Summary Board websocket
// @Description Upgrade to websocket for board updates
// @Tags websocket
// @Param id path string true "Project ID"
// @Param boardID path string true "Board ID"
// @Param token query string true "Websocket token"
// @Success 101 {string} string "Switching Protocols"
// @Failure 401 {object} errorResponse
// @Failure 403 {object} errorResponse
// @Router /projects/{id}/boards/{boardID}/ws [get]
func (h *ProjectHandler) ServeBoardWS(w http.ResponseWriter, r *http.Request) {
	projectID, err := parseUUIDParam(chi.URLParam(r, "id"))
	if err != nil {
		writeError(w, http.StatusBadRequest, domain.ErrInvalidProjectID.Error())
		return
	}
	boardID, err := parseUUIDParam(chi.URLParam(r, "boardID"))
	if err != nil {
		writeError(w, http.StatusBadRequest, domain.ErrInvalidBoardID.Error())
		return
	}
	token := extractWSToken(r)
	claims, err := h.wsTokens.Validate(token, strings.TrimSpace(r.Header.Get("Origin")))
	if err != nil {
		writeError(w, http.StatusUnauthorized, domain.ErrUnauthorized.Error())
		return
	}
	if claims.Scope != "board" || claims.ProjectID != projectID.String() || claims.BoardID != boardID.String() {
		writeError(w, http.StatusForbidden, domain.ErrForbidden.Error())
		return
	}
	userID, err := uuid.Parse(claims.Subject)
	if err != nil {
		writeError(w, http.StatusUnauthorized, domain.ErrUnauthorized.Error())
		return
	}
	sessionID, err := parseOptionalClaimSessionID(claims.SessionID)
	if err != nil {
		writeError(w, http.StatusUnauthorized, domain.ErrUnauthorized.Error())
		return
	}
	if active, ok := h.resolveAccessSessionState(r.Context(), userID, sessionID); ok && !active {
		writeError(w, http.StatusUnauthorized, domain.ErrUnauthorized.Error())
		return
	}

	conn, err := wsUpgrader(h.allowedOrigins).Upgrade(w, r, nil)
	if err != nil {
		return
	}
	client := wsadapter.NewClient(conn)
	boardRoom := wsadapter.BoardRoom(boardID.String())
	userRoom := wsadapter.UserRoom(claims.Subject)
	if h.metrics != nil {
		h.metrics.IncWebsocketConnection("board")
	}
	h.wsHub.Join(boardRoom, client)
	h.wsHub.Join(userRoom, client)
	stopRefresh := h.startWSAccessSessionRefresh(client, userID, sessionID)
	go client.WritePump()
	go client.ReadPump(func() {
		stopRefresh()
		if h.metrics != nil {
			h.metrics.DecWebsocketConnection("board")
		}
		h.wsHub.Leave(boardRoom, client)
		h.wsHub.Leave(userRoom, client)
	})
}

// CreateChatLink godoc
// @Summary Create chat link
// @Description Links chat to project/board/task
// @Tags chats
// @Accept json
// @Produce json
// @Param id path string true "Project ID"
// @Param chat body CreateChatLinkRequest true "Chat link request"
// @Success 201 {object} domain.ChatLink
// @Failure 400 {object} errorResponse
// @Failure 403 {object} errorResponse
// @Failure 404 {object} errorResponse
// @Failure 409 {object} errorResponse
// @Failure 500 {object} errorResponse
// @Router /projects/{id}/chats [post]
func (h *ProjectHandler) CreateChatLink(w http.ResponseWriter, r *http.Request) {
	projectID, err := parseUUIDParam(chi.URLParam(r, "id"))
	if err != nil {
		writeError(w, http.StatusBadRequest, domain.ErrInvalidProjectID.Error())
		return
	}
	var req CreateChatLinkRequest
	if err := decodeJSON(w, r, &req); err != nil {
		writeError(w, http.StatusBadRequest, domain.ErrInvalidJSON.Error())
		return
	}
	userID, err := parseUserIDRequest(r, req.UserID)
	if err != nil {
		writeUserIDError(w, err)
		return
	}
	boardID, err := parseOptionalUUID(req.BoardID)
	if err != nil {
		writeError(w, http.StatusBadRequest, domain.ErrInvalidBoardID.Error())
		return
	}
	taskID, err := parseOptionalUUID(req.TaskID)
	if err != nil {
		writeError(w, http.StatusBadRequest, domain.ErrInvalidTaskID.Error())
		return
	}
	link, err := h.chatLinks.CreateLink(r.Context(), app.CreateChatLinkInput{
		UserID:    userID,
		ProjectID: projectID,
		BoardID:   boardID,
		TaskID:    taskID,
		ChatID:    req.ChatID,
		ChatType:  req.ChatType,
	})
	if err != nil {
		status, message := mapError(err)
		writeError(w, status, message)
		return
	}
	writeJSON(w, http.StatusCreated, link)
}

// ListChatLinks godoc
// @Summary List chat links
// @Description Returns chat links for project/board/task
// @Tags chats
// @Accept json
// @Produce json
// @Param id path string true "Project ID"
// @Param board_id query string false "Board ID"
// @Param task_id query string false "Task ID"
// @Success 200 {object} ListChatLinksResponse
// @Failure 400 {object} errorResponse
// @Failure 403 {object} errorResponse
// @Failure 404 {object} errorResponse
// @Failure 500 {object} errorResponse
// @Router /projects/{id}/chats [get]
func (h *ProjectHandler) ListChatLinks(w http.ResponseWriter, r *http.Request) {
	projectID, err := parseUUIDParam(chi.URLParam(r, "id"))
	if err != nil {
		writeError(w, http.StatusBadRequest, domain.ErrInvalidProjectID.Error())
		return
	}
	userID, err := parseUserIDQuery(r)
	if err != nil {
		writeUserIDError(w, err)
		return
	}
	var boardID *uuid.UUID
	if raw := strings.TrimSpace(r.URL.Query().Get("board_id")); raw != "" {
		boardID, err = parseOptionalUUID(&raw)
		if err != nil {
			writeError(w, http.StatusBadRequest, domain.ErrInvalidBoardID.Error())
			return
		}
	}
	var taskID *uuid.UUID
	if raw := strings.TrimSpace(r.URL.Query().Get("task_id")); raw != "" {
		taskID, err = parseOptionalUUID(&raw)
		if err != nil {
			writeError(w, http.StatusBadRequest, domain.ErrInvalidTaskID.Error())
			return
		}
	}
	links, err := h.chatLinks.ListLinks(r.Context(), app.ListChatLinksInput{
		UserID:    userID,
		ProjectID: projectID,
		BoardID:   boardID,
		TaskID:    taskID,
	})
	if err != nil {
		status, message := mapError(err)
		writeError(w, status, message)
		return
	}
	if h.autoChats != nil && !hasScopedChatLink(links, boardID, taskID) {
		if err := h.ensureScopedChatLink(r.Context(), projectID, userID, boardID, taskID); err != nil {
			status, message := mapError(err)
			writeError(w, status, message)
			return
		}
		links, err = h.chatLinks.ListLinks(r.Context(), app.ListChatLinksInput{
			UserID:    userID,
			ProjectID: projectID,
			BoardID:   boardID,
			TaskID:    taskID,
		})
		if err != nil {
			status, message := mapError(err)
			writeError(w, status, message)
			return
		}
	}
	writeJSON(w, http.StatusOK, ListChatLinksResponse{Chats: links, Total: len(links)})
}

// IssueChatToken godoc
// @Summary Issue chat access token
// @Description Returns short-lived token for chat access via chat-service
// @Tags chats
// @Accept json
// @Produce json
// @Param id path string true "Project ID"
// @Param chatID path string true "Chat ID"
// @Param token body WSTokenRequest true "Token request"
// @Success 200 {object} WSTokenResponse
// @Failure 400 {object} errorResponse
// @Failure 403 {object} errorResponse
// @Failure 404 {object} errorResponse
// @Failure 500 {object} errorResponse
// @Router /projects/{id}/chats/{chatID}/token [post]
func (h *ProjectHandler) IssueChatToken(w http.ResponseWriter, r *http.Request) {
	projectID, err := parseUUIDParam(chi.URLParam(r, "id"))
	if err != nil {
		writeError(w, http.StatusBadRequest, domain.ErrInvalidProjectID.Error())
		return
	}
	chatID := chi.URLParam(r, "chatID")
	var req WSTokenRequest
	if err := decodeJSON(w, r, &req); err != nil {
		writeError(w, http.StatusBadRequest, domain.ErrInvalidJSON.Error())
		return
	}
	userID, err := parseUserIDRequest(r, req.UserID)
	if err != nil {
		writeUserIDError(w, err)
		return
	}
	link, err := h.chatLinks.GetByChatIDForUser(r.Context(), chatID, userID)
	if errors.Is(err, domain.ErrNotFound) && h.autoChats != nil {
		if _, ensureErr := h.autoChats.EnsureChatByID(r.Context(), projectID, chatID, userID); ensureErr != nil && !errors.Is(ensureErr, domain.ErrNotFound) {
			status, message := mapError(ensureErr)
			writeError(w, status, message)
			return
		}
		link, err = h.chatLinks.GetByChatIDForUser(r.Context(), chatID, userID)
	}
	if err != nil {
		status, message := mapError(err)
		writeError(w, status, message)
		return
	}
	if link.ProjectID != projectID {
		writeError(w, http.StatusNotFound, domain.ErrNotFound.Error())
		return
	}
	h.writeChatTokenResponse(w, r, userID, link)
}

// IssueUserChatToken godoc
// @Summary Issue user chat access token
// @Description Returns short-lived token for direct-message chat access via chat-service
// @Tags chats
// @Accept json
// @Produce json
// @Param chatID path string true "Chat ID"
// @Param token body WSTokenRequest true "Token request"
// @Success 200 {object} WSTokenResponse
// @Failure 400 {object} errorResponse
// @Failure 401 {object} errorResponse
// @Failure 404 {object} errorResponse
// @Failure 500 {object} errorResponse
// @Router /chats/user/{chatID}/token [post]
func (h *ProjectHandler) IssueUserChatToken(w http.ResponseWriter, r *http.Request) {
	chatID := chi.URLParam(r, "chatID")
	var req WSTokenRequest
	if err := decodeJSON(w, r, &req); err != nil {
		writeError(w, http.StatusBadRequest, domain.ErrInvalidJSON.Error())
		return
	}
	userID, err := parseUserIDRequest(r, req.UserID)
	if err != nil {
		writeUserIDError(w, err)
		return
	}
	link, err := h.chatLinks.GetByChatIDForUser(r.Context(), chatID, userID)
	if err != nil {
		if errors.Is(err, domain.ErrNotFound) && h.globalUserChats != nil {
			globalLink, globalErr := h.globalUserChats.GetChatLinkForUser(r.Context(), chatID, userID)
			if globalErr == nil {
				h.writeGlobalChatTokenResponse(w, r, userID, globalLink)
				return
			}
			err = globalErr
		}
		status, message := mapError(err)
		writeError(w, status, message)
		return
	}
	if link.ChatType != domain.ChatTypeUser {
		writeError(w, http.StatusNotFound, domain.ErrNotFound.Error())
		return
	}
	h.writeChatTokenResponse(w, r, userID, link)
}

func (h *ProjectHandler) writeChatTokenResponse(w http.ResponseWriter, r *http.Request, userID uuid.UUID, link *domain.ChatLink) {
	safeMode := requestSafeMode(r)
	token, exp, err := h.wsTokens.IssueChatTokenWithSession(
		userID,
		requestAccessSessionID(r),
		link.ProjectID,
		link.BoardID,
		link.TaskID,
		link.ChatID,
		string(link.ChatType),
		safeMode,
		strings.TrimSpace(r.Header.Get("Origin")),
	)
	if err != nil {
		writeError(w, http.StatusInternalServerError, domain.ErrInternal.Error())
		return
	}
	writeJSON(w, http.StatusOK, WSTokenResponse{
		Token:     token,
		ExpiresAt: exp,
		ChatID:    link.ChatID,
		ChatType:  string(link.ChatType),
	})
}

func (h *ProjectHandler) writeGlobalChatTokenResponse(w http.ResponseWriter, r *http.Request, userID uuid.UUID, link *domain.GlobalUserChatLink) {
	if h == nil || h.wsTokens == nil || link == nil {
		writeError(w, http.StatusInternalServerError, domain.ErrInternal.Error())
		return
	}
	safeMode := requestSafeMode(r)
	token, exp, err := h.wsTokens.IssueChatTokenWithSession(
		userID,
		requestAccessSessionID(r),
		uuid.Nil,
		nil,
		nil,
		link.ChatID,
		string(link.ChatType),
		safeMode,
		strings.TrimSpace(r.Header.Get("Origin")),
	)
	if err != nil {
		writeError(w, http.StatusInternalServerError, domain.ErrInternal.Error())
		return
	}
	writeJSON(w, http.StatusOK, WSTokenResponse{
		Token:     token,
		ExpiresAt: exp,
		ChatID:    link.ChatID,
		ChatType:  string(link.ChatType),
	})
}

// ValidateChatToken godoc
// @Summary Validate chat token (internal)
// @Description Validates chat token for chat-service consumption
// @Tags internal
// @Accept json
// @Produce json
// @Param token body ValidateChatTokenRequest true "Token validation"
// @Success 200 {object} ValidateChatTokenResponse
// @Failure 401 {object} errorResponse
// @Failure 403 {object} errorResponse
// @Failure 500 {object} errorResponse
// @Router /projects/internal/chats/token/validate [post]
func (h *ProjectHandler) ValidateChatToken(w http.ResponseWriter, r *http.Request) {
	if h.wsInternalToken == "" || strings.TrimSpace(r.Header.Get("X-Internal-Token")) != h.wsInternalToken {
		writeError(w, http.StatusForbidden, domain.ErrForbidden.Error())
		return
	}
	var req ValidateChatTokenRequest
	if err := decodeJSON(w, r, &req); err != nil {
		writeError(w, http.StatusBadRequest, domain.ErrInvalidJSON.Error())
		return
	}
	origin := strings.TrimSpace(req.Origin)
	if origin == "" {
		origin = strings.TrimSpace(r.Header.Get("Origin"))
	}
	claims, err := h.wsTokens.Validate(req.Token, origin)
	if err != nil {
		writeError(w, http.StatusUnauthorized, domain.ErrUnauthorized.Error())
		return
	}
	if claims.Scope != "chat" {
		writeError(w, http.StatusUnauthorized, domain.ErrUnauthorized.Error())
		return
	}
	if sessionID, err := parseOptionalClaimSessionID(claims.SessionID); err != nil {
		writeError(w, http.StatusUnauthorized, domain.ErrUnauthorized.Error())
		return
	} else if userID, parseErr := uuid.Parse(claims.Subject); parseErr == nil {
		if active, ok := h.resolveAccessSessionState(r.Context(), userID, sessionID); ok && !active {
			writeError(w, http.StatusUnauthorized, domain.ErrUnauthorized.Error())
			return
		}
	}
	resp := ValidateChatTokenResponse{
		UserID:    claims.Subject,
		ProjectID: claims.ProjectID,
		BoardID:   claims.BoardID,
		TaskID:    claims.TaskID,
		ChatID:    claims.ChatID,
		ChatType:  claims.ChatType,
		SafeMode:  claims.SafeMode,
		Scope:     claims.Scope,
		ExpiresAt: time.Unix(claims.ExpiresAt, 0).UTC(),
	}
	if h.chatUserProfiles != nil {
		if userID, parseErr := uuid.Parse(claims.Subject); parseErr == nil {
			if profile, ok, lookupErr := h.chatUserProfiles.LookupChatUserProfile(r.Context(), userID); lookupErr == nil && ok {
				resp.DisplayName = profile.DisplayName
				resp.AvatarURL = profile.AvatarURL
				resp.SafeMode = profile.SafeMode
			}
		}
	}
	writeJSON(w, http.StatusOK, resp)
}

func extractWSToken(r *http.Request) string {
	if r == nil {
		return ""
	}
	if token := strings.TrimSpace(r.URL.Query().Get("token")); token != "" {
		return token
	}
	if token := strings.TrimSpace(r.Header.Get("X-WS-Token")); token != "" {
		return token
	}
	auth := strings.TrimSpace(r.Header.Get("Authorization"))
	if strings.HasPrefix(auth, "Bearer ") {
		return strings.TrimSpace(strings.TrimPrefix(auth, "Bearer "))
	}
	return ""
}

func requestAccessSessionID(r *http.Request) uuid.UUID {
	if r == nil {
		return uuid.Nil
	}
	sessionID, ok := requestAccessSessionIDFromContext(r.Context())
	if !ok {
		return uuid.Nil
	}
	return sessionID
}

func parseOptionalClaimSessionID(raw string) (uuid.UUID, error) {
	trimmed := strings.TrimSpace(raw)
	if trimmed == "" {
		return uuid.Nil, nil
	}
	return uuid.Parse(trimmed)
}

func (h *ProjectHandler) resolveAccessSessionState(ctx context.Context, userID uuid.UUID, sessionID uuid.UUID) (bool, bool) {
	if h == nil || h.accessSessionValidator == nil || userID == uuid.Nil || sessionID == uuid.Nil {
		return true, false
	}
	checkCtx := ctx
	var cancel context.CancelFunc
	if checkCtx == nil {
		checkCtx = context.Background()
	}
	if _, hasDeadline := checkCtx.Deadline(); !hasDeadline {
		checkCtx, cancel = context.WithTimeout(checkCtx, wsAccessSessionRefreshTimeout)
		defer cancel()
	}
	active, err := h.accessSessionValidator.IsAccessSessionActive(checkCtx, userID, sessionID)
	if err != nil {
		return true, false
	}
	return active, true
}

func (h *ProjectHandler) startWSAccessSessionRefresh(client *wsadapter.Client, userID uuid.UUID, sessionID uuid.UUID) func() {
	if h == nil || client == nil || h.accessSessionValidator == nil || userID == uuid.Nil || sessionID == uuid.Nil {
		return func() {}
	}

	stop := make(chan struct{})
	var once sync.Once

	go func() {
		ticker := time.NewTicker(wsAccessSessionRefreshInterval)
		defer ticker.Stop()

		for {
			select {
			case <-ticker.C:
				checkCtx, cancel := context.WithTimeout(context.Background(), wsAccessSessionRefreshTimeout)
				active, ok := h.resolveAccessSessionState(checkCtx, userID, sessionID)
				cancel()
				if ok && !active {
					client.Close()
					return
				}
			case <-stop:
				return
			}
		}
	}()

	return func() {
		once.Do(func() {
			close(stop)
		})
	}
}

func wsUpgrader(allowedOrigins []string) *websocket.Upgrader {
	allowAll := len(allowedOrigins) == 1 && allowedOrigins[0] == "*"
	return &websocket.Upgrader{
		CheckOrigin: func(r *http.Request) bool {
			origin := r.Header.Get("Origin")
			if origin == "" {
				return true
			}
			return originAllowed(origin, r.Host, allowedOrigins, allowAll)
		},
	}
}

func (h *ProjectHandler) emitEvent(projectID, boardID, entityID, actorID uuid.UUID, eventType string, data map[string]interface{}) {
	if h.wsHub == nil {
		return
	}
	event := wsadapter.NewEvent(eventType, uuidToString(projectID), uuidToString(boardID), uuidToString(entityID), uuidToString(actorID), data)
	if projectID != uuid.Nil {
		h.wsHub.BroadcastJSON(wsadapter.ProjectRoom(projectID.String()), event)
	}
	if boardID != uuid.Nil {
		h.wsHub.BroadcastJSON(wsadapter.BoardRoom(boardID.String()), event)
	}
}

func (h *ProjectHandler) BroadcastModerationUpdate(event moderation.AppliedEvent) {
	if h == nil || h.wsHub == nil || strings.TrimSpace(event.EventType) == "" {
		return
	}
	actorID := h.moderationEventActorID(event)
	encoded := wsadapter.NewModerationEvent(event.EventType, event.ProjectID, event.BoardID, event.EntityID, actorID)
	if event.ProjectID != uuid.Nil {
		h.wsHub.BroadcastJSON(wsadapter.ProjectRoom(event.ProjectID.String()), encoded)
	}
	if event.BoardID != uuid.Nil {
		h.wsHub.BroadcastJSON(wsadapter.BoardRoom(event.BoardID.String()), encoded)
	}
}

func (h *ProjectHandler) emitUserEvent(targetUserID, projectID, boardID, entityID, actorID uuid.UUID, eventType string, data map[string]interface{}) {
	if h.wsHub == nil || targetUserID == uuid.Nil {
		return
	}
	event := wsadapter.NewEvent(eventType, uuidToString(projectID), uuidToString(boardID), uuidToString(entityID), uuidToString(actorID), data)
	h.wsHub.BroadcastJSON(wsadapter.UserRoom(targetUserID.String()), event)
}

func uuidToString(id uuid.UUID) string {
	if id == uuid.Nil {
		return ""
	}
	return id.String()
}

func (h *ProjectHandler) ensureScopedChatLink(ctx context.Context, projectID, userID uuid.UUID, boardID, taskID *uuid.UUID) error {
	switch {
	case taskID != nil:
		if boardID == nil {
			return domain.ErrInvalidInput
		}
		_, err := h.autoChats.EnsureTaskChat(ctx, projectID, *boardID, *taskID, userID)
		return err
	case boardID != nil:
		_, err := h.autoChats.EnsureBoardChat(ctx, projectID, *boardID, userID)
		return err
	default:
		_, err := h.autoChats.EnsureProjectChat(ctx, projectID, userID)
		return err
	}
}

func hasScopedChatLink(links []*domain.ChatLink, boardID, taskID *uuid.UUID) bool {
	switch {
	case taskID != nil:
		return scopedChatLinkExists(links, domain.ChatTypeTask, boardID, taskID)
	case boardID != nil:
		return scopedChatLinkExists(links, domain.ChatTypeKanban, boardID, nil)
	default:
		return scopedChatLinkExists(links, domain.ChatTypeProject, nil, nil)
	}
}

func scopedChatLinkExists(links []*domain.ChatLink, chatType domain.ChatType, boardID, taskID *uuid.UUID) bool {
	for _, link := range links {
		if link == nil || link.ChatType != chatType {
			continue
		}
		switch chatType {
		case domain.ChatTypeProject:
			if link.BoardID == nil && link.TaskID == nil {
				return true
			}
		case domain.ChatTypeKanban:
			if boardID != nil && link.BoardID != nil && *link.BoardID == *boardID && link.TaskID == nil {
				return true
			}
		case domain.ChatTypeTask:
			if boardID != nil && taskID != nil && link.BoardID != nil && link.TaskID != nil && *link.BoardID == *boardID && *link.TaskID == *taskID {
				return true
			}
		}
	}
	return false
}
