package http

import (
	"net/http"
	"net/url"
	"strings"
	"time"

	"github.com/go-chi/chi/v5"
	"github.com/google/uuid"
	"project-service-main/internal/domain"
)

type listUserChatInterlocutorsResponse struct {
	Items []userChatParticipantResponse `json:"items"`
}

type sharedProjectResponse struct {
	ProjectID        string   `json:"project_id"`
	Title            string   `json:"title"`
	ParentProjectIDs []string `json:"parent_project_ids,omitempty"`
	IsNested         bool     `json:"is_nested,omitempty"`
}

type userChatParticipantResponse struct {
	ChatID         string                  `json:"chat_id,omitempty"`
	UserID         string                  `json:"user_id"`
	DisplayName    string                  `json:"display_name"`
	AvatarURL      string                  `json:"avatar_url,omitempty"`
	Email          string                  `json:"email,omitempty"`
	SharedProjects []sharedProjectResponse `json:"shared_projects,omitempty"`
}

type openDirectUserChatRequest struct {
	UserID string `json:"user_id"`
}

type openGlobalUserChatRequest struct {
	UserID       string `json:"user_id,omitempty"`
	TargetUserID string `json:"target_user_id,omitempty"`
}

type directUserChatResponse struct {
	Token       string                      `json:"token"`
	ExpiresAt   time.Time                   `json:"expires_at"`
	ChatID      string                      `json:"chat_id"`
	ChatType    string                      `json:"chat_type"`
	ProjectID   string                      `json:"project_id,omitempty"`
	Participant userChatParticipantResponse `json:"participant"`
}

type userChatInviteResponse struct {
	ProjectID   string `json:"project_id,omitempty"`
	UserID      string `json:"user_id"`
	DisplayName string `json:"display_name"`
	AvatarURL   string `json:"avatar_url,omitempty"`
	InviteLink  string `json:"invite_link"`
	QRPayload   string `json:"qr_payload"`
}

type listRecentGlobalUserChatsResponse struct {
	Items []recentGlobalUserChatResponse `json:"items"`
}

type recentGlobalUserChatResponse struct {
	ChatID         string    `json:"chat_id"`
	UserID         string    `json:"user_id"`
	DisplayName    string    `json:"display_name"`
	AvatarURL      string    `json:"avatar_url,omitempty"`
	Email          string    `json:"email,omitempty"`
	LastActivityAt time.Time `json:"last_activity_at"`
}

// ListGlobalUserChatPeople godoc
// @Summary Search people for site-wide direct chats
// @Description Returns users across the whole site for starting a direct chat
// @Tags chats
// @Accept json
// @Produce json
// @Param query query string false "Search query"
// @Param limit query int false "Maximum number of results"
// @Success 200 {object} listUserChatInterlocutorsResponse
// @Failure 400 {object} errorResponse
// @Failure 401 {object} errorResponse
// @Failure 500 {object} errorResponse
// @Router /chats/user/people [get]
func (h *ProjectHandler) ListGlobalUserChatPeople(w http.ResponseWriter, r *http.Request) {
	viewerID, err := parseUserIDRequest(r, "")
	if err != nil {
		writeUserIDError(w, err)
		return
	}
	if h == nil || h.globalUserChats == nil {
		writeError(w, http.StatusInternalServerError, domain.ErrInternal.Error())
		return
	}

	items, err := h.globalUserChats.SearchUsers(
		r.Context(),
		viewerID,
		strings.TrimSpace(r.URL.Query().Get("query")),
		parseBoundedIntQuery(r, "limit", 20, 1, 100),
	)
	if err != nil {
		status, message := mapError(err)
		writeError(w, status, message)
		return
	}

	resp := listUserChatInterlocutorsResponse{
		Items: make([]userChatParticipantResponse, 0, len(items)),
	}
	for _, item := range items {
		resp.Items = append(resp.Items, toUserChatParticipantResponse(item))
	}
	writeJSON(w, http.StatusOK, resp)
}

// GetGlobalUserChatPerson godoc
// @Summary Get site-wide chat person detail
// @Description Returns detailed user profile for site-wide direct chats, including shared projects and nested shared projects
// @Tags chats
// @Accept json
// @Produce json
// @Param userID path string true "User ID"
// @Success 200 {object} userChatParticipantResponse
// @Failure 400 {object} errorResponse
// @Failure 401 {object} errorResponse
// @Failure 404 {object} errorResponse
// @Failure 500 {object} errorResponse
// @Router /chats/user/people/{userID} [get]
func (h *ProjectHandler) GetGlobalUserChatPerson(w http.ResponseWriter, r *http.Request) {
	viewerID, err := parseUserIDRequest(r, "")
	if err != nil {
		writeUserIDError(w, err)
		return
	}
	if h == nil || h.globalUserChats == nil {
		writeError(w, http.StatusInternalServerError, domain.ErrInternal.Error())
		return
	}

	participantID, err := parseUUIDParam(chi.URLParam(r, "userID"))
	if err != nil {
		writeError(w, http.StatusBadRequest, domain.ErrInvalidUserID.Error())
		return
	}

	participant, err := h.globalUserChats.GetParticipant(r.Context(), viewerID, participantID)
	if err != nil {
		status, message := mapError(err)
		writeError(w, status, message)
		return
	}
	writeJSON(w, http.StatusOK, toUserChatParticipantResponse(*participant))
}

// ListRecentGlobalUserChats godoc
// @Summary List recent site-wide direct chats
// @Description Returns existing global DM interlocutors for the current user ordered by recent activity
// @Tags chats
// @Accept json
// @Produce json
// @Success 200 {object} listRecentGlobalUserChatsResponse
// @Failure 400 {object} errorResponse
// @Failure 401 {object} errorResponse
// @Failure 500 {object} errorResponse
// @Router /chats/user/recent [get]
func (h *ProjectHandler) ListRecentGlobalUserChats(w http.ResponseWriter, r *http.Request) {
	viewerID, err := parseUserIDRequest(r, "")
	if err != nil {
		writeUserIDError(w, err)
		return
	}
	if h == nil || h.globalUserChats == nil {
		writeError(w, http.StatusInternalServerError, domain.ErrInternal.Error())
		return
	}

	items, err := h.globalUserChats.ListRecentChats(r.Context(), viewerID)
	if err != nil {
		status, message := mapError(err)
		writeError(w, status, message)
		return
	}

	resp := listRecentGlobalUserChatsResponse{
		Items: make([]recentGlobalUserChatResponse, 0, len(items)),
	}
	for _, item := range items {
		resp.Items = append(resp.Items, toRecentGlobalUserChatResponse(item))
	}
	writeJSON(w, http.StatusOK, resp)
}

// OpenGlobalDirectUserChat godoc
// @Summary Open site-wide direct user chat
// @Description Creates or reuses a site-wide direct chat with the selected user and returns a chat token
// @Tags chats
// @Accept json
// @Produce json
// @Param request body openGlobalUserChatRequest true "Direct user chat request"
// @Success 200 {object} directUserChatResponse
// @Failure 400 {object} errorResponse
// @Failure 401 {object} errorResponse
// @Failure 404 {object} errorResponse
// @Failure 500 {object} errorResponse
// @Router /chats/user [post]
func (h *ProjectHandler) OpenGlobalDirectUserChat(w http.ResponseWriter, r *http.Request) {
	viewerID, err := parseUserIDRequest(r, "")
	if err != nil {
		writeUserIDError(w, err)
		return
	}
	if h == nil || h.globalUserChats == nil || h.wsTokens == nil {
		writeError(w, http.StatusInternalServerError, domain.ErrInternal.Error())
		return
	}

	var req openGlobalUserChatRequest
	if err := decodeJSON(w, r, &req); err != nil {
		writeError(w, http.StatusBadRequest, domain.ErrInvalidJSON.Error())
		return
	}
	targetUserID, err := parseGlobalUserChatTargetUserID(req)
	if err != nil {
		writeError(w, http.StatusBadRequest, domain.ErrInvalidUserID.Error())
		return
	}

	chat, err := h.globalUserChats.EnsureDirectChat(r.Context(), viewerID, targetUserID)
	if err != nil {
		status, message := mapError(err)
		writeError(w, status, message)
		return
	}
	h.writeGlobalDirectUserChatResponse(w, r, viewerID, chat)
}

// GetGlobalUserChatSelfInvite godoc
// @Summary Get site-wide direct-chat self invite
// @Description Returns a link and QR payload that can be used to open a direct chat with the current user across the whole site
// @Tags chats
// @Accept json
// @Produce json
// @Success 200 {object} userChatInviteResponse
// @Failure 400 {object} errorResponse
// @Failure 401 {object} errorResponse
// @Failure 404 {object} errorResponse
// @Failure 500 {object} errorResponse
// @Router /chats/user/self-invite [get]
func (h *ProjectHandler) GetGlobalUserChatSelfInvite(w http.ResponseWriter, r *http.Request) {
	viewerID, err := parseUserIDRequest(r, "")
	if err != nil {
		writeUserIDError(w, err)
		return
	}
	if h == nil || h.globalUserChats == nil {
		writeError(w, http.StatusInternalServerError, domain.ErrInternal.Error())
		return
	}

	participant, err := h.globalUserChats.GetParticipant(r.Context(), viewerID, viewerID)
	if err != nil {
		status, message := mapError(err)
		writeError(w, status, message)
		return
	}
	inviteLink := buildGlobalUserChatInviteLink(h.userChatInviteBaseURL, viewerID)
	writeJSON(w, http.StatusOK, userChatInviteResponse{
		UserID:      participant.UserID.String(),
		DisplayName: participant.DisplayName,
		AvatarURL:   participant.AvatarURL,
		InviteLink:  inviteLink,
		QRPayload:   inviteLink,
	})
}

// ResolveGlobalUserChatInvite godoc
// @Summary Resolve site-wide direct-chat invite
// @Description Creates or reuses a site-wide direct chat from invite payload and returns a chat token
// @Tags chats
// @Accept json
// @Produce json
// @Param request body openGlobalUserChatRequest true "Invite resolve request"
// @Success 200 {object} directUserChatResponse
// @Failure 400 {object} errorResponse
// @Failure 401 {object} errorResponse
// @Failure 404 {object} errorResponse
// @Failure 500 {object} errorResponse
// @Router /chats/user/invitations/resolve [post]
func (h *ProjectHandler) ResolveGlobalUserChatInvite(w http.ResponseWriter, r *http.Request) {
	viewerID, err := parseUserIDRequest(r, "")
	if err != nil {
		writeUserIDError(w, err)
		return
	}
	if h == nil || h.globalUserChats == nil || h.wsTokens == nil {
		writeError(w, http.StatusInternalServerError, domain.ErrInternal.Error())
		return
	}

	var req openGlobalUserChatRequest
	if err := decodeJSON(w, r, &req); err != nil {
		writeError(w, http.StatusBadRequest, domain.ErrInvalidJSON.Error())
		return
	}
	targetUserID, err := parseGlobalUserChatTargetUserID(req)
	if err != nil {
		writeError(w, http.StatusBadRequest, domain.ErrInvalidUserID.Error())
		return
	}

	chat, err := h.globalUserChats.EnsureDirectChat(r.Context(), viewerID, targetUserID)
	if err != nil {
		status, message := mapError(err)
		writeError(w, status, message)
		return
	}
	h.writeGlobalDirectUserChatResponse(w, r, viewerID, chat)
}

// ListUserChatInterlocutors godoc
// @Summary List project direct-chat candidates
// @Description Returns project participants available for direct user chats
// @Tags chats
// @Accept json
// @Produce json
// @Param id path string true "Project ID"
// @Param query query string false "Search query"
// @Param limit query int false "Maximum number of results"
// @Success 200 {object} listUserChatInterlocutorsResponse
// @Failure 400 {object} errorResponse
// @Failure 403 {object} errorResponse
// @Failure 404 {object} errorResponse
// @Failure 500 {object} errorResponse
// @Router /projects/{id}/user-chats/interlocutors [get]
// ListUserChatInterlocutors returns project participants available for direct chats.
func (h *ProjectHandler) ListUserChatInterlocutors(w http.ResponseWriter, r *http.Request) {
	projectID, err := parseUUIDParam(chi.URLParam(r, "id"))
	if err != nil {
		writeError(w, http.StatusBadRequest, domain.ErrInvalidProjectID.Error())
		return
	}
	viewerID, err := parseUserIDRequest(r, "")
	if err != nil {
		writeUserIDError(w, err)
		return
	}
	if h == nil || h.userChats == nil {
		writeError(w, http.StatusInternalServerError, domain.ErrInternal.Error())
		return
	}

	items, err := h.userChats.SearchProjectParticipants(
		r.Context(),
		projectID,
		viewerID,
		strings.TrimSpace(r.URL.Query().Get("query")),
		parseBoundedIntQuery(r, "limit", 20, 1, 100),
	)
	if err != nil {
		status, message := mapError(err)
		writeError(w, status, message)
		return
	}

	resp := listUserChatInterlocutorsResponse{
		Items: make([]userChatParticipantResponse, 0, len(items)),
	}
	for _, item := range items {
		resp.Items = append(resp.Items, toUserChatParticipantResponse(item))
	}
	writeJSON(w, http.StatusOK, resp)
}

// ListProjectUsers godoc
// @Summary List project users
// @Description Returns project users with direct-chat metadata and shared projects/subprojects relative to the viewer
// @Tags projects
// @Accept json
// @Produce json
// @Param id path string true "Project ID"
// @Param query query string false "Search query"
// @Param limit query int false "Maximum number of results"
// @Success 200 {object} listUserChatInterlocutorsResponse
// @Failure 400 {object} errorResponse
// @Failure 403 {object} errorResponse
// @Failure 404 {object} errorResponse
// @Failure 500 {object} errorResponse
// @Router /projects/{id}/users [get]
func (h *ProjectHandler) ListProjectUsers(w http.ResponseWriter, r *http.Request) {
	projectID, err := parseUUIDParam(chi.URLParam(r, "id"))
	if err != nil {
		writeError(w, http.StatusBadRequest, domain.ErrInvalidProjectID.Error())
		return
	}
	viewerID, err := parseUserIDRequest(r, "")
	if err != nil {
		writeUserIDError(w, err)
		return
	}
	if h == nil || h.userChats == nil {
		writeError(w, http.StatusInternalServerError, domain.ErrInternal.Error())
		return
	}

	items, err := h.userChats.ListProjectUsers(
		r.Context(),
		projectID,
		viewerID,
		strings.TrimSpace(r.URL.Query().Get("query")),
		parseBoundedIntQuery(r, "limit", 20, 1, 100),
	)
	if err != nil {
		status, message := mapError(err)
		writeError(w, status, message)
		return
	}

	resp := listUserChatInterlocutorsResponse{
		Items: make([]userChatParticipantResponse, 0, len(items)),
	}
	for _, item := range items {
		resp.Items = append(resp.Items, toUserChatParticipantResponse(item))
	}
	writeJSON(w, http.StatusOK, resp)
}

// GetProjectUser godoc
// @Summary Get project user detail
// @Description Returns detailed project user profile with direct-chat metadata and shared projects/subprojects relative to the viewer
// @Tags projects
// @Accept json
// @Produce json
// @Param id path string true "Project ID"
// @Param userID path string true "User ID"
// @Success 200 {object} userChatParticipantResponse
// @Failure 400 {object} errorResponse
// @Failure 403 {object} errorResponse
// @Failure 404 {object} errorResponse
// @Failure 500 {object} errorResponse
// @Router /projects/{id}/users/{userID} [get]
func (h *ProjectHandler) GetProjectUser(w http.ResponseWriter, r *http.Request) {
	projectID, err := parseUUIDParam(chi.URLParam(r, "id"))
	if err != nil {
		writeError(w, http.StatusBadRequest, domain.ErrInvalidProjectID.Error())
		return
	}
	viewerID, err := parseUserIDRequest(r, "")
	if err != nil {
		writeUserIDError(w, err)
		return
	}
	if h == nil || h.userChats == nil {
		writeError(w, http.StatusInternalServerError, domain.ErrInternal.Error())
		return
	}

	participantID, err := parseUUIDParam(chi.URLParam(r, "userID"))
	if err != nil {
		writeError(w, http.StatusBadRequest, domain.ErrInvalidUserID.Error())
		return
	}

	participant, err := h.userChats.GetProjectParticipant(r.Context(), projectID, viewerID, participantID)
	if err != nil {
		status, message := mapError(err)
		writeError(w, status, message)
		return
	}
	writeJSON(w, http.StatusOK, toUserChatParticipantResponse(*participant))
}

// OpenDirectUserChat godoc
// @Summary Open project direct user chat
// @Description Creates or reuses a project-scoped direct chat with the selected participant and returns a chat token
// @Tags chats
// @Accept json
// @Produce json
// @Param id path string true "Project ID"
// @Param request body openDirectUserChatRequest true "Direct user chat request"
// @Success 200 {object} directUserChatResponse
// @Failure 400 {object} errorResponse
// @Failure 403 {object} errorResponse
// @Failure 404 {object} errorResponse
// @Failure 500 {object} errorResponse
// @Router /projects/{id}/user-chats/direct [post]
// OpenDirectUserChat creates or reuses a project-scoped direct user chat and returns a chat token.
func (h *ProjectHandler) OpenDirectUserChat(w http.ResponseWriter, r *http.Request) {
	projectID, err := parseUUIDParam(chi.URLParam(r, "id"))
	if err != nil {
		writeError(w, http.StatusBadRequest, domain.ErrInvalidProjectID.Error())
		return
	}
	viewerID, err := parseUserIDRequest(r, "")
	if err != nil {
		writeUserIDError(w, err)
		return
	}
	if h == nil || h.userChats == nil || h.wsTokens == nil {
		writeError(w, http.StatusInternalServerError, domain.ErrInternal.Error())
		return
	}

	var req openDirectUserChatRequest
	if err := decodeJSON(w, r, &req); err != nil {
		writeError(w, http.StatusBadRequest, domain.ErrInvalidJSON.Error())
		return
	}
	targetUserID, err := parseRequiredUserUUID(req.UserID)
	if err != nil {
		writeError(w, http.StatusBadRequest, domain.ErrInvalidUserID.Error())
		return
	}

	chat, err := h.userChats.EnsureDirectChat(r.Context(), projectID, viewerID, targetUserID)
	if err != nil {
		status, message := mapError(err)
		writeError(w, status, message)
		return
	}
	h.writeDirectUserChatResponse(w, r, viewerID, chat)
}

// GetUserChatSelfInvite godoc
// @Summary Get project direct-chat self invite
// @Description Returns a link and QR payload that can be used to open a direct chat with the current project participant
// @Tags chats
// @Accept json
// @Produce json
// @Param id path string true "Project ID"
// @Success 200 {object} userChatInviteResponse
// @Failure 400 {object} errorResponse
// @Failure 403 {object} errorResponse
// @Failure 404 {object} errorResponse
// @Failure 500 {object} errorResponse
// @Router /projects/{id}/user-chats/self-invite [get]
// GetUserChatSelfInvite returns a project-scoped self-invite link and QR payload for direct chats.
func (h *ProjectHandler) GetUserChatSelfInvite(w http.ResponseWriter, r *http.Request) {
	projectID, err := parseUUIDParam(chi.URLParam(r, "id"))
	if err != nil {
		writeError(w, http.StatusBadRequest, domain.ErrInvalidProjectID.Error())
		return
	}
	viewerID, err := parseUserIDRequest(r, "")
	if err != nil {
		writeUserIDError(w, err)
		return
	}
	if h == nil || h.userChats == nil {
		writeError(w, http.StatusInternalServerError, domain.ErrInternal.Error())
		return
	}

	participant, err := h.userChats.GetProjectParticipant(r.Context(), projectID, viewerID, viewerID)
	if err != nil {
		status, message := mapError(err)
		writeError(w, status, message)
		return
	}
	inviteLink := buildProjectUserChatInviteLink(h.userChatInviteBaseURL, projectID, viewerID)
	writeJSON(w, http.StatusOK, userChatInviteResponse{
		ProjectID:   projectID.String(),
		UserID:      participant.UserID.String(),
		DisplayName: participant.DisplayName,
		AvatarURL:   participant.AvatarURL,
		InviteLink:  inviteLink,
		QRPayload:   inviteLink,
	})
}

// ResolveUserChatInvite godoc
// @Summary Resolve project direct-chat invite
// @Description Creates or reuses a project-scoped direct chat from invite payload and returns a chat token
// @Tags chats
// @Accept json
// @Produce json
// @Param id path string true "Project ID"
// @Param request body openDirectUserChatRequest true "Invite resolve request"
// @Success 200 {object} directUserChatResponse
// @Failure 400 {object} errorResponse
// @Failure 403 {object} errorResponse
// @Failure 404 {object} errorResponse
// @Failure 500 {object} errorResponse
// @Router /projects/{id}/user-chats/invitations/resolve [post]
// ResolveUserChatInvite resolves a project-scoped user chat invite and returns a chat token.
func (h *ProjectHandler) ResolveUserChatInvite(w http.ResponseWriter, r *http.Request) {
	projectID, err := parseUUIDParam(chi.URLParam(r, "id"))
	if err != nil {
		writeError(w, http.StatusBadRequest, domain.ErrInvalidProjectID.Error())
		return
	}
	viewerID, err := parseUserIDRequest(r, "")
	if err != nil {
		writeUserIDError(w, err)
		return
	}
	if h == nil || h.userChats == nil || h.wsTokens == nil {
		writeError(w, http.StatusInternalServerError, domain.ErrInternal.Error())
		return
	}

	var req openDirectUserChatRequest
	if err := decodeJSON(w, r, &req); err != nil {
		writeError(w, http.StatusBadRequest, domain.ErrInvalidJSON.Error())
		return
	}
	targetUserID, err := parseRequiredUserUUID(req.UserID)
	if err != nil {
		writeError(w, http.StatusBadRequest, domain.ErrInvalidUserID.Error())
		return
	}

	chat, err := h.userChats.EnsureDirectChat(r.Context(), projectID, viewerID, targetUserID)
	if err != nil {
		status, message := mapError(err)
		writeError(w, status, message)
		return
	}
	h.writeDirectUserChatResponse(w, r, viewerID, chat)
}

func (h *ProjectHandler) writeDirectUserChatResponse(w http.ResponseWriter, r *http.Request, viewerID uuid.UUID, chat *domain.DirectUserChat) {
	if h == nil || h.wsTokens == nil || chat == nil {
		writeError(w, http.StatusInternalServerError, domain.ErrInternal.Error())
		return
	}
	token, exp, err := h.wsTokens.IssueChatTokenWithSession(
		viewerID,
		requestAccessSessionID(r),
		chat.ProjectID,
		nil,
		nil,
		chat.ChatID,
		string(chat.ChatType),
		requestSafeMode(r),
		strings.TrimSpace(r.Header.Get("Origin")),
	)
	if err != nil {
		writeError(w, http.StatusInternalServerError, domain.ErrInternal.Error())
		return
	}
	writeJSON(w, http.StatusOK, directUserChatResponse{
		Token:       token,
		ExpiresAt:   exp,
		ChatID:      chat.ChatID,
		ChatType:    string(chat.ChatType),
		ProjectID:   chat.ProjectID.String(),
		Participant: toUserChatParticipantResponse(chat.Participant),
	})
}

func (h *ProjectHandler) writeGlobalDirectUserChatResponse(w http.ResponseWriter, r *http.Request, viewerID uuid.UUID, chat *domain.GlobalDirectUserChat) {
	if h == nil || h.wsTokens == nil || chat == nil {
		writeError(w, http.StatusInternalServerError, domain.ErrInternal.Error())
		return
	}
	token, exp, err := h.wsTokens.IssueChatTokenWithSession(
		viewerID,
		requestAccessSessionID(r),
		uuid.Nil,
		nil,
		nil,
		chat.ChatID,
		string(chat.ChatType),
		requestSafeMode(r),
		strings.TrimSpace(r.Header.Get("Origin")),
	)
	if err != nil {
		writeError(w, http.StatusInternalServerError, domain.ErrInternal.Error())
		return
	}
	writeJSON(w, http.StatusOK, directUserChatResponse{
		Token:       token,
		ExpiresAt:   exp,
		ChatID:      chat.ChatID,
		ChatType:    string(chat.ChatType),
		Participant: toUserChatParticipantResponse(chat.Participant),
	})
}

func toUserChatParticipantResponse(item domain.UserChatParticipant) userChatParticipantResponse {
	resp := userChatParticipantResponse{
		ChatID:      strings.TrimSpace(item.ChatID),
		UserID:      item.UserID.String(),
		DisplayName: strings.TrimSpace(item.DisplayName),
		AvatarURL:   strings.TrimSpace(item.AvatarURL),
		Email:       strings.TrimSpace(item.Email),
	}
	if len(item.SharedProjects) > 0 {
		resp.SharedProjects = make([]sharedProjectResponse, 0, len(item.SharedProjects))
		for _, sharedProject := range item.SharedProjects {
			resp.SharedProjects = append(resp.SharedProjects, toSharedProjectResponse(sharedProject))
		}
	}
	return resp
}

func toSharedProjectResponse(item domain.SharedProjectSummary) sharedProjectResponse {
	resp := sharedProjectResponse{
		ProjectID: item.ProjectID.String(),
		Title:     strings.TrimSpace(item.Title),
		IsNested:  item.IsNested,
	}
	if len(item.ParentProjectIDs) > 0 {
		resp.ParentProjectIDs = make([]string, 0, len(item.ParentProjectIDs))
		for _, parentProjectID := range item.ParentProjectIDs {
			if parentProjectID == uuid.Nil {
				continue
			}
			resp.ParentProjectIDs = append(resp.ParentProjectIDs, parentProjectID.String())
		}
	}
	return resp
}

func toRecentGlobalUserChatResponse(item domain.RecentGlobalUserChat) recentGlobalUserChatResponse {
	return recentGlobalUserChatResponse{
		ChatID:         strings.TrimSpace(item.ChatID),
		UserID:         item.UserID.String(),
		DisplayName:    strings.TrimSpace(item.DisplayName),
		AvatarURL:      strings.TrimSpace(item.AvatarURL),
		Email:          strings.TrimSpace(item.Email),
		LastActivityAt: item.LastActivityAt,
	}
}

func parseRequiredUserUUID(raw string) (uuid.UUID, error) {
	trimmed := strings.TrimSpace(raw)
	if trimmed == "" {
		return uuid.Nil, domain.ErrInvalidUserID
	}
	id, err := uuid.Parse(trimmed)
	if err != nil {
		return uuid.Nil, domain.ErrInvalidUserID
	}
	return id, nil
}

func parseGlobalUserChatTargetUserID(req openGlobalUserChatRequest) (uuid.UUID, error) {
	if strings.TrimSpace(req.TargetUserID) != "" {
		return parseRequiredUserUUID(req.TargetUserID)
	}
	return parseRequiredUserUUID(req.UserID)
}

func buildProjectUserChatInviteLink(baseURL string, projectID, userID uuid.UUID) string {
	base := strings.TrimSpace(baseURL)
	if base == "" {
		base = "/friends/invite"
	}
	parsed, err := url.Parse(base)
	if err != nil || parsed == nil {
		return "/friends/invite"
	}
	query := parsed.Query()
	query.Set("source", "project_chat")
	if projectID != uuid.Nil {
		query.Set("project_id", projectID.String())
	}
	if userID != uuid.Nil {
		query.Set("user_id", userID.String())
	}
	parsed.RawQuery = query.Encode()
	return parsed.String()
}

func buildGlobalUserChatInviteLink(baseURL string, userID uuid.UUID) string {
	base := strings.TrimSpace(baseURL)
	if base == "" {
		base = "/friends/invite"
	}
	parsed, err := url.Parse(base)
	if err != nil || parsed == nil {
		return "/friends/invite"
	}
	query := parsed.Query()
	query.Set("source", "chat")
	if userID != uuid.Nil {
		query.Set("user_id", userID.String())
	}
	parsed.RawQuery = query.Encode()
	return parsed.String()
}
