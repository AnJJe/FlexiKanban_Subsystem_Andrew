package http

import (
	"context"
	"encoding/json"
	"errors"
	"net/http"
	"strings"
	"sync"
	"time"

	projectservice "github.com/flexi-kanban/chat-service/internal/adapters/projectservice"
	wsadapter "github.com/flexi-kanban/chat-service/internal/adapters/websocket"
	"github.com/flexi-kanban/chat-service/internal/domain"
	"github.com/gorilla/websocket"
)

// wsMessageRequest - пейлоад сообщения из вебсокета.
type wsMessageRequest struct {
	// Content - текст сообщения.
	Content string `json:"content"`
	// Status - статус сообщения.
	Status string `json:"status,omitempty"`
	// Attributes - дополнительные данные.
	Attributes map[string]string `json:"attributes,omitempty"`
}

// handleChatWS - обработчик вебсокет-чата.
// @Summary Chat websocket
// @Description Upgrade to websocket for chat messages
// @Tags chats
// @Param chatType path string true "Chat type" Enums(task,kanban,project,user)
// @Param chatID path string true "Chat identifier"
// @Param token query string true "Chat access token"
// @Success 101 {string} string "Switching Protocols"
// @Failure 401 {object} errorResponse
// @Failure 403 {object} errorResponse
// @Router /chats/{chatType}/{chatID}/ws [get]
func (s *Server) handleChatWS(w http.ResponseWriter, r *http.Request) {
	// Проверяем параметры пути.
	chatType, chatID, err := parseChatPath(r)
	if err != nil {
		httpError(w, http.StatusBadRequest, err.Error())
		return
	}
	// Проверяем наличие хаба.
	if s.wsHub == nil {
		httpError(w, http.StatusInternalServerError, "websocket hub unavailable")
		return
	}
	// Валидируем токен.
	claims, status, err := s.validateChatToken(r, chatType, chatID)
	if err != nil {
		httpError(w, status, err.Error())
		return
	}
	if claims == nil || claims.UserID == "" {
		httpError(w, http.StatusUnauthorized, "invalid token")
		return
	}
	rawToken := extractChatToken(r)
	origin := strings.TrimSpace(r.Header.Get("Origin"))

	// Апгрейд до вебсокета.
	upgrader := wsUpgrader(s.cfg.AllowedOrigins)
	conn, err := upgrader.Upgrade(w, r, nil)
	if err != nil {
		return
	}
	// Регистрируем клиента.
	client := wsadapter.NewClient(conn)
	client.ConfigureLimits(int64(s.wsMaxMessageBytes), s.wsRateLimit, s.wsRateWindow)
	client.SetViewerSafeMode(claims.SafeMode)
	room := wsadapter.ChatRoom(chatID)
	if s != nil && s.metrics != nil {
		s.metrics.IncWebsocketConnection(string(chatType))
	}
	s.wsHub.Join(room, client)
	s.wsHub.SetRoomInfo(room, wsadapter.RoomInfo{
		ChatID:   chatID,
		ChatType: string(chatType),
	})
	stopRefresh := s.startViewerSafeModeRefresh(client, chatType, chatID, rawToken, origin)

	// Запускаем горутины для чтения и записи.
	go client.WritePump()
	go client.ReadPump(func(raw []byte) {
		s.handleWSMessage(client, chatType, chatID, claims, raw)
	}, func() {
		stopRefresh()
		if s != nil && s.metrics != nil {
			s.metrics.DecWebsocketConnection(string(chatType))
		}
		s.wsHub.Leave(room, client)
	})
}

// handleWSMessage - обработка входящего сообщения вебсокета.
func (s *Server) handleWSMessage(client *wsadapter.Client, chatType domain.ChatType, chatID string, claims *projectservice.TokenClaims, raw []byte) {
	if client == nil || claims == nil {
		return
	}
	// Проверяем лимит.
	if !client.Allow() {
		if s != nil && s.metrics != nil {
			s.metrics.ObserveWSMessage(string(chatType), "rate_limited")
		}
		sendWSError(client, "rate limit exceeded")
		client.Close()
		return
	}
	// Разбираем пейлоад.
	var req wsMessageRequest
	if err := json.Unmarshal(raw, &req); err != nil {
		if s != nil && s.metrics != nil {
			s.metrics.ObserveWSMessage(string(chatType), "invalid_payload")
		}
		sendWSError(client, "invalid payload")
		return
	}
	content := strings.TrimSpace(req.Content)
	if content == "" {
		if s != nil && s.metrics != nil {
			s.metrics.ObserveWSMessage(string(chatType), "empty_content")
		}
		sendWSError(client, "content is required")
		return
	}
	// Собираем доменное сообщение.
	msg := domain.Message{
		ChatID:     chatID,
		ChatType:   chatType,
		Sender:     domain.MessageSender{},
		Content:    content,
		Status:     strings.TrimSpace(req.Status),
		Attributes: req.Attributes,
	}
	applySenderDefaults(&msg, claims)
	created, err := s.usecase.PostMessage(context.Background(), msg)
	if err != nil {
		if s != nil && s.metrics != nil {
			s.metrics.ObserveWSMessage(string(chatType), "post_error")
		}
		sendWSError(client, err.Error())
		return
	}
	if s != nil && s.metrics != nil {
		s.metrics.ObserveWSMessage(string(chatType), "accepted")
	}
	s.broadcastMessage(*created)
	s.scheduleSafeModeModerationBroadcast(*created, claims)
}

// broadcastMessage - рассылка сообщения по вебсокетам.
func (s *Server) broadcastMessage(msg domain.Message) {
	if s == nil || s.wsHub == nil {
		return
	}
	decorated := s.decorateMessageForClient(msg)
	for _, client := range s.wsHub.Snapshot(wsadapter.ChatRoom(msg.ChatID)) {
		if !s.enqueueWSMessageEvent(client, decorated, false) {
			if s != nil && s.metrics != nil {
				s.metrics.ObserveWSEvent(string(msg.ChatType), "message.created", "dropped")
			}
			s.wsHub.Leave(wsadapter.ChatRoom(msg.ChatID), client)
			client.Close()
			continue
		}
		if s != nil && s.metrics != nil {
			s.metrics.ObserveWSEvent(string(msg.ChatType), "message.created", "sent")
		}
	}
}

// broadcastEditedMessage - рассылка обновленного сообщения по вебсокетам.
func (s *Server) broadcastEditedMessage(msg domain.Message) {
	if s == nil || s.wsHub == nil {
		return
	}
	decorated := s.decorateMessageForClient(msg)
	for _, client := range s.wsHub.Snapshot(wsadapter.ChatRoom(msg.ChatID)) {
		if !s.enqueueWSMessageEvent(client, decorated, true) {
			if s != nil && s.metrics != nil {
				s.metrics.ObserveWSEvent(string(msg.ChatType), "message.edited", "dropped")
			}
			s.wsHub.Leave(wsadapter.ChatRoom(msg.ChatID), client)
			client.Close()
			continue
		}
		if s != nil && s.metrics != nil {
			s.metrics.ObserveWSEvent(string(msg.ChatType), "message.edited", "sent")
		}
	}
}

func (s *Server) enqueueWSMessageEvent(client *wsadapter.Client, msg domain.Message, edited bool) bool {
	if client == nil {
		return false
	}
	viewerMessage := messageForViewer(msg, client.ViewerSafeMode())
	var event wsadapter.Event
	if edited {
		event = wsadapter.NewEditedMessageEvent(viewerMessage)
	} else {
		event = wsadapter.NewMessageEvent(viewerMessage)
	}
	encoded, err := json.Marshal(event)
	if err != nil {
		return false
	}
	return client.Enqueue(encoded)
}

// sendWSError - отправляет ошибку клиенту по вебсокету.
func sendWSError(client *wsadapter.Client, message string) {
	if client == nil {
		return
	}
	encoded, err := json.Marshal(wsadapter.NewErrorEvent(message))
	if err != nil {
		return
	}
	client.Enqueue(encoded)
}

func (s *Server) scheduleSafeModeModerationBroadcast(msg domain.Message, claims *projectservice.TokenClaims) {
	if s == nil || claims == nil || !claims.SafeMode {
		return
	}
	if strings.TrimSpace(msg.Content) == "" || messageIsModerated(msg) {
		return
	}

	go func() {
		moderated, _, err := s.waitForSingleMessageModeration(context.Background(), msg)
		if err != nil || !messageIsModerated(moderated) {
			return
		}
		s.broadcastEditedMessage(moderated)
	}()
}

func (s *Server) startViewerSafeModeRefresh(client *wsadapter.Client, chatType domain.ChatType, chatID, token, origin string) func() {
	if s == nil || client == nil || s.validator == nil || s.wsSafeModeRefreshInterval <= 0 || strings.TrimSpace(token) == "" {
		return func() {}
	}

	stop := make(chan struct{})
	var once sync.Once

	go func() {
		ticker := time.NewTicker(s.wsSafeModeRefreshInterval)
		defer ticker.Stop()

		for {
			select {
			case <-ticker.C:
				s.refreshViewerSafeMode(client, chatType, chatID, token, origin)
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

func (s *Server) refreshViewerSafeMode(client *wsadapter.Client, chatType domain.ChatType, chatID, token, origin string) {
	if s == nil || client == nil || s.validator == nil {
		return
	}

	claims, err := s.validator.ValidateChatToken(context.Background(), token, origin)
	if err != nil {
		if errors.Is(err, projectservice.ErrUnauthorized) || errors.Is(err, projectservice.ErrForbidden) {
			if s.metrics != nil {
				s.metrics.ObserveSafeModeRefresh(string(chatType), "token_revoked")
			}
			client.Close()
			return
		}
		if s.metrics != nil {
			s.metrics.ObserveSafeModeRefresh(string(chatType), "validator_error")
		}
		return
	}
	if claims == nil || strings.TrimSpace(claims.ChatID) != chatID || !strings.EqualFold(strings.TrimSpace(claims.ChatType), string(chatType)) {
		if s.metrics != nil {
			s.metrics.ObserveSafeModeRefresh(string(chatType), "invalid_claims")
		}
		return
	}

	previous := client.ViewerSafeMode()
	client.SetViewerSafeMode(claims.SafeMode)
	if previous == claims.SafeMode {
		if s.metrics != nil {
			s.metrics.ObserveSafeModeRefresh(string(chatType), "unchanged")
		}
		return
	}

	if !enqueueSafeModeUpdated(client, claims.SafeMode) {
		if s.metrics != nil {
			s.metrics.ObserveSafeModeRefresh(string(chatType), "notify_dropped")
		}
		return
	}
	if s.metrics != nil {
		s.metrics.ObserveSafeModeRefresh(string(chatType), "changed")
		s.metrics.ObserveWSEvent(string(chatType), "viewer.safe_mode.updated", "sent")
	}
}

func enqueueSafeModeUpdated(client *wsadapter.Client, safeMode bool) bool {
	if client == nil {
		return false
	}
	encoded, err := json.Marshal(wsadapter.NewSafeModeUpdatedEvent(safeMode))
	if err != nil {
		return false
	}
	return client.Enqueue(encoded)
}

// wsUpgrader - настраивает апгрейдер с проверкой источника.
func wsUpgrader(allowedOrigins []string) websocket.Upgrader {
	origins := normalizeOrigins(allowedOrigins)
	allowAll := len(origins) == 1 && origins[0] == "*"
	return websocket.Upgrader{
		CheckOrigin: func(r *http.Request) bool {
			origin := r.Header.Get("Origin")
			if origin == "" {
				return true
			}
			return originAllowed(origin, r.Host, origins, allowAll)
		},
	}
}
