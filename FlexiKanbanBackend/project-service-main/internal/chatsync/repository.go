package chatsync

import (
	"context"
	"database/sql"
	"encoding/json"
	"fmt"
	"strings"

	"github.com/google/uuid"
	"github.com/lib/pq"
	"project-service-main/internal/domain"
)

// ChatMetadata holds a minimal snapshot of chat metadata for synchronization.
type ChatMetadata struct {
	PGID      uuid.UUID
	ChatID    string
	ChatType  domain.ChatType
	Title     string
	AvatarURL string
	Members   []MemberSnapshot
}

// ChatMapping links external chat identifiers with Postgres entities.
type ChatMapping struct {
	PGID           uuid.UUID
	ExternalChatID string
	ExternalDBType string
	ShardID        string
	LinkType       LinkType
	SyncStatus     string
	Meta           map[string]string
}

// ChatLinkRef references project entities linked to a chat.
type ChatLinkRef struct {
	ChatType  domain.ChatType
	ProjectID uuid.UUID
	BoardID   *uuid.UUID
	TaskID    *uuid.UUID
}

// Repository persists synchronized chat metadata into Postgres.
type Repository struct {
	db *sql.DB
}

func NewRepository(db *sql.DB) *Repository {
	return &Repository{db: db}
}

func (r *Repository) UpsertChatMetadata(ctx context.Context, meta ChatMetadata) error {
	if meta.PGID == uuid.Nil {
		return fmt.Errorf("pg id is required")
	}
	recent := "[]"
	title := strings.TrimSpace(meta.Title)
	avatar := strings.TrimSpace(meta.AvatarURL)
	members, err := membersToJSON(meta.Members)
	if err != nil {
		return err
	}

	switch meta.ChatType {
	case domain.ChatTypeProject:
		_, err = r.db.ExecContext(ctx, `
            INSERT INTO project_chat_postgres (project_id, recent_messages, users_data, ava_url, title)
            VALUES ($1, $2::jsonb, $3::jsonb[], $4, $5)
            ON CONFLICT (project_id) DO UPDATE
            SET users_data = EXCLUDED.users_data,
                ava_url = EXCLUDED.ava_url,
                title = EXCLUDED.title
        `, meta.PGID, recent, pq.Array(members), avatar, title)
	case domain.ChatTypeKanban:
		_, err = r.db.ExecContext(ctx, `
            INSERT INTO kanban_chat_postgres (kanban_id, recent_messages, users_data, ava_url, title)
            VALUES ($1, $2::jsonb, $3::jsonb[], $4, $5)
            ON CONFLICT (kanban_id) DO UPDATE
            SET users_data = EXCLUDED.users_data,
                ava_url = EXCLUDED.ava_url,
                title = EXCLUDED.title
        `, meta.PGID, recent, pq.Array(members), avatar, title)
	case domain.ChatTypeTask:
		_, err = r.db.ExecContext(ctx, `
            INSERT INTO task_chat_postgres (task_id, recent_messages, users_data, ava_url, title)
            VALUES ($1, $2::jsonb, $3::jsonb[], $4, $5)
            ON CONFLICT (task_id) DO UPDATE
            SET users_data = EXCLUDED.users_data,
                ava_url = EXCLUDED.ava_url,
                title = EXCLUDED.title
        `, meta.PGID, recent, pq.Array(members), avatar, title)
	case domain.ChatTypeUser:
		if len(meta.Members) < 2 {
			return fmt.Errorf("user chat requires at least 2 members")
		}
		user1ID, err := uuid.Parse(strings.TrimSpace(meta.Members[0].UserID))
		if err != nil {
			return fmt.Errorf("invalid user1 id: %w", err)
		}
		user2ID, err := uuid.Parse(strings.TrimSpace(meta.Members[1].UserID))
		if err != nil {
			return fmt.Errorf("invalid user2 id: %w", err)
		}
		user1JSON, err := json.Marshal(meta.Members[0])
		if err != nil {
			return fmt.Errorf("marshal user1: %w", err)
		}
		user2JSON, err := json.Marshal(meta.Members[1])
		if err != nil {
			return fmt.Errorf("marshal user2: %w", err)
		}
		_, err = r.db.ExecContext(ctx, `
            INSERT INTO user_chat_postgres (id, app_user1_id, app_user2_id, recent_messages, user1_data, user2_data, ava_url, title)
            VALUES ($1, $2, $3, $4::jsonb, $5::jsonb, $6::jsonb, $7, $8)
            ON CONFLICT (id) DO UPDATE
            SET app_user1_id = EXCLUDED.app_user1_id,
                app_user2_id = EXCLUDED.app_user2_id,
                user1_data = EXCLUDED.user1_data,
                user2_data = EXCLUDED.user2_data,
                ava_url = EXCLUDED.ava_url,
                title = EXCLUDED.title
        `, meta.PGID, user1ID, user2ID, recent, string(user1JSON), string(user2JSON), avatar, title)
	default:
		return fmt.Errorf("unsupported chat type: %s", meta.ChatType)
	}

	if err != nil {
		return fmt.Errorf("upsert chat metadata: %w", err)
	}
	return nil
}

func (r *Repository) AppendRecentMessage(ctx context.Context, linkType LinkType, pgID uuid.UUID, msg MessageSnapshot, limit int) error {
	if pgID == uuid.Nil {
		return fmt.Errorf("pg id is required")
	}
	if limit <= 0 {
		limit = 20
	}
	table, idColumn, err := linkType.Table()
	if err != nil {
		return err
	}
	payload, err := json.Marshal([]MessageSnapshot{msg})
	if err != nil {
		return fmt.Errorf("marshal message: %w", err)
	}
	query := fmt.Sprintf(`
        UPDATE %s
        SET recent_messages = (
            SELECT COALESCE(jsonb_agg(elem ORDER BY ord), '[]'::jsonb)
            FROM (
                SELECT elem, ord
                FROM jsonb_array_elements(COALESCE(recent_messages, '[]'::jsonb) || $2::jsonb) WITH ORDINALITY AS t(elem, ord)
                ORDER BY ord DESC
                LIMIT $3
            ) s
        )
        WHERE %s = $1
    `, table, idColumn)
	if _, err := r.db.ExecContext(ctx, query, pgID, string(payload), limit); err != nil {
		return fmt.Errorf("append recent message: %w", err)
	}
	return nil
}

func (r *Repository) UpsertMapping(ctx context.Context, mapping ChatMapping) error {
	if mapping.PGID == uuid.Nil {
		return fmt.Errorf("pg id is required")
	}
	if strings.TrimSpace(mapping.ExternalChatID) == "" {
		return fmt.Errorf("external chat id is required")
	}
	if strings.TrimSpace(mapping.ExternalDBType) == "" {
		mapping.ExternalDBType = "cassandra"
	}
	if strings.TrimSpace(mapping.ShardID) == "" {
		mapping.ShardID = "default"
	}
	if strings.TrimSpace(mapping.SyncStatus) == "" {
		mapping.SyncStatus = "synced"
	}

	var metaJSON any
	if len(mapping.Meta) > 0 {
		payload, err := json.Marshal(mapping.Meta)
		if err != nil {
			return fmt.Errorf("marshal mapping meta: %w", err)
		}
		metaJSON = string(payload)
	}

	_, err := r.db.ExecContext(ctx, `
        INSERT INTO chat_data_mapping (pg_id, external_chat_id, external_db_type, shard_id, link_type, sync_status, meta, updated_at)
        VALUES ($1, $2, $3, $4, $5, $6, $7::jsonb, NOW())
        ON CONFLICT (pg_id) DO UPDATE
        SET external_chat_id = EXCLUDED.external_chat_id,
            external_db_type = EXCLUDED.external_db_type,
            shard_id = EXCLUDED.shard_id,
            link_type = EXCLUDED.link_type,
            sync_status = EXCLUDED.sync_status,
            meta = EXCLUDED.meta,
            updated_at = NOW()
    `, mapping.PGID, mapping.ExternalChatID, mapping.ExternalDBType, mapping.ShardID, mapping.LinkType, mapping.SyncStatus, metaJSON)
	if err != nil {
		return fmt.Errorf("upsert chat mapping: %w", err)
	}
	return nil
}

func (r *Repository) GetMappingByChatID(ctx context.Context, chatID string) (*ChatMapping, error) {
	trimmed := strings.TrimSpace(chatID)
	if trimmed == "" {
		return nil, fmt.Errorf("chat id is required")
	}
	row := r.db.QueryRowContext(ctx, `
        SELECT pg_id, link_type, external_db_type, shard_id, sync_status, meta
        FROM chat_data_mapping
        WHERE external_chat_id = $1
        LIMIT 1
    `, trimmed)

	var pgID uuid.UUID
	var linkTypeRaw, externalDB, shard, status string
	var metaRaw sql.NullString
	if err := row.Scan(&pgID, &linkTypeRaw, &externalDB, &shard, &status, &metaRaw); err != nil {
		if err == sql.ErrNoRows {
			return nil, nil
		}
		return nil, fmt.Errorf("load chat mapping: %w", err)
	}
	linkType, err := ParseLinkType(linkTypeRaw)
	if err != nil {
		return nil, err
	}
	mapping := &ChatMapping{
		PGID:           pgID,
		ExternalChatID: trimmed,
		ExternalDBType: externalDB,
		ShardID:        shard,
		LinkType:       linkType,
		SyncStatus:     status,
	}
	if metaRaw.Valid {
		var meta map[string]string
		if err := json.Unmarshal([]byte(metaRaw.String), &meta); err == nil {
			mapping.Meta = meta
		}
	}
	return mapping, nil
}

func (r *Repository) GetChatLink(ctx context.Context, chatID string) (*ChatLinkRef, error) {
	trimmed := strings.TrimSpace(chatID)
	if trimmed == "" {
		return nil, fmt.Errorf("chat id is required")
	}
	row := r.db.QueryRowContext(ctx, `
        SELECT chat_type, project_id, board_id, task_id
        FROM chat_link
        WHERE chat_id = $1
        LIMIT 1
    `, trimmed)
	var chatTypeRaw string
	var projectID uuid.UUID
	var boardID, taskID uuid.NullUUID
	if err := row.Scan(&chatTypeRaw, &projectID, &boardID, &taskID); err != nil {
		if err == sql.ErrNoRows {
			return nil, nil
		}
		return nil, fmt.Errorf("load chat link: %w", err)
	}
	chatType, err := domain.ParseChatType(chatTypeRaw)
	if err != nil {
		return nil, err
	}
	var boardPtr, taskPtr *uuid.UUID
	if boardID.Valid {
		boardPtr = &boardID.UUID
	}
	if taskID.Valid {
		taskPtr = &taskID.UUID
	}
	return &ChatLinkRef{
		ChatType:  chatType,
		ProjectID: projectID,
		BoardID:   boardPtr,
		TaskID:    taskPtr,
	}, nil
}

func (r *Repository) ListGlobalUserChatMemberIDs(ctx context.Context, chatID string) ([]uuid.UUID, error) {
	trimmed := strings.TrimSpace(chatID)
	if trimmed == "" {
		return nil, fmt.Errorf("chat id is required")
	}

	row := r.db.QueryRowContext(ctx, `
        SELECT member_a_user_id, member_b_user_id
        FROM global_user_chat_link
        WHERE chat_id = $1
        LIMIT 1
    `, trimmed)

	var memberAUserID, memberBUserID uuid.UUID
	if err := row.Scan(&memberAUserID, &memberBUserID); err != nil {
		if err == sql.ErrNoRows {
			return nil, nil
		}
		return nil, fmt.Errorf("load global user chat members: %w", err)
	}

	memberIDs := make([]uuid.UUID, 0, 2)
	if memberAUserID != uuid.Nil {
		memberIDs = append(memberIDs, memberAUserID)
	}
	if memberBUserID != uuid.Nil && memberBUserID != memberAUserID {
		memberIDs = append(memberIDs, memberBUserID)
	}
	return memberIDs, nil
}

func membersToJSON(members []MemberSnapshot) ([]string, error) {
	if len(members) == 0 {
		return []string{}, nil
	}
	out := make([]string, 0, len(members))
	for _, member := range members {
		payload, err := json.Marshal(member)
		if err != nil {
			return nil, err
		}
		out = append(out, string(payload))
	}
	return out, nil
}
