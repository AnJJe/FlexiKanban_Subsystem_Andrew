package cassandra

import (
	"context"
	"encoding/base64"
	"encoding/json"
	"errors"
	"fmt"
	"strings"
	"sync"
	"time"

	"github.com/flexi-kanban/chat-service/internal/domain"
	"github.com/flexi-kanban/chat-service/internal/ports"
	"github.com/gocql/gocql"
	"github.com/rs/zerolog"
)

var _ ports.ChatRepository = (*Repository)(nil)
var _ ports.UserProfileRepository = (*Repository)(nil)

type messageContentPayload struct {
	Content     string                     `json:"content"`
	Attachments []domain.MessageAttachment `json:"attachments,omitempty"`
	Attributes  map[string]string          `json:"attributes,omitempty"`
}

func selectMessageByChatAndIDStatement(tableName string) string {
	return fmt.Sprintf(
		"SELECT sender_data, edited_at, content, content_moderated, moderation_status, status FROM %s WHERE chat_id = ? AND id = ? LIMIT 1 ALLOW FILTERING",
		tableName,
	)
}

// Repository - реализация хранилища в Cassandra.
type Repository struct {
	// factory - фабрика сессий.
	factory *SessionFactory
	// session - текущая сессия.
	session *gocql.Session
	// mu - защита сессии.
	mu sync.RWMutex
	// log - логгер.
	log *zerolog.Logger
}

// NewRepository - создает репозиторий и пробует открыть сессию.
func NewRepository(factory *SessionFactory, log *zerolog.Logger) (*Repository, error) {
	r := &Repository{factory: factory, log: log}
	if sess, err := factory.NewSession(); err == nil {
		r.session = sess
	}
	return r, nil
}

// Close - закрывает сессию.
func (r *Repository) Close() {
	r.mu.Lock()
	defer r.mu.Unlock()
	if r.session != nil {
		r.session.Close()
		r.session = nil
	}
}

// getSession - возвращает активную сессию или создает новую.
func (r *Repository) getSession(ctx context.Context) (*gocql.Session, error) {
	r.mu.RLock()
	if r.session != nil && !r.session.Closed() {
		defer r.mu.RUnlock()
		return r.session, nil
	}
	r.mu.RUnlock()

	r.mu.Lock()
	defer r.mu.Unlock()
	if r.session != nil && !r.session.Closed() {
		return r.session, nil
	}
	sess, err := r.factory.NewSession()
	if err != nil {
		return nil, err
	}
	r.session = sess
	return r.session, nil
}

// InitializeSchema - инициализирует схему и обновляет сессию.
func (r *Repository) InitializeSchema(ctx context.Context) error {
	if err := r.factory.EnsureSchema(ctx); err != nil {
		return err
	}
	r.mu.Lock()
	if r.session != nil {
		r.session.Close()
	}
	sess, err := r.factory.NewSession()
	if err != nil {
		r.mu.Unlock()
		return err
	}
	r.session = sess
	r.mu.Unlock()
	if err := r.backfillUserChatMemberIndex(ctx, sess); err != nil {
		return err
	}
	return nil
}

// CreateChat - сохраняет метаданные чата.
func (r *Repository) CreateChat(ctx context.Context, chat domain.Chat) error {
	session, err := r.getSession(ctx)
	if err != nil {
		return err
	}

	// Проверка и преобразование ID.
	chatUUID, err := parseUUID(chat.ID)
	if err != nil {
		return fmt.Errorf("invalid chat id: %w", err)
	}

	// Подготовка соцсетей и участников.
	socialList := mapToList(chat.SocialNetwork)
	usersData, err := membersToJSONList(chat.Members)
	if err != nil {
		return err
	}
	extraJSON, err := json.Marshal(chat.Extra)
	if err != nil {
		return fmt.Errorf("marshal extra: %w", err)
	}

	keyspace := r.factory.cfg.Keyspace

	switch chat.Type {
	case domain.ChatTypeTask:
		// Чат задачи сохраняется с родителем.
		parentUUID, err := parseUUID(chat.ExternalParentID)
		if err != nil {
			return fmt.Errorf("invalid parent id: %w", err)
		}
		stmt := fmt.Sprintf("INSERT INTO %s.task_chat (id, parent, messages, id_social_network, users_data, ava_url, title, data) VALUES (?, ?, ?, ?, ?, ?, ?, ?)", keyspace)
		return session.Query(stmt, chatUUID, parentUUID, "[]", socialList, usersData, chat.AvatarURL, chat.Title, string(extraJSON)).WithContext(ctx).Exec()
	case domain.ChatTypeKanban:
		// Чат канбана.
		stmt := fmt.Sprintf("INSERT INTO %s.kanban_chat (kanban_id, recent_messages, id_social_network, users_data, ava_url, title, data) VALUES (?, ?, ?, ?, ?, ?, ?)", keyspace)
		return session.Query(stmt, chatUUID, []string{}, socialList, usersData, chat.AvatarURL, chat.Title, string(extraJSON)).WithContext(ctx).Exec()
	case domain.ChatTypeProject:
		// Чат проекта.
		stmt := fmt.Sprintf("INSERT INTO %s.project_chat (project_id, recent_messages, id_social_network, users_data, ava_url, title, data) VALUES (?, ?, ?, ?, ?, ?, ?)", keyspace)
		return session.Query(stmt, chatUUID, []string{}, socialList, usersData, chat.AvatarURL, chat.Title, string(extraJSON)).WithContext(ctx).Exec()
	case domain.ChatTypeUser:
		// Чат пользователей.
		if len(chat.Members) < 2 {
			return errors.New("user chat requires at least two members")
		}
		user1ID, err := parseUUID(chat.Members[0].UserID)
		if err != nil {
			return fmt.Errorf("invalid user1 id: %w", err)
		}
		user2ID, err := parseUUID(chat.Members[1].UserID)
		if err != nil {
			return fmt.Errorf("invalid user2 id: %w", err)
		}
		user1JSON, err := json.Marshal(chat.Members[0])
		if err != nil {
			return err
		}
		user2JSON, err := json.Marshal(chat.Members[1])
		if err != nil {
			return err
		}
		stmt := fmt.Sprintf("INSERT INTO %s.user_chat (id, app_user1_id, app_user2_id, recent_messages, id_social_network, user1_data, user2_data, ava_url, title, data) VALUES (?, ?, ?, ?, ?, ?, ?, ?, ?, ?)", keyspace)
		indexStmt := fmt.Sprintf("INSERT INTO %s.user_chat_by_member (member_user_id, chat_id, interlocutor_user_id, interlocutor_data) VALUES (?, ?, ?, ?)", keyspace)
		batch := session.NewBatch(gocql.LoggedBatch).WithContext(ctx)
		batch.Query(stmt, chatUUID, user1ID, user2ID, []string{}, socialList, string(user1JSON), string(user2JSON), chat.AvatarURL, chat.Title, string(extraJSON))
		batch.Query(indexStmt, user1ID, chatUUID, user2ID, string(user2JSON))
		batch.Query(indexStmt, user2ID, chatUUID, user1ID, string(user1JSON))
		return session.ExecuteBatch(batch)
	default:
		return domain.ErrUnknownChatType
	}
}

// GetChat - получает метаданные чата из Cassandra.
func (r *Repository) GetChat(ctx context.Context, chatType domain.ChatType, chatID string) (*domain.Chat, error) {
	session, err := r.getSession(ctx)
	if err != nil {
		return nil, err
	}
	// Проверка ID.
	chatUUID, err := parseUUID(chatID)
	if err != nil {
		return nil, fmt.Errorf("invalid chat id: %w", err)
	}
	keyspace := r.factory.cfg.Keyspace

	switch chatType {
	case domain.ChatTypeTask:
		// Читаем чат задачи.
		stmt := fmt.Sprintf("SELECT parent, messages, id_social_network, users_data, ava_url, title, data FROM %s.task_chat WHERE id = ?", keyspace)
		var parent gocql.UUID
		var messagesJSON string
		var social []string
		var users []string
		var avaURL, title, data string
		if err := session.Query(stmt, chatUUID).WithContext(ctx).Consistency(gocql.One).Scan(&parent, &messagesJSON, &social, &users, &avaURL, &title, &data); err != nil {
			if errors.Is(err, gocql.ErrNotFound) {
				return nil, domain.ErrNotFound
			}
			return nil, err
		}
		members, err := membersFromJSONList(users)
		if err != nil {
			return nil, err
		}
		extra := map[string]string{}
		if data != "" {
			_ = json.Unmarshal([]byte(data), &extra)
		}
		return &domain.Chat{
			ID:               chatID,
			Type:             chatType,
			ExternalParentID: parent.String(),
			Title:            title,
			AvatarURL:        avaURL,
			Members:          members,
			SocialNetwork:    listToMap(social),
			Extra:            extra,
		}, nil
	case domain.ChatTypeKanban:
		// Читаем чат канбана.
		stmt := fmt.Sprintf("SELECT recent_messages, id_social_network, users_data, ava_url, title, data FROM %s.kanban_chat WHERE kanban_id = ?", keyspace)
		var recent []string
		var social []string
		var users []string
		var avaURL, title, data string
		if err := session.Query(stmt, chatUUID).WithContext(ctx).Consistency(gocql.One).Scan(&recent, &social, &users, &avaURL, &title, &data); err != nil {
			if errors.Is(err, gocql.ErrNotFound) {
				return nil, domain.ErrNotFound
			}
			return nil, err
		}
		members, err := membersFromJSONList(users)
		if err != nil {
			return nil, err
		}
		extra := map[string]string{}
		if data != "" {
			_ = json.Unmarshal([]byte(data), &extra)
		}
		return &domain.Chat{
			ID:            chatID,
			Type:          chatType,
			Title:         title,
			AvatarURL:     avaURL,
			Members:       members,
			SocialNetwork: listToMap(social),
			Extra:         extra,
		}, nil
	case domain.ChatTypeProject:
		// Читаем чат проекта.
		stmt := fmt.Sprintf("SELECT recent_messages, id_social_network, users_data, ava_url, title, data FROM %s.project_chat WHERE project_id = ?", keyspace)
		var recent []string
		var social []string
		var users []string
		var avaURL, title, data string
		if err := session.Query(stmt, chatUUID).WithContext(ctx).Consistency(gocql.One).Scan(&recent, &social, &users, &avaURL, &title, &data); err != nil {
			if errors.Is(err, gocql.ErrNotFound) {
				return nil, domain.ErrNotFound
			}
			return nil, err
		}
		members, err := membersFromJSONList(users)
		if err != nil {
			return nil, err
		}
		extra := map[string]string{}
		if data != "" {
			_ = json.Unmarshal([]byte(data), &extra)
		}
		return &domain.Chat{
			ID:            chatID,
			Type:          chatType,
			Title:         title,
			AvatarURL:     avaURL,
			Members:       members,
			SocialNetwork: listToMap(social),
			Extra:         extra,
		}, nil
	case domain.ChatTypeUser:
		// Читаем пользовательский чат.
		stmt := fmt.Sprintf("SELECT app_user1_id, app_user2_id, recent_messages, id_social_network, user1_data, user2_data, ava_url, title, data FROM %s.user_chat WHERE id = ?", keyspace)
		var user1ID, user2ID gocql.UUID
		var recent []string
		var social []string
		var user1JSON, user2JSON string
		var avaURL, title, data string
		if err := session.Query(stmt, chatUUID).WithContext(ctx).Consistency(gocql.One).Scan(&user1ID, &user2ID, &recent, &social, &user1JSON, &user2JSON, &avaURL, &title, &data); err != nil {
			if errors.Is(err, gocql.ErrNotFound) {
				return nil, domain.ErrNotFound
			}
			return nil, err
		}
		members := make([]domain.Member, 0, 2)
		var member1 domain.Member
		if err := json.Unmarshal([]byte(user1JSON), &member1); err == nil {
			members = append(members, member1)
		}
		var member2 domain.Member
		if err := json.Unmarshal([]byte(user2JSON), &member2); err == nil {
			members = append(members, member2)
		}
		extra := map[string]string{}
		if data != "" {
			_ = json.Unmarshal([]byte(data), &extra)
		}
		return &domain.Chat{
			ID:            chatID,
			Type:          chatType,
			Members:       members,
			SocialNetwork: listToMap(social),
			AvatarURL:     avaURL,
			Title:         title,
			Extra:         extra,
		}, nil
	default:
		return nil, domain.ErrUnknownChatType
	}
}

// UpsertUserProfile stores the latest synced user profile snapshot.
func (r *Repository) UpsertUserProfile(ctx context.Context, profile domain.UserProfile) error {
	session, err := r.getSession(ctx)
	if err != nil {
		return err
	}
	userUUID, err := parseUUID(strings.TrimSpace(profile.UserID))
	if err != nil {
		return fmt.Errorf("invalid user id: %w", err)
	}
	updatedAt := profile.UpdatedAt
	if updatedAt.IsZero() {
		updatedAt = time.Now().UTC()
	}
	stmt := fmt.Sprintf("INSERT INTO %s.user_profile_by_id (user_id, display_name, avatar_url, email, safe_mode, updated_at) VALUES (?, ?, ?, ?, ?, ?)", r.factory.cfg.Keyspace)
	return session.Query(
		stmt,
		userUUID,
		strings.TrimSpace(profile.DisplayName),
		strings.TrimSpace(profile.AvatarURL),
		strings.TrimSpace(profile.Email),
		profile.SafeMode,
		updatedAt,
	).WithContext(ctx).Exec()
}

// GetUserProfile returns a locally synced user profile.
func (r *Repository) GetUserProfile(ctx context.Context, userID string) (*domain.UserProfile, error) {
	session, err := r.getSession(ctx)
	if err != nil {
		return nil, err
	}
	userUUID, err := parseUUID(strings.TrimSpace(userID))
	if err != nil {
		return nil, fmt.Errorf("invalid user id: %w", err)
	}
	stmt := fmt.Sprintf("SELECT display_name, avatar_url, email, safe_mode, updated_at FROM %s.user_profile_by_id WHERE user_id = ?", r.factory.cfg.Keyspace)
	var (
		profile   domain.UserProfile
		updatedAt time.Time
	)
	if err := session.Query(stmt, userUUID).WithContext(ctx).Consistency(gocql.One).Scan(
		&profile.DisplayName,
		&profile.AvatarURL,
		&profile.Email,
		&profile.SafeMode,
		&updatedAt,
	); err != nil {
		if errors.Is(err, gocql.ErrNotFound) {
			return nil, domain.ErrNotFound
		}
		return nil, err
	}
	profile.UserID = userUUID.String()
	profile.DisplayName = strings.TrimSpace(profile.DisplayName)
	profile.AvatarURL = strings.TrimSpace(profile.AvatarURL)
	profile.Email = strings.TrimSpace(profile.Email)
	profile.UpdatedAt = updatedAt.UTC()
	return &profile, nil
}

// GetUserProfiles returns multiple locally synced user profiles.
func (r *Repository) GetUserProfiles(ctx context.Context, userIDs []string) (map[string]domain.UserProfile, error) {
	profiles := make(map[string]domain.UserProfile, len(userIDs))
	seen := make(map[string]struct{}, len(userIDs))
	for _, userID := range userIDs {
		trimmed := strings.TrimSpace(userID)
		if trimmed == "" {
			continue
		}
		if _, ok := seen[trimmed]; ok {
			continue
		}
		seen[trimmed] = struct{}{}

		profile, err := r.GetUserProfile(ctx, trimmed)
		switch {
		case err == nil && profile != nil:
			profiles[trimmed] = *profile
		case errors.Is(err, domain.ErrNotFound):
			continue
		case err != nil:
			return nil, err
		}
	}
	return profiles, nil
}

// StoreMessage - сохраняет сообщение и обновляет список последних сообщений.
func (r *Repository) StoreMessage(ctx context.Context, msg domain.Message) error {
	session, err := r.getSession(ctx)
	if err != nil {
		return err
	}
	// Проверка ID чата и сообщения.
	chatUUID, err := parseUUID(msg.ChatID)
	if err != nil {
		return fmt.Errorf("invalid chat id: %w", err)
	}
	messageUUID, err := parseUUID(msg.ID)
	if err != nil {
		return fmt.Errorf("invalid message id: %w", err)
	}
	senderUUID := gocql.UUID{}
	if msg.Sender.UserID != "" {
		if senderUUID, err = parseUUID(msg.Sender.UserID); err != nil {
			return fmt.Errorf("invalid sender id: %w", err)
		}
	}

	// Сериализуем пейлоад.
	senderJSON, err := json.Marshal(msg.Sender)
	if err != nil {
		return fmt.Errorf("marshal sender: %w", err)
	}
	contentJSON, err := json.Marshal(messageContentPayload{
		Content:     msg.Content,
		Attachments: msg.Attachments,
		Attributes:  msg.Attributes,
	})
	if err != nil {
		return fmt.Errorf("marshal content: %w", err)
	}
	statusJSON, err := json.Marshal(msg.Status)
	if err != nil {
		return fmt.Errorf("marshal status: %w", err)
	}

	keyspace := r.factory.cfg.Keyspace

	tableName, err := messageTableName(keyspace, msg.ChatType)
	if err != nil {
		return err
	}
	updateStmt := ""
	switch msg.ChatType {
	case domain.ChatTypeTask:
		updateStmt = fmt.Sprintf("UPDATE %s.task_chat SET messages = ? WHERE id = ?", keyspace)
	case domain.ChatTypeKanban:
		updateStmt = fmt.Sprintf("UPDATE %s.kanban_chat SET recent_messages = recent_messages + ? WHERE kanban_id = ?", keyspace)
	case domain.ChatTypeProject:
		updateStmt = fmt.Sprintf("UPDATE %s.project_chat SET recent_messages = recent_messages + ? WHERE project_id = ?", keyspace)
	case domain.ChatTypeUser:
		updateStmt = fmt.Sprintf("UPDATE %s.user_chat SET recent_messages = recent_messages + ? WHERE id = ?", keyspace)
	}

	// Вставляем сообщение.
	insertStmt := fmt.Sprintf("INSERT INTO %s (chat_id, edited_at, id, sender_id, sender_data, content, content_moderated, moderation_status, status) VALUES (?, ?, ?, ?, ?, ?, ?, ?, ?)", tableName)
	if err := session.Query(insertStmt, chatUUID, msg.EditedAt, messageUUID, senderUUID, string(senderJSON), string(contentJSON), nil, domain.ModerationStatusPending, string(statusJSON)).WithContext(ctx).Exec(); err != nil {
		return err
	}

	// Обновляем снимок последних сообщений.
	if updateStmt != "" {
		snapshot := []string{string(contentJSON)}
		if msg.ChatType == domain.ChatTypeTask {
			merged, err := r.mergeTaskMessages(ctx, session, chatUUID, string(contentJSON))
			if err != nil {
				r.log.Error().Err(err).Msg("failed to update task message snapshot")
			} else {
				if err := session.Query(updateStmt, merged, chatUUID).WithContext(ctx).Exec(); err != nil {
					r.log.Error().Err(err).Msg("failed to persist task chat message snapshot")
				}
			}
		} else {
			if err := session.Query(updateStmt, snapshot, chatUUID).WithContext(ctx).Exec(); err != nil {
				r.log.Error().Err(err).Msg("failed to append recent messages snapshot")
			}
		}
	}

	return nil
}

// GetMessage - возвращает одно сообщение внутри чата.
func (r *Repository) GetMessage(ctx context.Context, chatType domain.ChatType, chatID string, messageID string) (*domain.Message, error) {
	session, err := r.getSession(ctx)
	if err != nil {
		return nil, err
	}
	chatUUID, err := parseUUID(chatID)
	if err != nil {
		return nil, fmt.Errorf("invalid chat id: %w", err)
	}
	messageUUID, err := parseUUID(messageID)
	if err != nil {
		return nil, fmt.Errorf("invalid message id: %w", err)
	}
	keyspace := r.factory.cfg.Keyspace
	tableName, err := messageTableName(keyspace, chatType)
	if err != nil {
		return nil, err
	}

	var senderJSON, contentJSON, contentModeratedJSON, moderationStatus, statusJSON string
	var editedAt time.Time
	selectStmt := selectMessageByChatAndIDStatement(tableName)
	if err := session.Query(selectStmt, chatUUID, messageUUID).WithContext(ctx).Consistency(gocql.One).Scan(&senderJSON, &editedAt, &contentJSON, &contentModeratedJSON, &moderationStatus, &statusJSON); err != nil {
		if errors.Is(err, gocql.ErrNotFound) {
			return nil, domain.ErrNotFound
		}
		return nil, err
	}

	var sender domain.MessageSender
	_ = json.Unmarshal([]byte(senderJSON), &sender)
	content := decodeMessageContent(contentJSON)
	var moderatedContent map[string]string
	if strings.TrimSpace(contentModeratedJSON) != "" {
		_ = json.Unmarshal([]byte(contentModeratedJSON), &moderatedContent)
	}
	var status string
	_ = json.Unmarshal([]byte(statusJSON), &status)

	var moderatedContentPtr *string
	if moderatedContent != nil && strings.TrimSpace(moderatedContent["content"]) != "" {
		value := moderatedContent["content"]
		moderatedContentPtr = &value
	}

	return &domain.Message{
		ID:               messageID,
		ChatID:           chatID,
		ChatType:         chatType,
		Sender:           sender,
		EditedAt:         editedAt,
		Content:          content.Content,
		Attachments:      content.Attachments,
		ModeratedContent: moderatedContentPtr,
		ModerationStatus: moderationStatus,
		Status:           status,
		Attributes:       content.Attributes,
	}, nil
}

// ReplaceMessage - сохраняет новую версию сообщения и удаляет старую.
func (r *Repository) ReplaceMessage(ctx context.Context, previous domain.Message, updated domain.Message) error {
	session, err := r.getSession(ctx)
	if err != nil {
		return err
	}
	if previous.ChatID != updated.ChatID || previous.ID != updated.ID || previous.ChatType != updated.ChatType {
		return errors.New("message identity mismatch")
	}

	chatUUID, err := parseUUID(updated.ChatID)
	if err != nil {
		return fmt.Errorf("invalid chat id: %w", err)
	}
	messageUUID, err := parseUUID(updated.ID)
	if err != nil {
		return fmt.Errorf("invalid message id: %w", err)
	}

	senderUUID := gocql.UUID{}
	if updated.Sender.UserID != "" {
		if senderUUID, err = parseUUID(updated.Sender.UserID); err != nil {
			return fmt.Errorf("invalid sender id: %w", err)
		}
	}

	senderJSON, err := json.Marshal(updated.Sender)
	if err != nil {
		return fmt.Errorf("marshal sender: %w", err)
	}
	contentJSON, err := json.Marshal(messageContentPayload{
		Content:     updated.Content,
		Attachments: updated.Attachments,
		Attributes:  updated.Attributes,
	})
	if err != nil {
		return fmt.Errorf("marshal content: %w", err)
	}
	statusJSON, err := json.Marshal(updated.Status)
	if err != nil {
		return fmt.Errorf("marshal status: %w", err)
	}

	var moderatedJSON any
	if updated.ModeratedContent != nil {
		encoded, marshalErr := json.Marshal(map[string]any{"content": *updated.ModeratedContent})
		if marshalErr != nil {
			return marshalErr
		}
		moderatedJSON = string(encoded)
	}

	keyspace := r.factory.cfg.Keyspace
	tableName, err := messageTableName(keyspace, updated.ChatType)
	if err != nil {
		return err
	}

	insertStmt := fmt.Sprintf("INSERT INTO %s (chat_id, edited_at, id, sender_id, sender_data, content, content_moderated, moderation_status, status) VALUES (?, ?, ?, ?, ?, ?, ?, ?, ?)", tableName)
	deleteStmt := fmt.Sprintf("DELETE FROM %s WHERE chat_id = ? AND edited_at = ? AND id = ?", tableName)

	batch := session.NewBatch(gocql.LoggedBatch).WithContext(ctx)
	batch.Query(insertStmt, chatUUID, updated.EditedAt, messageUUID, senderUUID, string(senderJSON), string(contentJSON), moderatedJSON, updated.ModerationStatus, string(statusJSON))
	batch.Query(deleteStmt, chatUUID, previous.EditedAt, messageUUID)
	return session.ExecuteBatch(batch)
}

// ListMessages - возвращает сообщения с пагинацией.
func (r *Repository) ListMessages(ctx context.Context, chatType domain.ChatType, chatID string, limit int, pagingToken string) ([]domain.Message, string, error) {
	session, err := r.getSession(ctx)
	if err != nil {
		return nil, "", err
	}
	// Проверка ID чата.
	chatUUID, err := parseUUID(chatID)
	if err != nil {
		return nil, "", fmt.Errorf("invalid chat id: %w", err)
	}
	keyspace := r.factory.cfg.Keyspace

	tableName, err := messageTableName(keyspace, chatType)
	if err != nil {
		return nil, "", err
	}

	// Пагинация Cassandra.
	query := session.Query(fmt.Sprintf("SELECT id, sender_id, sender_data, edited_at, content, content_moderated, moderation_status, status FROM %s WHERE chat_id = ?", tableName), chatUUID).WithContext(ctx).PageSize(limit)
	if pagingToken != "" {
		if state, err := decodePagingToken(pagingToken); err == nil {
			query = query.PageState(state)
		}
	}

	iter := query.Iter()

	messages := make([]domain.Message, 0, limit)
	var msgID, senderID gocql.UUID
	var senderJSON, contentJSON, contentModeratedJSON, moderationStatus, statusJSON string
	var editedAt time.Time

	for iter.Scan(&msgID, &senderID, &senderJSON, &editedAt, &contentJSON, &contentModeratedJSON, &moderationStatus, &statusJSON) {
		var sender domain.MessageSender
		_ = json.Unmarshal([]byte(senderJSON), &sender)
		content := decodeMessageContent(contentJSON)
		var moderatedContent map[string]string
		if strings.TrimSpace(contentModeratedJSON) != "" {
			_ = json.Unmarshal([]byte(contentModeratedJSON), &moderatedContent)
		}
		var status string
		_ = json.Unmarshal([]byte(statusJSON), &status)
		var moderatedContentPtr *string
		if moderatedContent != nil && strings.TrimSpace(moderatedContent["content"]) != "" {
			value := moderatedContent["content"]
			moderatedContentPtr = &value
		}
		messages = append(messages, domain.Message{
			ID:               msgID.String(),
			ChatID:           chatID,
			ChatType:         chatType,
			Sender:           sender,
			EditedAt:         editedAt,
			Content:          content.Content,
			Attachments:      content.Attachments,
			ModeratedContent: moderatedContentPtr,
			ModerationStatus: moderationStatus,
			Status:           status,
			Attributes:       content.Attributes,
		})
	}

	state := iter.PageState()
	if err := iter.Close(); err != nil {
		return nil, "", err
	}

	nextToken := ""
	if len(state) > 0 {
		nextToken = encodePagingToken(state)
	}

	return messages, nextToken, nil
}

// ListUserInterlocutors - возвращает собеседников пользователя по user-чатам.
func (r *Repository) ListUserInterlocutors(ctx context.Context, ownerUserID string) ([]domain.UserInterlocutor, error) {
	session, err := r.getSession(ctx)
	if err != nil {
		return nil, err
	}
	ownerUUID, err := parseUUID(strings.TrimSpace(ownerUserID))
	if err != nil {
		return nil, fmt.Errorf("invalid owner user id: %w", err)
	}

	items := make(map[string]domain.UserInterlocutor)
	keyspace := r.factory.cfg.Keyspace
	stmt := fmt.Sprintf("SELECT chat_id, interlocutor_user_id, interlocutor_data FROM %s.user_chat_by_member WHERE member_user_id = ?", keyspace)
	iter := session.Query(stmt, ownerUUID).WithContext(ctx).PageSize(200).Iter()

	var chatUUID, interlocutorUUID gocql.UUID
	var interlocutorJSON string
	for iter.Scan(&chatUUID, &interlocutorUUID, &interlocutorJSON) {
		item, itemErr := decodeUserInterlocutor(chatUUID, interlocutorUUID, interlocutorJSON)
		if itemErr != nil {
			r.log.Warn().Err(itemErr).Str("chat_id", chatUUID.String()).Msg("failed to decode interlocutor index row")
			continue
		}
		items[item.ChatID] = item
	}
	if err := iter.Close(); err != nil {
		return nil, err
	}

	legacyItems, err := r.listLegacyUserInterlocutors(ctx, session, ownerUUID)
	if err != nil {
		return nil, err
	}
	for _, item := range legacyItems {
		items[item.ChatID] = item
	}

	out := make([]domain.UserInterlocutor, 0, len(items))
	for _, item := range items {
		out = append(out, item)
	}
	return out, nil
}

// mergeTaskMessages - обновляет снимок для чата задачи.
func (r *Repository) mergeTaskMessages(ctx context.Context, session *gocql.Session, chatID gocql.UUID, latest string) (string, error) {
	keyspace := r.factory.cfg.Keyspace
	stmt := fmt.Sprintf("SELECT messages FROM %s.task_chat WHERE id = ?", keyspace)
	var existing string
	if err := session.Query(stmt, chatID).WithContext(ctx).Consistency(gocql.One).Scan(&existing); err != nil {
		if errors.Is(err, gocql.ErrNotFound) {
			return fmt.Sprintf("[%s]", latest), nil
		}
		return "", err
	}
	if existing == "" {
		return fmt.Sprintf("[%s]", latest), nil
	}
	if existing == "[]" {
		return fmt.Sprintf("[%s]", latest), nil
	}
	// Наивное добавление, сохраняющее JSON синтаксис.
	if existing[len(existing)-1] == ']' {
		return existing[:len(existing)-1] + "," + latest + "]", nil
	}
	return existing, nil
}

func (r *Repository) backfillUserChatMemberIndex(ctx context.Context, session *gocql.Session) error {
	if session == nil {
		return nil
	}
	keyspace := r.factory.cfg.Keyspace
	stmt := fmt.Sprintf("SELECT id, app_user1_id, app_user2_id, user1_data, user2_data FROM %s.user_chat", keyspace)
	iter := session.Query(stmt).WithContext(ctx).PageSize(200).Iter()

	var chatUUID, user1ID, user2ID gocql.UUID
	var user1JSON, user2JSON string
	for iter.Scan(&chatUUID, &user1ID, &user2ID, &user1JSON, &user2JSON) {
		user1 := decodeMemberWithFallback(user1JSON, user1ID)
		user2 := decodeMemberWithFallback(user2JSON, user2ID)
		if err := r.storeUserChatMemberIndex(ctx, session, user1ID, chatUUID, user2ID, user2); err != nil {
			return err
		}
		if err := r.storeUserChatMemberIndex(ctx, session, user2ID, chatUUID, user1ID, user1); err != nil {
			return err
		}
	}
	return iter.Close()
}

func (r *Repository) listLegacyUserInterlocutors(ctx context.Context, session *gocql.Session, ownerUUID gocql.UUID) ([]domain.UserInterlocutor, error) {
	if session == nil {
		return nil, nil
	}
	keyspace := r.factory.cfg.Keyspace
	items := make(map[string]domain.UserInterlocutor)
	type legacyQuery struct {
		stmt               string
		counterpartIsUser2 bool
	}
	queries := []legacyQuery{
		{
			stmt:               fmt.Sprintf("SELECT id, app_user1_id, app_user2_id, user1_data, user2_data FROM %s.user_chat WHERE app_user1_id = ? ALLOW FILTERING", keyspace),
			counterpartIsUser2: true,
		},
		{
			stmt:               fmt.Sprintf("SELECT id, app_user1_id, app_user2_id, user1_data, user2_data FROM %s.user_chat WHERE app_user2_id = ? ALLOW FILTERING", keyspace),
			counterpartIsUser2: false,
		},
	}

	for _, query := range queries {
		iter := session.Query(query.stmt, ownerUUID).WithContext(ctx).PageSize(200).Iter()
		var chatUUID, user1ID, user2ID gocql.UUID
		var user1JSON, user2JSON string
		for iter.Scan(&chatUUID, &user1ID, &user2ID, &user1JSON, &user2JSON) {
			counterpartID := user1ID
			counterpart := decodeMemberWithFallback(user1JSON, user1ID)
			if query.counterpartIsUser2 {
				counterpartID = user2ID
				counterpart = decodeMemberWithFallback(user2JSON, user2ID)
			}
			item := domain.UserInterlocutor{
				ChatID:      chatUUID.String(),
				UserID:      strings.TrimSpace(counterpart.UserID),
				Role:        strings.TrimSpace(counterpart.Role),
				DisplayName: strings.TrimSpace(counterpart.DisplayName),
				AvatarURL:   strings.TrimSpace(counterpart.AvatarURL),
			}
			items[item.ChatID] = item
			r.storeUserChatMemberIndexBestEffort(ctx, session, ownerUUID, chatUUID, counterpartID, counterpart)
		}
		if err := iter.Close(); err != nil {
			return nil, err
		}
	}

	out := make([]domain.UserInterlocutor, 0, len(items))
	for _, item := range items {
		out = append(out, item)
	}
	return out, nil
}

func decodeUserInterlocutor(chatUUID, interlocutorUUID gocql.UUID, raw string) (domain.UserInterlocutor, error) {
	member := decodeMemberWithFallback(raw, interlocutorUUID)
	return domain.UserInterlocutor{
		ChatID:      chatUUID.String(),
		UserID:      strings.TrimSpace(member.UserID),
		Role:        strings.TrimSpace(member.Role),
		DisplayName: strings.TrimSpace(member.DisplayName),
		AvatarURL:   strings.TrimSpace(member.AvatarURL),
	}, nil
}

func decodeMemberWithFallback(raw string, fallbackID gocql.UUID) domain.Member {
	member := domain.Member{}
	if strings.TrimSpace(raw) != "" {
		_ = json.Unmarshal([]byte(raw), &member)
	}
	if strings.TrimSpace(member.UserID) == "" && fallbackID != (gocql.UUID{}) {
		member.UserID = fallbackID.String()
	}
	return member
}

func (r *Repository) storeUserChatMemberIndex(ctx context.Context, session *gocql.Session, memberUserID, chatUUID, interlocutorUserID gocql.UUID, interlocutor domain.Member) error {
	if session == nil {
		return nil
	}
	if strings.TrimSpace(interlocutor.UserID) == "" && interlocutorUserID != (gocql.UUID{}) {
		interlocutor.UserID = interlocutorUserID.String()
	}
	payload, err := json.Marshal(interlocutor)
	if err != nil {
		return err
	}
	stmt := fmt.Sprintf("INSERT INTO %s.user_chat_by_member (member_user_id, chat_id, interlocutor_user_id, interlocutor_data) VALUES (?, ?, ?, ?)", r.factory.cfg.Keyspace)
	return session.Query(stmt, memberUserID, chatUUID, interlocutorUserID, string(payload)).WithContext(ctx).Exec()
}

func (r *Repository) storeUserChatMemberIndexBestEffort(ctx context.Context, session *gocql.Session, memberUserID, chatUUID, interlocutorUserID gocql.UUID, interlocutor domain.Member) {
	if err := r.storeUserChatMemberIndex(ctx, session, memberUserID, chatUUID, interlocutorUserID, interlocutor); err != nil {
		r.log.Warn().Err(err).Str("chat_id", chatUUID.String()).Msg("failed to persist user chat member index")
	}
}

// mapToList - преобразует карту в список строк.
func mapToList(m map[string]string) []string {
	if len(m) == 0 {
		return []string{}
	}
	out := make([]string, 0, len(m))
	for k, v := range m {
		out = append(out, fmt.Sprintf("%s:%s", k, v))
	}
	return out
}

// listToMap - преобразует список в карту.
func listToMap(list []string) map[string]string {
	result := make(map[string]string, len(list))
	for _, item := range list {
		parts := strings.SplitN(item, ":", 2)
		if len(parts) == 2 {
			result[parts[0]] = parts[1]
		}
	}
	return result
}

// membersToJSONList - сериализует участников в список JSON строк.
func membersToJSONList(members []domain.Member) ([]string, error) {
	if len(members) == 0 {
		return []string{}, nil
	}
	out := make([]string, 0, len(members))
	for _, m := range members {
		b, err := json.Marshal(m)
		if err != nil {
			return nil, err
		}
		out = append(out, string(b))
	}
	return out, nil
}

// membersFromJSONList - десериализует список JSON в участников.
func membersFromJSONList(list []string) ([]domain.Member, error) {
	if len(list) == 0 {
		return []domain.Member{}, nil
	}
	out := make([]domain.Member, 0, len(list))
	for _, item := range list {
		var member domain.Member
		if err := json.Unmarshal([]byte(item), &member); err != nil {
			return nil, err
		}
		out = append(out, member)
	}
	return out, nil
}

// parseUUID - преобразует строку в gocql.UUID.
func parseUUID(id string) (gocql.UUID, error) {
	if id == "" {
		return gocql.UUID{}, errors.New("empty uuid")
	}
	return gocql.ParseUUID(id)
}

// encodePagingToken - кодирует токен пагинации в base64.
func encodePagingToken(state []byte) string {
	if len(state) == 0 {
		return ""
	}
	return base64.StdEncoding.EncodeToString(state)
}

// decodePagingToken - декодирует токен пагинации из base64.
func decodePagingToken(token string) ([]byte, error) {
	return base64.StdEncoding.DecodeString(token)
}

func decodeMessageContent(raw string) messageContentPayload {
	out := messageContentPayload{}
	if strings.TrimSpace(raw) == "" {
		return out
	}
	if err := json.Unmarshal([]byte(raw), &out); err == nil {
		if out.Content != "" || out.Attachments != nil || out.Attributes != nil {
			return out
		}
	}
	legacy := map[string]string{}
	if err := json.Unmarshal([]byte(raw), &legacy); err == nil {
		out.Content = legacy["content"]
	}
	return out
}

func (r *Repository) UpdateMessageModeration(ctx context.Context, chatType domain.ChatType, chatID string, messageID string, editedAt time.Time, moderatedContent string, moderationStatus string) error {
	session, err := r.getSession(ctx)
	if err != nil {
		return err
	}
	keyspace := r.factory.cfg.Keyspace
	tableName, err := messageTableName(keyspace, chatType)
	if err != nil {
		return err
	}
	chatUUID, err := parseUUID(chatID)
	if err != nil {
		return fmt.Errorf("invalid chat id: %w", err)
	}
	messageUUID, err := parseUUID(messageID)
	if err != nil {
		return fmt.Errorf("invalid message id: %w", err)
	}
	var existingMessageID gocql.UUID
	selectStmt := fmt.Sprintf("SELECT id FROM %s WHERE chat_id = ? AND edited_at = ? AND id = ? LIMIT 1", tableName)
	if err := session.Query(selectStmt, chatUUID, editedAt, messageUUID).WithContext(ctx).Consistency(gocql.One).Scan(&existingMessageID); err != nil {
		if errors.Is(err, gocql.ErrNotFound) {
			return domain.ErrNotFound
		}
		return err
	}
	moderatedJSON, err := json.Marshal(map[string]any{"content": moderatedContent})
	if err != nil {
		return err
	}
	updateStmt := fmt.Sprintf("UPDATE %s SET content_moderated = ?, moderation_status = ? WHERE chat_id = ? AND edited_at = ? AND id = ?", tableName)
	return session.Query(updateStmt, string(moderatedJSON), moderationStatus, chatUUID, editedAt, messageUUID).WithContext(ctx).Exec()
}

func (r *Repository) UpdateMessageAttachmentModeration(ctx context.Context, chatType domain.ChatType, chatID string, messageID string, editedAt time.Time, attachmentID string, needsBlur bool, imageHash string) error {
	session, err := r.getSession(ctx)
	if err != nil {
		return err
	}
	keyspace := r.factory.cfg.Keyspace
	tableName, err := messageTableName(keyspace, chatType)
	if err != nil {
		return err
	}
	chatUUID, err := parseUUID(chatID)
	if err != nil {
		return fmt.Errorf("invalid chat id: %w", err)
	}
	messageUUID, err := parseUUID(messageID)
	if err != nil {
		return fmt.Errorf("invalid message id: %w", err)
	}

	var contentJSON string
	selectStmt := fmt.Sprintf("SELECT content FROM %s WHERE chat_id = ? AND edited_at = ? AND id = ? LIMIT 1", tableName)
	if err := session.Query(selectStmt, chatUUID, editedAt, messageUUID).WithContext(ctx).Consistency(gocql.One).Scan(&contentJSON); err != nil {
		if errors.Is(err, gocql.ErrNotFound) {
			return domain.ErrNotFound
		}
		return err
	}

	content := decodeMessageContent(contentJSON)
	found := false
	for idx := range content.Attachments {
		if strings.TrimSpace(content.Attachments[idx].ID) != strings.TrimSpace(attachmentID) {
			continue
		}
		if strings.TrimSpace(imageHash) != "" && strings.TrimSpace(content.Attachments[idx].ModerationHash) != "" && strings.TrimSpace(content.Attachments[idx].ModerationHash) != strings.TrimSpace(imageHash) {
			return domain.ErrNotFound
		}
		content.Attachments[idx].NeedsBlur = needsBlur
		content.Attachments[idx].ModerationPending = false
		found = true
		break
	}
	if !found {
		return domain.ErrNotFound
	}

	updatedJSON, err := json.Marshal(content)
	if err != nil {
		return err
	}
	updateStmt := fmt.Sprintf("UPDATE %s SET content = ? WHERE chat_id = ? AND edited_at = ? AND id = ?", tableName)
	return session.Query(updateStmt, string(updatedJSON), chatUUID, editedAt, messageUUID).WithContext(ctx).Exec()
}

func messageTableName(keyspace string, chatType domain.ChatType) (string, error) {
	switch chatType {
	case domain.ChatTypeTask:
		return fmt.Sprintf("%s.task_chat_messages", keyspace), nil
	case domain.ChatTypeKanban:
		return fmt.Sprintf("%s.kanban_chat_messages", keyspace), nil
	case domain.ChatTypeProject:
		return fmt.Sprintf("%s.project_chat_messages", keyspace), nil
	case domain.ChatTypeUser:
		return fmt.Sprintf("%s.user_chat_messages", keyspace), nil
	default:
		return "", domain.ErrUnknownChatType
	}
}
