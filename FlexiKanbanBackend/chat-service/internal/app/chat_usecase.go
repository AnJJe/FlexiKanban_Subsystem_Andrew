package app

import (
	"context"
	"errors"
	"sort"
	"strings"
	"time"

	"github.com/flexi-kanban/chat-service/internal/domain"
	"github.com/flexi-kanban/chat-service/internal/ports"
	chatevent "github.com/flexi-kanban/chat-service/proto/gen/chat/event/v1"
	"github.com/google/uuid"
	"github.com/rs/zerolog"
	"google.golang.org/protobuf/types/known/timestamppb"
)

// ChatUseCase - основной сервис бизнес-логики для управления чатами.
type ChatUseCase struct {
	// repo - хранилище метаданных и сообщений.
	repo ports.ChatRepository
	// profiles - локальный каталог пользователей для гидрации sender/member данных.
	profiles ports.UserProfileRepository
	// publisher - издатель событий в Kafka.
	publisher ports.ChatEventPublisher
	// moderationPublisher - издатель заданий модерации.
	moderationPublisher ports.ModerationPublisher
	// moderationResultHandler - callback для доставки обновления после сохранения результата модерации.
	moderationResultHandler func(domain.Message)
	// log - логгер.
	log *zerolog.Logger
}

// NewChatUseCase - создает сервис бизнес-логики с зависимостями.
func NewChatUseCase(repo ports.ChatRepository, publisher ports.ChatEventPublisher, moderationPublisher ports.ModerationPublisher, log *zerolog.Logger) *ChatUseCase {
	l := log
	if l == nil {
		noop := zerolog.Nop()
		l = &noop
	}
	var profiles ports.UserProfileRepository
	if source, ok := any(repo).(ports.UserProfileRepository); ok {
		profiles = source
	}
	return &ChatUseCase{repo: repo, profiles: profiles, publisher: publisher, moderationPublisher: moderationPublisher, log: l}
}

// SetModerationResultHandler - регистрирует callback для доставки сообщения после сохранения результата модерации.
func (uc *ChatUseCase) SetModerationResultHandler(handler func(domain.Message)) {
	if uc == nil {
		return
	}
	uc.moderationResultHandler = handler
}

// InitializeSchema - инициализирует схему Cassandra.
func (uc *ChatUseCase) InitializeSchema(ctx context.Context) error {
	return uc.repo.InitializeSchema(ctx)
}

// CreateChat - сохраняет метаданные и публикует событие.
func (uc *ChatUseCase) CreateChat(ctx context.Context, chat domain.Chat) (*domain.Chat, error) {
	// Генерируем ID, если его нет.
	if chat.ID == "" {
		chat.ID = uuid.NewString()
	}
	// Валидируем тип чата.
	if err := chat.Type.Validate(); err != nil {
		return nil, err
	}

	// Сохраняем метаданные в хранилище.
	if err := uc.repo.CreateChat(ctx, chat); err != nil {
		return nil, err
	}

	// Публикуем событие в Kafka, если издатель доступен.
	if uc.publisher != nil {
		evt := &chatevent.ChatEvent{
			EventId:    uuid.NewString(),
			Type:       chatevent.EventType_EVENT_TYPE_CHAT_CREATED,
			ChatId:     chat.ID,
			ChatType:   ToProtoChatType(chat.Type),
			OccurredAt: timestamppb.Now(),
			Metadata:   ToProtoMetadata(chat),
		}
		if err := uc.publisher.Publish(ctx, evt); err != nil {
			uc.log.Error().Err(err).Str("chat_id", chat.ID).Msg("failed to enqueue chat created event")
		}
	}

	return &chat, nil
}

// GetChat - возвращает метаданные чата по идентификатору.
func (uc *ChatUseCase) GetChat(ctx context.Context, chatType domain.ChatType, chatID string) (*domain.Chat, error) {
	// Проверяем тип чата.
	if err := chatType.Validate(); err != nil {
		return nil, err
	}

	chat, err := uc.repo.GetChat(ctx, chatType, chatID)
	if err != nil || chat == nil {
		return chat, err
	}
	hydrated := uc.hydrateChat(ctx, *chat)
	return &hydrated, nil
}

// PostMessage - сохраняет сообщение и публикует событие.
func (uc *ChatUseCase) PostMessage(ctx context.Context, msg domain.Message) (*domain.Message, error) {
	// Генерируем ID сообщения, если его нет.
	if msg.ID == "" {
		msg.ID = uuid.NewString()
	}
	// Валидируем тип чата.
	if err := msg.ChatType.Validate(); err != nil {
		return nil, err
	}
	if strings.TrimSpace(msg.Content) == "" && len(msg.Attachments) == 0 {
		return nil, domain.ErrInvalidMessage
	}
	// Заполняем EditedAt, если не задано.
	if msg.EditedAt.IsZero() {
		msg.EditedAt = time.Now().UTC()
	}
	uc.fillSenderFromProfile(ctx, &msg)

	// Пишем сообщение в хранилище.
	if err := uc.repo.StoreMessage(ctx, msg); err != nil {
		return nil, err
	}

	// Публикуем событие в Kafka.
	if uc.publisher != nil {
		evt := &chatevent.ChatEvent{
			EventId:    uuid.NewString(),
			Type:       chatevent.EventType_EVENT_TYPE_MESSAGE_SENT,
			ChatId:     msg.ChatID,
			ChatType:   ToProtoChatType(msg.ChatType),
			OccurredAt: timestamppb.Now(),
			Message:    ToProtoMessage(msg),
		}
		if err := uc.publisher.Publish(ctx, evt); err != nil {
			uc.log.Error().Err(err).Str("chat_id", msg.ChatID).Str("message_id", msg.ID).Msg("failed to enqueue chat message event")
		}
	}

	if uc.moderationPublisher != nil && strings.TrimSpace(msg.Content) != "" {
		job := domain.ModerationJob{
			EventID:       uuid.NewString(),
			SourceService: "chat-service",
			EntityType:    domain.ModerationEntityChatMessage,
			EntityID:      msg.ID,
			FieldName:     domain.ModerationFieldContent,
			PayloadType:   domain.ModerationPayloadText,
			Text:          msg.Content,
			Cause:         "create",
			Metadata: map[string]string{
				"chat_id":    msg.ChatID,
				"chat_type":  string(msg.ChatType),
				"message_id": msg.ID,
				"edited_at":  msg.EditedAt.Format(time.RFC3339Nano),
			},
			RequestedAt: time.Now().UTC(),
		}
		if err := uc.moderationPublisher.PublishModeration(ctx, job); err != nil {
			uc.log.Error().Err(err).Str("chat_id", msg.ChatID).Str("message_id", msg.ID).Msg("failed to enqueue moderation job")
		}
	}
	uc.publishAttachmentModerationJobs(ctx, msg, "create")

	hydrated := uc.hydrateMessage(ctx, msg)
	return &hydrated, nil
}

// EditMessage - обновляет текст сообщения, если запрос делает его автор.
func (uc *ChatUseCase) EditMessage(ctx context.Context, chatType domain.ChatType, chatID string, messageID string, editorUserID string, content string) (*domain.Message, error) {
	if err := chatType.Validate(); err != nil {
		return nil, err
	}
	content = strings.TrimSpace(content)
	if content == "" {
		return nil, domain.ErrInvalidMessage
	}

	current, err := uc.repo.GetMessage(ctx, chatType, chatID, messageID)
	if err != nil {
		return nil, err
	}
	if current == nil {
		return nil, domain.ErrNotFound
	}
	if strings.TrimSpace(current.Sender.UserID) != strings.TrimSpace(editorUserID) {
		return nil, domain.ErrMessageAuthorMismatch
	}

	updated := *current
	updated.Content = content
	updated.EditedAt = time.Now().UTC()
	updated.ModeratedContent = nil
	updated.ModerationStatus = domain.ModerationStatusPending

	if err := uc.repo.ReplaceMessage(ctx, *current, updated); err != nil {
		return nil, err
	}

	hydratedUpdated := uc.hydrateMessage(ctx, updated)

	uc.publishMessageUpdatedEvent(ctx, hydratedUpdated)

	if uc.moderationPublisher != nil && strings.TrimSpace(updated.Content) != "" {
		job := domain.ModerationJob{
			EventID:       uuid.NewString(),
			SourceService: "chat-service",
			EntityType:    domain.ModerationEntityChatMessage,
			EntityID:      updated.ID,
			FieldName:     domain.ModerationFieldContent,
			PayloadType:   domain.ModerationPayloadText,
			Text:          updated.Content,
			Cause:         "edit",
			Metadata: map[string]string{
				"chat_id":    updated.ChatID,
				"chat_type":  string(updated.ChatType),
				"message_id": updated.ID,
				"edited_at":  updated.EditedAt.Format(time.RFC3339Nano),
			},
			RequestedAt: time.Now().UTC(),
		}
		if err := uc.moderationPublisher.PublishModeration(ctx, job); err != nil {
			uc.log.Error().Err(err).Str("chat_id", updated.ChatID).Str("message_id", updated.ID).Msg("failed to enqueue moderation job for message edit")
		}
	}

	return &hydratedUpdated, nil
}

// ListMessages - возвращает список сообщений с пагинацией.
func (uc *ChatUseCase) ListMessages(ctx context.Context, chatType domain.ChatType, chatID string, limit int, pagingToken string) ([]domain.Message, string, error) {
	// Валидируем тип чата.
	if err := chatType.Validate(); err != nil {
		return nil, "", err
	}
	// Защита от некорректного лимита.
	if limit <= 0 {
		limit = 50
	}
	items, next, err := uc.repo.ListMessages(ctx, chatType, chatID, limit, pagingToken)
	if err != nil {
		return nil, "", err
	}
	return uc.hydrateMessages(ctx, items), next, nil
}

func (uc *ChatUseCase) SearchUserInterlocutors(ctx context.Context, viewerUserID string, query string, limit int) ([]domain.UserInterlocutor, error) {
	viewerUserID = strings.TrimSpace(viewerUserID)
	if viewerUserID == "" {
		return nil, errors.New("viewer user id is required")
	}
	if limit <= 0 {
		limit = 20
	}
	if limit > 100 {
		limit = 100
	}

	items, err := uc.repo.ListUserInterlocutors(ctx, viewerUserID)
	if err != nil {
		return nil, err
	}
	items = uc.hydrateInterlocutors(ctx, items)

	normalizedQuery := strings.ToLower(strings.TrimSpace(query))
	type rankedInterlocutor struct {
		item domain.UserInterlocutor
		rank int
	}
	ranked := make([]rankedInterlocutor, 0, len(items))
	for _, item := range items {
		item.ChatID = strings.TrimSpace(item.ChatID)
		item.UserID = strings.TrimSpace(item.UserID)
		item.DisplayName = strings.TrimSpace(item.DisplayName)
		item.Role = strings.TrimSpace(item.Role)
		item.AvatarURL = strings.TrimSpace(item.AvatarURL)
		if item.ChatID == "" || item.UserID == "" || item.UserID == viewerUserID {
			continue
		}
		if item.DisplayName == "" {
			item.DisplayName = item.UserID
		}

		rank := 0
		if normalizedQuery != "" {
			displayName := strings.ToLower(item.DisplayName)
			userID := strings.ToLower(item.UserID)
			switch {
			case strings.HasPrefix(displayName, normalizedQuery):
				rank = 0
			case strings.Contains(displayName, normalizedQuery):
				rank = 1
			case strings.HasPrefix(userID, normalizedQuery):
				rank = 2
			case strings.Contains(userID, normalizedQuery):
				rank = 3
			default:
				continue
			}
		}
		ranked = append(ranked, rankedInterlocutor{item: item, rank: rank})
	}

	sort.SliceStable(ranked, func(i, j int) bool {
		if ranked[i].rank != ranked[j].rank {
			return ranked[i].rank < ranked[j].rank
		}
		leftName := strings.ToLower(strings.TrimSpace(ranked[i].item.DisplayName))
		rightName := strings.ToLower(strings.TrimSpace(ranked[j].item.DisplayName))
		if leftName != rightName {
			return leftName < rightName
		}
		leftID := strings.ToLower(strings.TrimSpace(ranked[i].item.UserID))
		rightID := strings.ToLower(strings.TrimSpace(ranked[j].item.UserID))
		if leftID != rightID {
			return leftID < rightID
		}
		return ranked[i].item.ChatID < ranked[j].item.ChatID
	})

	if len(ranked) > limit {
		ranked = ranked[:limit]
	}

	out := make([]domain.UserInterlocutor, 0, len(ranked))
	for _, item := range ranked {
		out = append(out, item.item)
	}
	return out, nil
}

func (uc *ChatUseCase) ApplyModerationResult(ctx context.Context, result domain.ModerationResult) error {
	if uc == nil || uc.repo == nil {
		return nil
	}
	if result.EntityType != domain.ModerationEntityChatMessage {
		return nil
	}
	chatID := strings.TrimSpace(result.Metadata["chat_id"])
	chatTypeRaw := strings.TrimSpace(result.Metadata["chat_type"])
	messageID := strings.TrimSpace(result.Metadata["message_id"])
	if chatID == "" || chatTypeRaw == "" || messageID == "" {
		return nil
	}
	chatType := domain.ChatType(chatTypeRaw)
	if err := chatType.Validate(); err != nil {
		return err
	}
	payloadType := strings.ToLower(strings.TrimSpace(result.PayloadType))
	if payloadType == "" {
		if strings.TrimSpace(result.ImageHash) != "" || strings.TrimSpace(result.FieldName) == domain.ModerationFieldAttachment {
			payloadType = domain.ModerationPayloadImage
		} else {
			payloadType = domain.ModerationPayloadText
		}
	}
	if payloadType == domain.ModerationPayloadImage || strings.TrimSpace(result.FieldName) == domain.ModerationFieldAttachment {
		return uc.applyAttachmentModerationResult(ctx, chatType, chatID, messageID, result)
	}
	status := strings.TrimSpace(result.Status)
	if status == "" {
		status = domain.ModerationStatusPending
	}

	if editedAtRaw := strings.TrimSpace(result.Metadata["edited_at"]); editedAtRaw != "" {
		editedAt, err := time.Parse(time.RFC3339Nano, editedAtRaw)
		if err == nil {
			if err := uc.repo.UpdateMessageModeration(ctx, chatType, chatID, messageID, editedAt, result.ModeratedText, status); err != nil {
				if errors.Is(err, domain.ErrNotFound) {
					return nil
				}
				return err
			}
			return uc.notifyModerationResult(ctx, chatType, chatID, messageID)
		}
	}

	current, err := uc.repo.GetMessage(ctx, chatType, chatID, messageID)
	if err != nil {
		if errors.Is(err, domain.ErrNotFound) {
			return nil
		}
		return err
	}
	if current == nil {
		return nil
	}
	if result.OriginalText != "" && current.Content != result.OriginalText {
		return nil
	}
	if err := uc.repo.UpdateMessageModeration(ctx, chatType, chatID, messageID, current.EditedAt, result.ModeratedText, status); err != nil {
		if errors.Is(err, domain.ErrNotFound) {
			return nil
		}
		return err
	}
	return uc.notifyModerationResult(ctx, chatType, chatID, messageID)
}

func (uc *ChatUseCase) applyAttachmentModerationResult(ctx context.Context, chatType domain.ChatType, chatID string, messageID string, result domain.ModerationResult) error {
	if uc == nil || uc.repo == nil {
		return nil
	}
	attachmentID := strings.TrimSpace(result.Metadata["attachment_id"])
	if attachmentID == "" {
		return nil
	}
	imageHash := strings.TrimSpace(result.ImageHash)

	if editedAtRaw := strings.TrimSpace(result.Metadata["edited_at"]); editedAtRaw != "" {
		if editedAt, err := time.Parse(time.RFC3339Nano, editedAtRaw); err == nil {
			if err := uc.repo.UpdateMessageAttachmentModeration(ctx, chatType, chatID, messageID, editedAt, attachmentID, result.NeedsBlur, imageHash); err == nil {
				return uc.notifyModerationResult(ctx, chatType, chatID, messageID)
			} else if !errors.Is(err, domain.ErrNotFound) {
				return err
			}
		}
	}

	current, err := uc.repo.GetMessage(ctx, chatType, chatID, messageID)
	if err != nil {
		if errors.Is(err, domain.ErrNotFound) {
			return nil
		}
		return err
	}
	if current == nil {
		return nil
	}
	attachment, ok := findAttachmentByID(current.Attachments, attachmentID)
	if !ok {
		return nil
	}
	if imageHash != "" && strings.TrimSpace(attachment.ModerationHash) != "" && strings.TrimSpace(attachment.ModerationHash) != imageHash {
		return nil
	}
	if err := uc.repo.UpdateMessageAttachmentModeration(ctx, chatType, chatID, messageID, current.EditedAt, attachmentID, result.NeedsBlur, imageHash); err != nil {
		if errors.Is(err, domain.ErrNotFound) {
			return nil
		}
		return err
	}
	return uc.notifyModerationResult(ctx, chatType, chatID, messageID)
}

func (uc *ChatUseCase) publishAttachmentModerationJobs(ctx context.Context, msg domain.Message, cause string) {
	if uc == nil || uc.moderationPublisher == nil {
		return
	}
	for _, attachment := range msg.Attachments {
		hash := strings.TrimSpace(attachment.ModerationHash)
		if attachment.Kind != domain.AttachmentKindImage || hash == "" {
			continue
		}
		job := domain.ModerationJob{
			EventID:       uuid.NewString(),
			SourceService: "chat-service",
			EntityType:    domain.ModerationEntityChatMessage,
			EntityID:      msg.ID,
			FieldName:     domain.ModerationFieldAttachment,
			PayloadType:   domain.ModerationPayloadImage,
			ImageHash:     hash,
			Cause:         cause,
			Metadata: map[string]string{
				"chat_id":       msg.ChatID,
				"chat_type":     string(msg.ChatType),
				"message_id":    msg.ID,
				"edited_at":     msg.EditedAt.Format(time.RFC3339Nano),
				"attachment_id": strings.TrimSpace(attachment.ID),
			},
			RequestedAt: time.Now().UTC(),
		}
		if err := uc.moderationPublisher.PublishModeration(ctx, job); err != nil {
			uc.log.Error().Err(err).
				Str("chat_id", msg.ChatID).
				Str("message_id", msg.ID).
				Str("attachment_id", attachment.ID).
				Msg("failed to enqueue attachment moderation job")
		}
	}
}

func findAttachmentByID(items []domain.MessageAttachment, attachmentID string) (domain.MessageAttachment, bool) {
	for _, item := range items {
		if strings.TrimSpace(item.ID) == attachmentID {
			return item, true
		}
	}
	return domain.MessageAttachment{}, false
}

func (uc *ChatUseCase) notifyModerationResult(ctx context.Context, chatType domain.ChatType, chatID string, messageID string) error {
	if uc == nil || uc.repo == nil {
		return nil
	}
	if uc.publisher == nil && uc.moderationResultHandler == nil {
		return nil
	}

	message, err := uc.repo.GetMessage(ctx, chatType, chatID, messageID)
	if err != nil {
		if errors.Is(err, domain.ErrNotFound) {
			return nil
		}
		return err
	}
	if message == nil {
		return nil
	}

	hydrated := uc.hydrateMessage(ctx, *message)
	uc.publishMessageUpdatedEvent(ctx, hydrated)
	if uc.moderationResultHandler == nil {
		return nil
	}
	uc.moderationResultHandler(hydrated)
	return nil
}

func (uc *ChatUseCase) publishMessageUpdatedEvent(ctx context.Context, msg domain.Message) {
	if uc == nil || uc.publisher == nil {
		return
	}
	evt := &chatevent.ChatEvent{
		EventId:    uuid.NewString(),
		Type:       chatevent.EventType_EVENT_TYPE_MESSAGE_UPDATED,
		ChatId:     msg.ChatID,
		ChatType:   ToProtoChatType(msg.ChatType),
		OccurredAt: timestamppb.Now(),
		Message:    ToProtoMessage(msg),
	}
	if err := uc.publisher.Publish(ctx, evt); err != nil {
		uc.log.Error().Err(err).Str("chat_id", msg.ChatID).Str("message_id", msg.ID).Msg("failed to enqueue chat message update event")
	}
}

func (uc *ChatUseCase) fillSenderFromProfile(ctx context.Context, msg *domain.Message) {
	if uc == nil || uc.profiles == nil || msg == nil {
		return
	}
	userID := strings.TrimSpace(msg.Sender.UserID)
	if userID == "" {
		return
	}
	profile, err := uc.profiles.GetUserProfile(ctx, userID)
	if err != nil || profile == nil {
		return
	}
	if strings.TrimSpace(msg.Sender.DisplayName) == "" {
		msg.Sender.DisplayName = strings.TrimSpace(profile.DisplayName)
	}
	if strings.TrimSpace(msg.Sender.AvatarURL) == "" {
		msg.Sender.AvatarURL = strings.TrimSpace(profile.AvatarURL)
	}
}

func (uc *ChatUseCase) hydrateChat(ctx context.Context, chat domain.Chat) domain.Chat {
	if uc == nil || uc.profiles == nil || len(chat.Members) == 0 {
		return chat
	}
	userIDs := make([]string, 0, len(chat.Members))
	for _, member := range chat.Members {
		if trimmed := strings.TrimSpace(member.UserID); trimmed != "" {
			userIDs = append(userIDs, trimmed)
		}
	}
	profiles := uc.loadProfiles(ctx, userIDs)
	if len(profiles) == 0 {
		return chat
	}
	out := chat
	out.Members = make([]domain.Member, 0, len(chat.Members))
	for _, member := range chat.Members {
		profile, ok := profiles[strings.TrimSpace(member.UserID)]
		if ok {
			if strings.TrimSpace(profile.DisplayName) != "" {
				member.DisplayName = strings.TrimSpace(profile.DisplayName)
			}
			if strings.TrimSpace(profile.AvatarURL) != "" {
				member.AvatarURL = strings.TrimSpace(profile.AvatarURL)
			}
		}
		out.Members = append(out.Members, member)
	}
	return out
}

func (uc *ChatUseCase) hydrateMessages(ctx context.Context, items []domain.Message) []domain.Message {
	if uc == nil || uc.profiles == nil || len(items) == 0 {
		return items
	}
	userIDs := make([]string, 0, len(items))
	for _, item := range items {
		if trimmed := strings.TrimSpace(item.Sender.UserID); trimmed != "" {
			userIDs = append(userIDs, trimmed)
		}
	}
	profiles := uc.loadProfiles(ctx, userIDs)
	if len(profiles) == 0 {
		return items
	}
	out := make([]domain.Message, 0, len(items))
	for _, item := range items {
		out = append(out, hydrateMessageSender(item, profiles))
	}
	return out
}

func (uc *ChatUseCase) hydrateMessage(ctx context.Context, item domain.Message) domain.Message {
	if uc == nil || uc.profiles == nil {
		return item
	}
	userID := strings.TrimSpace(item.Sender.UserID)
	if userID == "" {
		return item
	}
	profile, err := uc.profiles.GetUserProfile(ctx, userID)
	if err != nil || profile == nil {
		return item
	}
	return hydrateMessageSender(item, map[string]domain.UserProfile{userID: *profile})
}

func (uc *ChatUseCase) hydrateInterlocutors(ctx context.Context, items []domain.UserInterlocutor) []domain.UserInterlocutor {
	if uc == nil || uc.profiles == nil || len(items) == 0 {
		return items
	}
	userIDs := make([]string, 0, len(items))
	for _, item := range items {
		if trimmed := strings.TrimSpace(item.UserID); trimmed != "" {
			userIDs = append(userIDs, trimmed)
		}
	}
	profiles := uc.loadProfiles(ctx, userIDs)
	if len(profiles) == 0 {
		return items
	}
	out := make([]domain.UserInterlocutor, 0, len(items))
	for _, item := range items {
		profile, ok := profiles[strings.TrimSpace(item.UserID)]
		if ok {
			if strings.TrimSpace(profile.DisplayName) != "" {
				item.DisplayName = strings.TrimSpace(profile.DisplayName)
			}
			if strings.TrimSpace(profile.AvatarURL) != "" {
				item.AvatarURL = strings.TrimSpace(profile.AvatarURL)
			}
		}
		out = append(out, item)
	}
	return out
}

func (uc *ChatUseCase) loadProfiles(ctx context.Context, userIDs []string) map[string]domain.UserProfile {
	if uc == nil || uc.profiles == nil || len(userIDs) == 0 {
		return nil
	}
	profiles, err := uc.profiles.GetUserProfiles(ctx, userIDs)
	if err != nil {
		return nil
	}
	return profiles
}

func hydrateMessageSender(item domain.Message, profiles map[string]domain.UserProfile) domain.Message {
	profile, ok := profiles[strings.TrimSpace(item.Sender.UserID)]
	if !ok {
		return item
	}
	out := item
	if strings.TrimSpace(out.Sender.DisplayName) == "" {
		out.Sender.DisplayName = strings.TrimSpace(profile.DisplayName)
	}
	if strings.TrimSpace(out.Sender.AvatarURL) != strings.TrimSpace(profile.AvatarURL) && strings.TrimSpace(profile.AvatarURL) != "" {
		out.Sender.AvatarURL = strings.TrimSpace(profile.AvatarURL)
	}
	if strings.TrimSpace(out.Sender.DisplayName) == "" {
		out.Sender.DisplayName = strings.TrimSpace(out.Sender.UserID)
	}
	return out
}
