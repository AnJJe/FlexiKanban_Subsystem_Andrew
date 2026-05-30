package http

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	nethttp "net/http"
	"net/url"
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"sync"
	"time"

	chatmetrics "github.com/flexi-kanban/chat-service/internal/adapters/metrics"
	projectservice "github.com/flexi-kanban/chat-service/internal/adapters/projectservice"
	wsadapter "github.com/flexi-kanban/chat-service/internal/adapters/websocket"
	"github.com/flexi-kanban/chat-service/internal/domain"
	"github.com/go-chi/chi/v5"
	"github.com/go-chi/chi/v5/middleware"
	"github.com/rs/zerolog"
	httpSwagger "github.com/swaggo/http-swagger"
)

// SchemaInitializer - контракт для инициализации схемы хранилища.
type SchemaInitializer interface {
	// InitializeSchema - создание ключевого пространства и таблиц.
	InitializeSchema(ctx context.Context) error
}

// ChatService - контракт сервиса бизнес-логики для HTTP.
type ChatService interface {
	SchemaInitializer
	// CreateChat - создание чата.
	CreateChat(ctx context.Context, chat domain.Chat) (*domain.Chat, error)
	// GetChat - получение метаданных.
	GetChat(ctx context.Context, chatType domain.ChatType, chatID string) (*domain.Chat, error)
	// PostMessage - создание сообщения.
	PostMessage(ctx context.Context, msg domain.Message) (*domain.Message, error)
	// EditMessage - редактирование текста сообщения.
	EditMessage(ctx context.Context, chatType domain.ChatType, chatID string, messageID string, editorUserID string, content string) (*domain.Message, error)
	// ListMessages - список сообщений с пагинацией.
	ListMessages(ctx context.Context, chatType domain.ChatType, chatID string, limit int, pagingToken string) ([]domain.Message, string, error)
	// SearchUserInterlocutors - поиск собеседников по user-чатам.
	SearchUserInterlocutors(ctx context.Context, viewerUserID string, query string, limit int) ([]domain.UserInterlocutor, error)
}

// ProjectTokenValidator - проверка чат-токена, выданного сервисом проектов.
type ProjectTokenValidator interface {
	// ValidateChatToken - валидирует токен и возвращает данные.
	ValidateChatToken(ctx context.Context, token string, origin string) (*projectservice.TokenClaims, error)
}

// Config - настройки HTTP сервера.
type Config struct {
	// Address - адрес HTTP сервера.
	Address string
	// ReadTimeout - таймаут чтения.
	ReadTimeout time.Duration
	// WriteTimeout - таймаут записи.
	WriteTimeout time.Duration
	// ShutdownTimeout - таймаут останова.
	ShutdownTimeout time.Duration
	// AllowedOrigins - список разрешенных источников.
	AllowedOrigins []string
	// WSMaxMessageBytes - лимит размера сообщения вебсокета.
	WSMaxMessageBytes int
	// WSRateLimitPerSec - лимит сообщений вебсокета в секунду.
	WSRateLimitPerSec int
	// WSSafeModeRefreshInterval - период перепроверки safe-mode для активных websocket клиентов.
	WSSafeModeRefreshInterval time.Duration
	// ModerationWaitTimeout - ожидание данных модерации в safe-mode.
	ModerationWaitTimeout time.Duration
	// ModerationPollInterval - шаг опроса модерации.
	ModerationPollInterval time.Duration
	// AttachmentStorageDir - каталог хранения файлов вложений.
	AttachmentStorageDir string
	// AttachmentMaxFiles - максимум файлов в одном сообщении.
	AttachmentMaxFiles int
	// AttachmentMaxFileBytes - максимум размера одного файла.
	AttachmentMaxFileBytes int64
	// AttachmentMaxTotalBytes - максимум суммарного размера файлов в сообщении.
	AttachmentMaxTotalBytes int64
	// AttachmentMaxRequestBytes - максимум размера multipart запроса.
	AttachmentMaxRequestBytes int64
	// AttachmentRetention - срок хранения вложений.
	AttachmentRetention time.Duration
	// AttachmentMaxStorageBytes - общий лимит хранилища вложений.
	AttachmentMaxStorageBytes int64
	// AttachmentPruneInterval - интервал фоновой очистки.
	AttachmentPruneInterval time.Duration
	// ProjectServiceBaseURL - базовый URL project-service для proxy-запросов к аватарам.
	ProjectServiceBaseURL string
	// ProjectServiceInternalToken - внутренний токен project-service для proxy-запросов.
	ProjectServiceInternalToken string
	// UserServiceBaseURL - базовый URL user-service для proxy-запросов к аватарам.
	UserServiceBaseURL string
	// UserFriendInviteBaseURL - базовый URL дружеского invite/deep-link.
	UserFriendInviteBaseURL string
	// UpstreamTimeout - таймаут proxy-запросов к внешним сервисам.
	UpstreamTimeout time.Duration
}

// Server - HTTP сервер для чат-сервиса.
type Server struct {
	// cfg - настройки.
	cfg Config
	// srv - базовый HTTP сервер.
	srv *nethttp.Server
	// log - логгер.
	log *zerolog.Logger
	// usecase - бизнес-логика.
	usecase ChatService
	// validator - проверка токенов.
	validator ProjectTokenValidator
	// internalToken - внутренний токен для сервисных запросов.
	internalToken string
	// wsHub - вебсокет-хаб.
	wsHub *wsadapter.Hub
	// wsMaxMessageBytes - лимит размера сообщения вебсокета.
	wsMaxMessageBytes int
	// wsRateLimit - лимит сообщений.
	wsRateLimit int
	// wsRateWindow - окно для лимита.
	wsRateWindow time.Duration
	// wsSafeModeRefreshInterval - период фоновой актуализации safe-mode.
	wsSafeModeRefreshInterval time.Duration
	// moderationWaitTimeout - максимальное ожидание модерации в safe-mode.
	moderationWaitTimeout time.Duration
	// moderationPollInterval - шаг ожидания модерации.
	moderationPollInterval time.Duration
	// attachmentStorageDir - каталог хранения вложений.
	attachmentStorageDir string
	// attachmentMaxFiles - максимум файлов в одном сообщении.
	attachmentMaxFiles int
	// attachmentMaxFileBytes - максимум размера одного файла.
	attachmentMaxFileBytes int64
	// attachmentMaxTotalBytes - максимум суммарного размера всех вложений сообщения.
	attachmentMaxTotalBytes int64
	// attachmentMaxRequestBytes - максимум размера multipart запроса.
	attachmentMaxRequestBytes int64
	// attachmentRetention - срок хранения вложений.
	attachmentRetention time.Duration
	// attachmentMaxStorageBytes - общий лимит хранения вложений.
	attachmentMaxStorageBytes int64
	// attachmentPruneInterval - интервал фоновой очистки.
	attachmentPruneInterval time.Duration
	// attachmentMaintenanceMu - сериализация проверок и очистки хранилища.
	attachmentMaintenanceMu sync.Mutex
	// attachmentJanitorStop - канал останова фоновой очистки.
	attachmentJanitorStop chan struct{}
	// attachmentJanitorDone - канал завершения фоновой очистки.
	attachmentJanitorDone chan struct{}
	// projectServiceBaseURL - базовый URL project-service для proxy-запросов к аватарам.
	projectServiceBaseURL string
	// projectServiceInternalToken - внутренний токен project-service.
	projectServiceInternalToken string
	// userServiceBaseURL - базовый URL user-service для proxy-запросов к аватарам.
	userServiceBaseURL string
	// userFriendInviteBaseURL - базовый URL invite/deep-link для обмена контактами.
	userFriendInviteBaseURL string
	// upstreamClient - HTTP клиент для proxy-запросов к аватарам.
	upstreamClient *nethttp.Client
	// metrics - локальный реестр метрик сервиса.
	metrics *chatmetrics.ServiceMetrics
}

// NewServer - создает HTTP сервер и настраивает роуты.
func NewServer(cfg Config, svc ChatService, validator ProjectTokenValidator, internalToken string, wsHub *wsadapter.Hub, log *zerolog.Logger) *Server {
	l := log
	if l == nil {
		noop := zerolog.Nop()
		l = &noop
	}
	// Значения по умолчанию.
	if cfg.Address == "" {
		cfg.Address = ":8086"
	}
	if cfg.ReadTimeout == 0 {
		cfg.ReadTimeout = 5 * time.Second
	}
	if cfg.WriteTimeout == 0 {
		cfg.WriteTimeout = 10 * time.Second
	}
	if cfg.ShutdownTimeout == 0 {
		cfg.ShutdownTimeout = 5 * time.Second
	}
	cfg.AllowedOrigins = normalizeOrigins(cfg.AllowedOrigins)
	if cfg.WSMaxMessageBytes == 0 {
		cfg.WSMaxMessageBytes = 64 * 1024
	}
	if cfg.WSRateLimitPerSec == 0 {
		cfg.WSRateLimitPerSec = 10
	}
	if cfg.WSSafeModeRefreshInterval <= 0 {
		cfg.WSSafeModeRefreshInterval = 3 * time.Second
	}
	if cfg.ModerationWaitTimeout <= 0 {
		cfg.ModerationWaitTimeout = 3 * time.Second
	}
	if cfg.ModerationPollInterval <= 0 {
		cfg.ModerationPollInterval = 300 * time.Millisecond
	}
	if strings.TrimSpace(cfg.AttachmentStorageDir) == "" {
		cfg.AttachmentStorageDir = filepath.Join(os.TempDir(), "flexikanban-chat-attachments")
	}
	if cfg.AttachmentMaxFiles <= 0 {
		cfg.AttachmentMaxFiles = 4
	}
	if cfg.AttachmentMaxFileBytes <= 0 {
		cfg.AttachmentMaxFileBytes = 8 << 20
	}
	if cfg.AttachmentMaxTotalBytes <= 0 {
		cfg.AttachmentMaxTotalBytes = 20 << 20
	}
	if cfg.AttachmentMaxRequestBytes <= 0 {
		cfg.AttachmentMaxRequestBytes = cfg.AttachmentMaxTotalBytes + (2 << 20)
	}
	if cfg.AttachmentMaxTotalBytes < cfg.AttachmentMaxFileBytes {
		cfg.AttachmentMaxTotalBytes = cfg.AttachmentMaxFileBytes
	}
	if cfg.AttachmentRetention <= 0 {
		cfg.AttachmentRetention = 7 * 24 * time.Hour
	}
	if cfg.AttachmentMaxStorageBytes <= 0 {
		cfg.AttachmentMaxStorageBytes = 4 << 30
	}
	if cfg.AttachmentMaxStorageBytes < cfg.AttachmentMaxFileBytes {
		cfg.AttachmentMaxStorageBytes = cfg.AttachmentMaxFileBytes
	}
	if cfg.AttachmentPruneInterval <= 0 {
		cfg.AttachmentPruneInterval = 15 * time.Minute
	}
	if cfg.UpstreamTimeout <= 0 {
		cfg.UpstreamTimeout = 3 * time.Second
	}
	if strings.TrimSpace(cfg.UserFriendInviteBaseURL) == "" {
		cfg.UserFriendInviteBaseURL = "/friends/invite"
	}

	// Создаем роутер и подключаем промежуточные обработчики.
	router := chi.NewRouter()
	metrics := chatmetrics.NewServiceMetrics()
	router.Use(middleware.RequestID, middleware.RealIP, middleware.Logger, middleware.Recoverer, metrics.Middleware)

	server := &Server{
		cfg:                         cfg,
		log:                         l,
		usecase:                     svc,
		validator:                   validator,
		internalToken:               strings.TrimSpace(internalToken),
		wsHub:                       wsHub,
		wsMaxMessageBytes:           cfg.WSMaxMessageBytes,
		wsRateLimit:                 cfg.WSRateLimitPerSec,
		wsRateWindow:                time.Second,
		wsSafeModeRefreshInterval:   cfg.WSSafeModeRefreshInterval,
		moderationWaitTimeout:       cfg.ModerationWaitTimeout,
		moderationPollInterval:      cfg.ModerationPollInterval,
		attachmentStorageDir:        filepath.Clean(cfg.AttachmentStorageDir),
		attachmentMaxFiles:          cfg.AttachmentMaxFiles,
		attachmentMaxFileBytes:      cfg.AttachmentMaxFileBytes,
		attachmentMaxTotalBytes:     cfg.AttachmentMaxTotalBytes,
		attachmentMaxRequestBytes:   cfg.AttachmentMaxRequestBytes,
		attachmentRetention:         cfg.AttachmentRetention,
		attachmentMaxStorageBytes:   cfg.AttachmentMaxStorageBytes,
		attachmentPruneInterval:     cfg.AttachmentPruneInterval,
		projectServiceBaseURL:       strings.TrimRight(strings.TrimSpace(cfg.ProjectServiceBaseURL), "/"),
		projectServiceInternalToken: strings.TrimSpace(cfg.ProjectServiceInternalToken),
		userServiceBaseURL:          strings.TrimRight(strings.TrimSpace(cfg.UserServiceBaseURL), "/"),
		userFriendInviteBaseURL:     strings.TrimSpace(cfg.UserFriendInviteBaseURL),
		upstreamClient: &nethttp.Client{
			Timeout: cfg.UpstreamTimeout,
			CheckRedirect: func(req *nethttp.Request, via []*nethttp.Request) error {
				return nethttp.ErrUseLastResponse
			},
		},
		metrics: metrics,
	}

	// Служебные эндпоинты.
	router.Get("/healthz", server.handleHealth)
	router.Handle("/metrics", metrics.Handler())
	router.Post("/internal/schema", server.handleSchemaInit)

	// Публичный API.
	api := chi.NewRouter()
	api.Get("/user-chats/interlocutors", server.handleSearchUserInterlocutors)
	api.Get("/user-chats/self-invite", server.handleGetSelfInvite)
	api.Post("/user-chats/{chatID}/self-invite", server.handlePostSelfInvite)
	api.Post("/chats", server.handleCreateChat)
	api.Get("/chats/{chatType}/{chatID}", server.handleGetChat)
	api.Put("/chats/messages/{messageId}", server.handleEditMessage)
	api.Post("/chats/{chatType}/{chatID}/messages", server.handlePostMessage)
	api.Get("/chats/{chatType}/{chatID}/messages", server.handleListMessages)
	api.Get("/chats/{chatType}/{chatID}/attachments/{storageName}", server.handleDownloadAttachment)
	api.Get("/chats/{chatType}/{chatID}/avatars/{signature}/{payload}", server.handleDownloadAvatar)
	api.Get("/chats/{chatType}/{chatID}/ws", server.handleChatWS)
	router.Mount("/api/v1", api)

	// Swagger UI.
	router.Get("/swagger/*", httpSwagger.WrapHandler)

	server.srv = &nethttp.Server{
		Addr:         cfg.Address,
		Handler:      router,
		ReadTimeout:  cfg.ReadTimeout,
		WriteTimeout: cfg.WriteTimeout,
	}

	return server
}

// BroadcastModerationResult - рассылает websocket-обновление после завершения модерации сообщения.
func (s *Server) BroadcastModerationResult(msg domain.Message) {
	s.broadcastEditedMessage(msg)
}

// BroadcastUserProfileUpdate broadcasts websocket updates when a chat participant profile changes.
func (s *Server) BroadcastUserProfileUpdate(profile domain.UserProfile) {
	if s == nil || s.wsHub == nil || s.usecase == nil {
		return
	}
	userID := strings.TrimSpace(profile.UserID)
	if userID == "" {
		return
	}

	ctx, cancel := context.WithTimeout(context.Background(), 3*time.Second)
	defer cancel()

	event := wsadapter.NewUserProfileUpdatedEvent(profile)
	for _, room := range s.wsHub.Rooms() {
		chatID := strings.TrimSpace(room.ChatID)
		chatType := domain.ChatType(strings.TrimSpace(room.ChatType))
		if chatID == "" || chatType.Validate() != nil {
			continue
		}
		if !s.roomContainsUserProfile(ctx, chatType, chatID, userID) {
			continue
		}
		s.wsHub.BroadcastJSON(room.Room, event)
		if s.metrics != nil {
			s.metrics.ObserveWSEvent(string(chatType), "user.profile.updated", "sent")
		}
	}
}

func (s *Server) roomContainsUserProfile(ctx context.Context, chatType domain.ChatType, chatID string, userID string) bool {
	if s == nil || s.usecase == nil {
		return false
	}
	chat, err := s.usecase.GetChat(ctx, chatType, chatID)
	if err == nil && chat != nil {
		for _, member := range chat.Members {
			if strings.TrimSpace(member.UserID) == userID {
				return true
			}
		}
	}
	items, _, err := s.usecase.ListMessages(ctx, chatType, chatID, 200, "")
	if err != nil {
		return false
	}
	for _, item := range items {
		if strings.TrimSpace(item.Sender.UserID) == userID {
			return true
		}
	}
	return false
}

// Start - запускает HTTP сервер в горутине.
func (s *Server) Start() <-chan error {
	s.startAttachmentJanitor()
	errCh := make(chan error, 1)
	go func() {
		s.log.Info().Str("addr", s.cfg.Address).Msg("http server listening")
		if err := s.srv.ListenAndServe(); err != nil && err != nethttp.ErrServerClosed {
			errCh <- err
		}
		close(errCh)
	}()
	return errCh
}

// Shutdown - мягко останавливает сервер.
func (s *Server) Shutdown(ctx context.Context) error {
	s.stopAttachmentJanitor()
	ctx, cancel := context.WithTimeout(ctx, s.cfg.ShutdownTimeout)
	defer cancel()
	return s.srv.Shutdown(ctx)
}

// handleHealth - эндпоинт проверки здоровья.
func (s *Server) handleHealth(w nethttp.ResponseWriter, r *nethttp.Request) {
	w.WriteHeader(nethttp.StatusOK)
	_, _ = w.Write([]byte("ok"))
}

// handleSchemaInit - эндпоинт для инициализации схемы.
func (s *Server) handleSchemaInit(w nethttp.ResponseWriter, r *nethttp.Request) {
	if !s.authorizeInternal(r) {
		httpError(w, nethttp.StatusForbidden, "forbidden")
		return
	}
	// Запускаем миграции Cassandra.
	ctx := r.Context()
	if err := s.usecase.InitializeSchema(ctx); err != nil {
		s.log.Error().Err(err).Msg("failed to initialize cassandra schema")
		httpError(w, nethttp.StatusInternalServerError, "failed to initialize schema")
		return
	}
	httpJSON(w, nethttp.StatusOK, map[string]string{"status": "schema initialized"})
}

// handleCreateChat - создание чата через HTTP.
// @Summary Create chat
// @Description Creates a chat with metadata and members
// @Tags chats
// @Accept json
// @Produce json
// @Param chat body createChatRequest true "Chat payload"
// @Success 201 {object} chatResponse
// @Failure 400 {object} errorResponse
// @Failure 500 {object} errorResponse
// @Router /chats [post]
func (s *Server) handleCreateChat(w nethttp.ResponseWriter, r *nethttp.Request) {
	if !s.authorizeInternal(r) {
		httpError(w, nethttp.StatusForbidden, "forbidden")
		return
	}
	// Читаем тело запроса.
	var req createChatRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		httpError(w, nethttp.StatusBadRequest, "invalid payload")
		return
	}

	// Парсим тип чата.
	chatType, err := parseChatType(req.Type)
	if err != nil {
		httpError(w, nethttp.StatusBadRequest, err.Error())
		return
	}

	// Собираем доменный объект.
	chat := domain.Chat{
		ID:               strings.TrimSpace(req.ID),
		Type:             chatType,
		ExternalParentID: strings.TrimSpace(req.ExternalParentID),
		Title:            strings.TrimSpace(req.Title),
		AvatarURL:        strings.TrimSpace(req.AvatarURL),
		Members:          toDomainMembers(req.Members),
		SocialNetwork:    req.SocialNetwork,
		Extra:            req.Extra,
	}

	// Сохраняем и возвращаем результат.
	created, err := s.usecase.CreateChat(r.Context(), chat)
	if err != nil {
		httpError(w, nethttp.StatusInternalServerError, err.Error())
		return
	}

	httpJSONStatus(w, nethttp.StatusCreated, toChatResponse(s.decorateChatForClient(*created)))
}

// handleGetChat - получение метаданных чата.
// @Summary Get chat
// @Description Returns chat metadata by identifier
// @Tags chats
// @Accept json
// @Produce json
// @Param chatType path string true "Chat type" Enums(task,kanban,project,user)
// @Param chatID path string true "Chat identifier"
// @Success 200 {object} chatResponse
// @Failure 400 {object} errorResponse
// @Failure 404 {object} errorResponse
// @Failure 500 {object} errorResponse
// @Router /chats/{chatType}/{chatID} [get]
func (s *Server) handleGetChat(w nethttp.ResponseWriter, r *nethttp.Request) {
	// Проверяем параметры пути.
	chatType, chatID, err := parseChatPath(r)
	if err != nil {
		httpError(w, nethttp.StatusBadRequest, err.Error())
		return
	}
	// Проверяем доступ.
	if _, _, status, err := s.authorizeChatRequest(r, chatType, chatID); err != nil {
		httpError(w, status, err.Error())
		return
	}

	chat, err := s.usecase.GetChat(r.Context(), chatType, chatID)
	if err != nil {
		status := nethttp.StatusInternalServerError
		if errors.Is(err, domain.ErrNotFound) {
			status = nethttp.StatusNotFound
		}
		httpError(w, status, err.Error())
		return
	}

	httpJSON(w, nethttp.StatusOK, toChatResponse(s.decorateChatForClient(*chat)))
}

// handlePostMessage - создание сообщения.
// @Summary Post message
// @Description Stores a message in the chat and emits an event
// @Tags chats
// @Accept json
// @Produce json
// @Param chatType path string true "Chat type" Enums(task,kanban,project,user)
// @Param chatID path string true "Chat identifier"
// @Param message body createMessageRequest true "Message payload"
// @Success 201 {object} messageResponse
// @Failure 400 {object} errorResponse
// @Failure 500 {object} errorResponse
// @Router /chats/{chatType}/{chatID}/messages [post]
func (s *Server) handlePostMessage(w nethttp.ResponseWriter, r *nethttp.Request) {
	// Проверяем параметры пути.
	chatType, chatID, err := parseChatPath(r)
	if err != nil {
		httpError(w, nethttp.StatusBadRequest, err.Error())
		return
	}
	// Проверяем токен.
	claims, internal, status, err := s.authorizeChatRequest(r, chatType, chatID)
	if err != nil {
		httpError(w, status, err.Error())
		return
	}
	if !internal && (claims == nil || claims.UserID == "") {
		httpError(w, nethttp.StatusUnauthorized, "invalid token")
		return
	}
	if isMultipartContentType(r.Header.Get("Content-Type")) {
		s.handlePostMessageMultipart(w, r, chatType, chatID, claims, internal)
		return
	}

	// Читаем пейлоад сообщения.
	var req createMessageRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		httpError(w, nethttp.StatusBadRequest, "invalid payload")
		return
	}

	// Формируем доменное сообщение.
	msg := domain.Message{
		ID:       strings.TrimSpace(req.ID),
		ChatID:   chatID,
		ChatType: chatType,
		Sender: domain.MessageSender{
			UserID:      strings.TrimSpace(req.Sender.UserID),
			DisplayName: strings.TrimSpace(req.Sender.DisplayName),
			AvatarURL:   strings.TrimSpace(req.Sender.AvatarURL),
			Role:        strings.TrimSpace(req.Sender.Role),
		},
		Content:    strings.TrimSpace(req.Content),
		Status:     strings.TrimSpace(req.Status),
		Attributes: req.Attributes,
	}
	if strings.TrimSpace(msg.Content) == "" {
		httpError(w, nethttp.StatusBadRequest, "content is required")
		return
	}
	// Для внешнего запроса берем идентификатор пользователя из токена.
	if !internal && claims != nil && claims.UserID != "" {
		applySenderDefaults(&msg, claims)
	}

	created, err := s.usecase.PostMessage(r.Context(), msg)
	if err != nil {
		httpError(w, nethttp.StatusInternalServerError, err.Error())
		return
	}
	safeMode := !internal && claims != nil && claims.SafeMode
	notice := ""
	if safeMode && !messageIsModerated(*created) {
		moderated, waitNotice, waitErr := s.waitForSingleMessageModeration(r.Context(), *created)
		if waitErr != nil {
			httpError(w, nethttp.StatusInternalServerError, waitErr.Error())
			return
		}
		created = &moderated
		notice = waitNotice
	}

	s.broadcastMessage(*created)
	resp := toMessageResponse(s.decorateMessageForClient(*created), safeMode)
	if notice != "" {
		resp.ModerationPending = true
		resp.ModerationNotice = notice
	}
	httpJSONStatus(w, nethttp.StatusCreated, resp)
}

// handleEditMessage - редактирование сообщения.
// @Summary Edit message
// @Description Updates the message content and broadcasts a message.edited websocket event
// @Tags chats
// @Accept json
// @Produce json
// @Param messageId path string true "Message identifier"
// @Param message body editMessageRequest true "Edit message payload"
// @Success 200 {object} messageResponse
// @Failure 400 {object} errorResponse
// @Failure 401 {object} errorResponse
// @Failure 403 {object} errorResponse
// @Failure 404 {object} errorResponse
// @Failure 500 {object} errorResponse
// @Router /chats/messages/{messageId} [put]
func (s *Server) handleEditMessage(w nethttp.ResponseWriter, r *nethttp.Request) {
	messageID := strings.TrimSpace(chi.URLParam(r, "messageId"))
	if messageID == "" {
		httpError(w, nethttp.StatusBadRequest, "messageId is required")
		return
	}

	claims, status, err := s.validateChatToken(r, "", "")
	if err != nil {
		httpError(w, status, err.Error())
		return
	}
	if claims == nil || strings.TrimSpace(claims.UserID) == "" {
		httpError(w, nethttp.StatusUnauthorized, "invalid token")
		return
	}

	chatType, err := parseChatType(claims.ChatType)
	if err != nil {
		httpError(w, nethttp.StatusUnauthorized, "invalid token claims")
		return
	}
	chatID := strings.TrimSpace(claims.ChatID)
	if chatID == "" {
		httpError(w, nethttp.StatusUnauthorized, "invalid token claims")
		return
	}

	var req editMessageRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		httpError(w, nethttp.StatusBadRequest, "invalid payload")
		return
	}

	updated, err := s.usecase.EditMessage(r.Context(), chatType, chatID, messageID, claims.UserID, req.Content)
	if err != nil {
		switch {
		case errors.Is(err, domain.ErrInvalidMessage):
			httpError(w, nethttp.StatusBadRequest, "content is required")
		case errors.Is(err, domain.ErrMessageAuthorMismatch):
			httpError(w, nethttp.StatusForbidden, err.Error())
		case errors.Is(err, domain.ErrNotFound):
			httpError(w, nethttp.StatusNotFound, err.Error())
		default:
			httpError(w, nethttp.StatusInternalServerError, err.Error())
		}
		return
	}

	notice := ""
	if claims.SafeMode && !messageIsModerated(*updated) {
		moderated, waitNotice, waitErr := s.waitForSingleMessageModeration(r.Context(), *updated)
		if waitErr != nil {
			httpError(w, nethttp.StatusInternalServerError, waitErr.Error())
			return
		}
		updated = &moderated
		notice = waitNotice
	}

	s.broadcastEditedMessage(*updated)
	resp := toMessageResponse(s.decorateMessageForClient(*updated), claims.SafeMode)
	if notice != "" {
		resp.ModerationPending = true
		resp.ModerationNotice = notice
	}
	httpJSON(w, nethttp.StatusOK, resp)
}

// handleListMessages - список сообщений чата.
// @Summary List chat messages
// @Description Returns messages for the chat with optional pagination
// @Tags chats
// @Accept json
// @Produce json
// @Param chatType path string true "Chat type" Enums(task,kanban,project,user)
// @Param chatID path string true "Chat identifier"
// @Param limit query int false "Max items to return"
// @Param paging_token query string false "Opaque pagination token"
// @Success 200 {object} listMessagesResponse
// @Failure 400 {object} errorResponse
// @Failure 500 {object} errorResponse
// @Router /chats/{chatType}/{chatID}/messages [get]
func (s *Server) handleListMessages(w nethttp.ResponseWriter, r *nethttp.Request) {
	// Проверяем параметры пути.
	chatType, chatID, err := parseChatPath(r)
	if err != nil {
		httpError(w, nethttp.StatusBadRequest, err.Error())
		return
	}
	// Проверяем доступ по токену.
	claims, internal, status, err := s.authorizeChatRequest(r, chatType, chatID)
	if err != nil {
		httpError(w, status, err.Error())
		return
	}
	safeMode := !internal && claims != nil && claims.SafeMode

	// Параметры пагинации.
	limitStr := r.URL.Query().Get("limit")
	limit := 0
	if limitStr != "" {
		if parsed, err := strconv.Atoi(limitStr); err == nil {
			limit = parsed
		}
	}
	pagingToken := r.URL.Query().Get("paging_token")

	// Запрашиваем сообщения.
	msgs, next, err := s.usecase.ListMessages(r.Context(), chatType, chatID, limit, pagingToken)
	if err != nil {
		httpError(w, nethttp.StatusInternalServerError, err.Error())
		return
	}
	notice := ""
	if safeMode {
		msgs, next, notice, err = s.waitForModeration(r.Context(), chatType, chatID, limit, pagingToken, msgs, next)
		if err != nil {
			httpError(w, nethttp.StatusInternalServerError, err.Error())
			return
		}
	}

	resp := listMessagesResponse{
		Messages: make([]messageResponse, 0, len(msgs)),
	}
	for _, msg := range msgs {
		resp.Messages = append(resp.Messages, toMessageResponse(s.decorateMessageForClient(msg), safeMode))
	}
	resp.NextPagingToken = next
	if notice != "" {
		resp.ModerationPending = true
		resp.ModerationNotice = notice
	}
	httpJSON(w, nethttp.StatusOK, resp)
}

func (s *Server) handleSearchUserInterlocutors(w nethttp.ResponseWriter, r *nethttp.Request) {
	claims, status, err := s.authorizeUserChatViewer(r)
	if err != nil {
		httpError(w, status, err.Error())
		return
	}

	query := strings.TrimSpace(r.URL.Query().Get("query"))
	limit := 20
	if raw := strings.TrimSpace(r.URL.Query().Get("limit")); raw != "" {
		if parsed, parseErr := strconv.Atoi(raw); parseErr == nil {
			limit = parsed
		}
	}

	items, err := s.usecase.SearchUserInterlocutors(r.Context(), claims.UserID, query, limit)
	if err != nil {
		httpError(w, nethttp.StatusInternalServerError, err.Error())
		return
	}

	resp := listUserInterlocutorsResponse{
		Items: make([]userInterlocutorResponse, 0, len(items)),
	}
	for _, item := range items {
		resp.Items = append(resp.Items, toUserInterlocutorResponse(s.decorateUserInterlocutorForClient(item)))
	}
	httpJSON(w, nethttp.StatusOK, resp)
}

func (s *Server) handleGetSelfInvite(w nethttp.ResponseWriter, r *nethttp.Request) {
	claims, status, err := s.authorizeUserChatViewer(r)
	if err != nil {
		httpError(w, status, err.Error())
		return
	}
	httpJSON(w, nethttp.StatusOK, s.buildSelfInviteResponse(claims, claims.ChatID))
}

func (s *Server) handlePostSelfInvite(w nethttp.ResponseWriter, r *nethttp.Request) {
	chatID := strings.TrimSpace(chi.URLParam(r, "chatID"))
	if chatID == "" {
		httpError(w, nethttp.StatusBadRequest, "chatID is required")
		return
	}

	claims, internal, status, err := s.authorizeChatRequest(r, domain.ChatTypeUser, chatID)
	if err != nil {
		httpError(w, status, err.Error())
		return
	}
	if internal || claims == nil || strings.TrimSpace(claims.UserID) == "" {
		httpError(w, nethttp.StatusUnauthorized, "invalid token")
		return
	}

	invite := s.buildSelfInviteResponse(claims, chatID)
	msg := domain.Message{
		ChatID:   chatID,
		ChatType: domain.ChatTypeUser,
		Sender:   domain.MessageSender{},
		Content:  selfInviteMessageContent(claims),
		Attributes: map[string]string{
			"message_kind":               "friend_invite",
			"friend_invite_user_id":      invite.UserID,
			"friend_invite_display_name": invite.DisplayName,
			"friend_invite_avatar_url":   invite.AvatarURL,
			"friend_invite_link":         invite.InviteLink,
			"friend_invite_qr_payload":   invite.QRPayload,
		},
	}
	applySenderDefaults(&msg, claims)

	created, err := s.usecase.PostMessage(r.Context(), msg)
	if err != nil {
		httpError(w, nethttp.StatusInternalServerError, err.Error())
		return
	}

	notice := ""
	if claims.SafeMode && !messageIsModerated(*created) {
		moderated, waitNotice, waitErr := s.waitForSingleMessageModeration(r.Context(), *created)
		if waitErr != nil {
			httpError(w, nethttp.StatusInternalServerError, waitErr.Error())
			return
		}
		created = &moderated
		notice = waitNotice
	}

	s.broadcastMessage(*created)
	resp := toMessageResponse(s.decorateMessageForClient(*created), claims.SafeMode)
	if notice != "" {
		resp.ModerationPending = true
		resp.ModerationNotice = notice
	}
	httpJSONStatus(w, nethttp.StatusCreated, resp)
}

func (s *Server) buildSelfInviteResponse(claims *projectservice.TokenClaims, chatID string) selfInviteResponse {
	userID := ""
	displayName := ""
	avatarURL := ""
	if claims != nil {
		userID = strings.TrimSpace(claims.UserID)
		displayName = strings.TrimSpace(claims.DisplayName)
		avatarURL = strings.TrimSpace(claims.AvatarURL)
	}
	if displayName == "" {
		displayName = userID
	}
	chatID = strings.TrimSpace(chatID)
	if chatID == "" && claims != nil {
		chatID = strings.TrimSpace(claims.ChatID)
	}
	return selfInviteResponse{
		UserID:      userID,
		DisplayName: displayName,
		AvatarURL:   s.proxyAvatarURL(domain.ChatTypeUser, chatID, avatarURL),
		InviteLink:  buildUserFriendInviteLink(s.userFriendInviteBaseURL, userID),
		QRPayload:   buildUserFriendInviteLink(s.userFriendInviteBaseURL, userID),
	}
}

func buildUserFriendInviteLink(baseURL string, userID string) string {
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
	if strings.TrimSpace(userID) != "" {
		query.Set("user_id", strings.TrimSpace(userID))
	}
	parsed.RawQuery = query.Encode()
	return parsed.String()
}

func selfInviteMessageContent(claims *projectservice.TokenClaims) string {
	if claims == nil {
		return "Friend invite"
	}
	displayName := strings.TrimSpace(claims.DisplayName)
	if displayName == "" {
		return "Friend invite"
	}
	return "Friend invite from " + displayName
}

func (s *Server) waitForModeration(
	ctx context.Context,
	chatType domain.ChatType,
	chatID string,
	limit int,
	pagingToken string,
	current []domain.Message,
	currentNext string,
) ([]domain.Message, string, string, error) {
	if allMessagesModerated(current) {
		return current, currentNext, "", nil
	}
	deadline := time.Now().Add(s.moderationWaitTimeout)
	messages := current
	next := currentNext
	for time.Now().Before(deadline) {
		wait := s.moderationPollInterval
		if until := time.Until(deadline); until < wait {
			wait = until
		}
		timer := time.NewTimer(wait)
		select {
		case <-ctx.Done():
			timer.Stop()
			return messages, next, "", ctx.Err()
		case <-timer.C:
		}

		reloaded, reloadedNext, err := s.usecase.ListMessages(ctx, chatType, chatID, limit, pagingToken)
		if err != nil {
			return messages, next, "", err
		}
		messages = reloaded
		next = reloadedNext
		if allMessagesModerated(messages) {
			return messages, next, "", nil
		}
	}
	return messages, next, "Moderation is taking longer than expected. You can disable safe mode or keep waiting for censored content.", nil
}

func (s *Server) waitForSingleMessageModeration(
	ctx context.Context,
	current domain.Message,
) (domain.Message, string, error) {
	if messageIsModerated(current) {
		return current, "", nil
	}
	deadline := time.Now().Add(s.moderationWaitTimeout)
	message := current
	for time.Now().Before(deadline) {
		wait := s.moderationPollInterval
		if until := time.Until(deadline); until < wait {
			wait = until
		}
		timer := time.NewTimer(wait)
		select {
		case <-ctx.Done():
			timer.Stop()
			return message, "", ctx.Err()
		case <-timer.C:
		}

		reloaded, _, err := s.usecase.ListMessages(ctx, current.ChatType, current.ChatID, 200, "")
		if err != nil {
			return message, "", err
		}
		if found, ok := findMessageByID(reloaded, current.ID); ok {
			message = found
			if messageIsModerated(message) {
				return message, "", nil
			}
		}
	}
	return message, "Moderation is taking longer than expected. You can disable safe mode or keep waiting for censored content.", nil
}

func findMessageByID(messages []domain.Message, messageID string) (domain.Message, bool) {
	for _, message := range messages {
		if message.ID == messageID {
			return message, true
		}
	}
	return domain.Message{}, false
}

func allMessagesModerated(messages []domain.Message) bool {
	for _, message := range messages {
		if !messageIsModerated(message) {
			return false
		}
	}
	return true
}

func messageIsModerated(message domain.Message) bool {
	return messageTextIsModerated(message) && messageAttachmentsAreModerated(message)
}

func messageTextIsModerated(message domain.Message) bool {
	if strings.TrimSpace(message.Content) == "" {
		return true
	}
	return message.ModeratedContent != nil && strings.TrimSpace(*message.ModeratedContent) != ""
}

func messageAttachmentsAreModerated(message domain.Message) bool {
	for _, attachment := range message.Attachments {
		if attachment.Kind == domain.AttachmentKindImage && attachment.ModerationPending {
			return false
		}
	}
	return true
}

// httpError - отправляет ошибку в JSON формате.
func httpError(w nethttp.ResponseWriter, status int, message string) {
	httpJSON(w, status, map[string]string{"error": message})
}

// httpJSON - отправляет JSON ответ.
func httpJSON(w nethttp.ResponseWriter, status int, payload any) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	if payload == nil {
		return
	}
	if err := json.NewEncoder(w).Encode(payload); err != nil {
		_, _ = fmt.Fprintf(w, `{"error":"%s"}`, err.Error())
	}
}

// httpJSONStatus - обертка для httpJSON с кодом.
func httpJSONStatus(w nethttp.ResponseWriter, status int, payload any) {
	httpJSON(w, status, payload)
}

// parseChatPath - разбирает тип чата и идентификатор из пути.
func parseChatPath(r *nethttp.Request) (domain.ChatType, string, error) {
	chatType := chi.URLParam(r, "chatType")
	ct, err := parseChatType(chatType)
	if err != nil {
		return "", "", err
	}
	chatID := strings.TrimSpace(chi.URLParam(r, "chatID"))
	if chatID == "" {
		return "", "", fmt.Errorf("chatID is required")
	}
	return ct, chatID, nil
}

// parseChatType - валидирует тип чата из строки.
func parseChatType(val string) (domain.ChatType, error) {
	ct := domain.ChatType(strings.ToLower(strings.TrimSpace(val)))
	if err := ct.Validate(); err != nil {
		return "", err
	}
	return ct, nil
}

// toDomainMembers - преобразует пейлоад участников в домен.
func toDomainMembers(raw []memberPayload) []domain.Member {
	if len(raw) == 0 {
		return nil
	}
	members := make([]domain.Member, 0, len(raw))
	for _, m := range raw {
		members = append(members, domain.Member{
			UserID:      strings.TrimSpace(m.UserID),
			Role:        strings.TrimSpace(m.Role),
			DisplayName: strings.TrimSpace(m.DisplayName),
			AvatarURL:   strings.TrimSpace(m.AvatarURL),
		})
	}
	return members
}

// toChatResponse - преобразует домен в HTTP ответ.
func toChatResponse(chat domain.Chat) chatResponse {
	resp := chatResponse{
		ID:               chat.ID,
		Type:             string(chat.Type),
		ExternalParentID: chat.ExternalParentID,
		Title:            chat.Title,
		AvatarURL:        chat.AvatarURL,
		SocialNetwork:    chat.SocialNetwork,
		Extra:            chat.Extra,
	}
	for _, m := range chat.Members {
		resp.Members = append(resp.Members, memberPayload{
			UserID:      m.UserID,
			Role:        m.Role,
			DisplayName: m.DisplayName,
			AvatarURL:   m.AvatarURL,
		})
	}
	return resp
}

// toMessageResponse - преобразует доменное сообщение в ответ.
func toMessageResponse(msg domain.Message, safeMode bool) messageResponse {
	content := msg.Content
	if safeMode {
		if messageTextIsModerated(msg) && msg.ModeratedContent != nil {
			content = *msg.ModeratedContent
		} else if strings.TrimSpace(msg.Content) != "" {
			content = "Content is being moderated"
		}
	}
	return messageResponse{
		ID:       msg.ID,
		ChatID:   msg.ChatID,
		ChatType: string(msg.ChatType),
		Sender: messageSenderPayload{
			UserID:      msg.Sender.UserID,
			DisplayName: msg.Sender.DisplayName,
			AvatarURL:   msg.Sender.AvatarURL,
			Role:        msg.Sender.Role,
		},
		EditedAt:         msg.EditedAt,
		Content:          content,
		Attachments:      toAttachmentPayloads(msg.Attachments),
		ModerationStatus: msg.ModerationStatus,
		Status:           msg.Status,
		Attributes:       msg.Attributes,
	}
}

func toUserInterlocutorResponse(item domain.UserInterlocutor) userInterlocutorResponse {
	return userInterlocutorResponse{
		ChatID:      item.ChatID,
		UserID:      item.UserID,
		Role:        item.Role,
		DisplayName: item.DisplayName,
		AvatarURL:   item.AvatarURL,
	}
}

func applySenderDefaults(msg *domain.Message, claims *projectservice.TokenClaims) {
	if msg == nil || claims == nil {
		return
	}
	if trimmedUserID := strings.TrimSpace(claims.UserID); trimmedUserID != "" {
		msg.Sender.UserID = trimmedUserID
	}
	if strings.TrimSpace(msg.Sender.DisplayName) == "" {
		msg.Sender.DisplayName = strings.TrimSpace(claims.DisplayName)
	}
	if strings.TrimSpace(msg.Sender.AvatarURL) == "" {
		msg.Sender.AvatarURL = strings.TrimSpace(claims.AvatarURL)
	}
}

func messageForViewer(msg domain.Message, safeMode bool) domain.Message {
	if !safeMode {
		return msg
	}
	out := msg
	switch {
	case messageIsModerated(msg):
		out.Content = strings.TrimSpace(*msg.ModeratedContent)
	case strings.TrimSpace(msg.Content) != "":
		out.Content = "Content is being moderated"
	}
	return out
}

func toAttachmentPayloads(items []domain.MessageAttachment) []messageAttachmentPayload {
	if len(items) == 0 {
		return nil
	}
	out := make([]messageAttachmentPayload, 0, len(items))
	for _, item := range items {
		out = append(out, messageAttachmentPayload{
			ID:                item.ID,
			Kind:              string(item.Kind),
			FileName:          item.FileName,
			URL:               item.URL,
			ContentType:       item.ContentType,
			SizeBytes:         item.SizeBytes,
			SHA256:            item.SHA256,
			NeedsBlur:         item.NeedsBlur,
			ModerationPending: item.ModerationPending,
		})
	}
	return out
}

// createChatRequest - пейлоад для создания чата.
type createChatRequest struct {
	// ID - идентификатор чата.
	ID string `json:"id,omitempty"`
	// Type - тип чата.
	Type string `json:"type"`
	// ExternalParentID - идентификатор родительской сущности.
	ExternalParentID string `json:"external_parent_id"`
	// Title - заголовок чата.
	Title string `json:"title"`
	// AvatarURL - ссылка на аватар.
	AvatarURL string `json:"avatar_url"`
	// Members - список участников.
	Members []memberPayload `json:"members"`
	// SocialNetwork - социальные сети.
	SocialNetwork map[string]string `json:"social_network"`
	// Extra - дополнительные поля.
	Extra map[string]string `json:"extra"`
}

// memberPayload - пейлоад участника.
type memberPayload struct {
	// UserID - идентификатор пользователя.
	UserID string `json:"user_id"`
	// Role - роль пользователя.
	Role string `json:"role"`
	// DisplayName - отображаемое имя.
	DisplayName string `json:"display_name"`
	// AvatarURL - ссылка на аватар.
	AvatarURL string `json:"avatar_url"`
}

// chatResponse - ответ с метаданными чата.
type chatResponse struct {
	// ID - идентификатор чата.
	ID string `json:"id"`
	// Type - тип чата.
	Type string `json:"type"`
	// ExternalParentID - идентификатор родительской сущности.
	ExternalParentID string `json:"external_parent_id"`
	// Title - заголовок чата.
	Title string `json:"title"`
	// AvatarURL - ссылка на аватар.
	AvatarURL string `json:"avatar_url"`
	// Members - список участников.
	Members []memberPayload `json:"members"`
	// SocialNetwork - социальные сети.
	SocialNetwork map[string]string `json:"social_network"`
	// Extra - дополнительные поля.
	Extra map[string]string `json:"extra"`
}

// createMessageRequest - пейлоад для создания сообщения.
type createMessageRequest struct {
	// ID - идентификатор сообщения.
	ID string `json:"id,omitempty"`
	// Content - текст сообщения.
	Content string `json:"content"`
	// Status - статус.
	Status string `json:"status"`
	// Attributes - дополнительные данные.
	Attributes map[string]string `json:"attributes"`
	// Sender - пейлоад отправителя.
	Sender messageSenderPayload `json:"sender"`
}

// editMessageRequest - пейлоад для редактирования сообщения.
type editMessageRequest struct {
	// Content - обновленный текст сообщения.
	Content string `json:"content"`
}

// messageSenderPayload - пейлоад отправителя.
type messageSenderPayload struct {
	// UserID - идентификатор пользователя.
	UserID string `json:"user_id"`
	// DisplayName - отображаемое имя.
	DisplayName string `json:"display_name"`
	// AvatarURL - ссылка на аватар.
	AvatarURL string `json:"avatar_url"`
	// Role - роль.
	Role string `json:"role"`
}

// messageAttachmentPayload - пейлоад вложения сообщения.
type messageAttachmentPayload struct {
	// ID - идентификатор вложения.
	ID string `json:"id,omitempty"`
	// Kind - тип вложения.
	Kind string `json:"kind,omitempty"`
	// FileName - имя файла.
	FileName string `json:"file_name,omitempty"`
	// URL - ссылка на скачивание.
	URL string `json:"url,omitempty"`
	// ContentType - mime-тип.
	ContentType string `json:"content_type,omitempty"`
	// SizeBytes - размер файла.
	SizeBytes int64 `json:"size_bytes,omitempty"`
	// SHA256 - контрольная сумма.
	SHA256 string `json:"sha256,omitempty"`
	// NeedsBlur - картинку нужно блюрить в safe-mode.
	NeedsBlur bool `json:"needs_blur,omitempty"`
	// ModerationPending - image moderation еще не завершена.
	ModerationPending bool `json:"moderation_pending,omitempty"`
}

// messageResponse - ответ с сообщением.
type messageResponse struct {
	// ID - идентификатор сообщения.
	ID string `json:"id"`
	// ChatID - идентификатор чата.
	ChatID string `json:"chat_id"`
	// ChatType - тип чата.
	ChatType string `json:"chat_type"`
	// Sender - отправитель.
	Sender messageSenderPayload `json:"sender"`
	// EditedAt - время редактирования.
	EditedAt time.Time `json:"edited_at"`
	// Content - текст.
	Content string `json:"content"`
	// Attachments - вложения.
	Attachments []messageAttachmentPayload `json:"attachments,omitempty"`
	// ModerationStatus - состояние модерации.
	ModerationStatus string `json:"moderation_status,omitempty"`
	// Status - статус.
	Status string `json:"status"`
	// Attributes - дополнительные данные.
	Attributes map[string]string `json:"attributes"`
	// ModerationPending - true когда в safe-mode moderation еще не завершилась.
	ModerationPending bool `json:"moderation_pending,omitempty"`
	// ModerationNotice - подсказка для клиента при длительной модерации.
	ModerationNotice string `json:"moderation_notice,omitempty"`
}

// listMessagesResponse - ответ с пагинацией.
type listMessagesResponse struct {
	// Messages - список сообщений.
	Messages []messageResponse `json:"messages"`
	// NextPagingToken - токен для следующей страницы.
	NextPagingToken string `json:"next_paging_token,omitempty"`
	// ModerationPending - не все сообщения успели пройти модерацию.
	ModerationPending bool `json:"moderation_pending,omitempty"`
	// ModerationNotice - подсказка при длительном ожидании в safe-mode.
	ModerationNotice string `json:"moderation_notice,omitempty"`
}

// userInterlocutorResponse - собеседник в user-чате.
type userInterlocutorResponse struct {
	// ChatID - идентификатор user-чата.
	ChatID string `json:"chat_id"`
	// UserID - идентификатор собеседника.
	UserID string `json:"user_id"`
	// Role - роль собеседника.
	Role string `json:"role,omitempty"`
	// DisplayName - имя собеседника.
	DisplayName string `json:"display_name"`
	// AvatarURL - ссылка на аватар.
	AvatarURL string `json:"avatar_url,omitempty"`
}

// listUserInterlocutorsResponse - ответ со списком собеседников.
type listUserInterlocutorsResponse struct {
	// Items - найденные собеседники.
	Items []userInterlocutorResponse `json:"items"`
}

// selfInviteResponse - собственная invite-card пользователя.
type selfInviteResponse struct {
	// UserID - идентификатор текущего пользователя.
	UserID string `json:"user_id"`
	// DisplayName - отображаемое имя.
	DisplayName string `json:"display_name"`
	// AvatarURL - ссылка на аватар.
	AvatarURL string `json:"avatar_url,omitempty"`
	// InviteLink - готовая ссылка для быстрого добавления.
	InviteLink string `json:"invite_link"`
	// QRPayload - payload, который клиент может напрямую превратить в QR.
	QRPayload string `json:"qr_payload"`
}

// errorResponse - обычный формат ошибки.
type errorResponse struct {
	// Error - описание ошибки.
	Error string `json:"error"`
}
