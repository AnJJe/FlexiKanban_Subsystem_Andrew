package db

import (
	"context"
	"database/sql"
	"errors"
	"strings"

	"github.com/google/uuid"
	"project-service-main/internal/domain"
)

// PostgresGlobalUserChatRepository stores site-wide direct-message links in Postgres.
type PostgresGlobalUserChatRepository struct {
	conn *sql.DB
}

// NewPostgresGlobalUserChatRepository constructs a global user-chat repository.
func NewPostgresGlobalUserChatRepository(conn *sql.DB) *PostgresGlobalUserChatRepository {
	if conn == nil {
		return nil
	}
	return &PostgresGlobalUserChatRepository{conn: conn}
}

func (r *PostgresGlobalUserChatRepository) Create(ctx context.Context, link *domain.GlobalUserChatLink) error {
	if r == nil || r.conn == nil || link == nil {
		return domain.ErrInvalidInput
	}
	if link.ID == uuid.Nil || link.CreatedBy == uuid.Nil || link.MemberAUserID == uuid.Nil || link.MemberBUserID == uuid.Nil {
		return domain.ErrInvalidInput
	}
	if link.MemberAUserID == link.MemberBUserID || strings.TrimSpace(link.ChatID) == "" {
		return domain.ErrInvalidInput
	}

	_, err := r.conn.ExecContext(ctx, `
        INSERT INTO global_user_chat_link (id, chat_id, chat_type, member_a_user_id, member_b_user_id, created_by, created_at)
        VALUES ($1, $2, $3, $4, $5, $6, $7)
    `, link.ID, strings.TrimSpace(link.ChatID), string(link.ChatType), link.MemberAUserID, link.MemberBUserID, link.CreatedBy, link.CreatedAt)
	if err != nil {
		if isUniqueViolation(err) {
			return domain.ErrAlreadyExists
		}
		return err
	}
	return nil
}

func (r *PostgresGlobalUserChatRepository) GetByChatIDForUser(ctx context.Context, chatID string, userID uuid.UUID) (*domain.GlobalUserChatLink, error) {
	if r == nil || r.conn == nil || userID == uuid.Nil {
		return nil, domain.ErrInvalidInput
	}

	trimmedChatID := strings.TrimSpace(chatID)
	if trimmedChatID == "" {
		return nil, domain.ErrInvalidChatID
	}

	row := r.conn.QueryRowContext(ctx, `
        SELECT id, chat_id, chat_type, member_a_user_id, member_b_user_id, created_by, created_at
        FROM global_user_chat_link
        WHERE chat_id = $1
          AND ($2 = member_a_user_id OR $2 = member_b_user_id)
    `, trimmedChatID, userID)

	link, err := scanGlobalUserChatLink(row)
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return nil, domain.ErrNotFound
		}
		return nil, err
	}
	return link, nil
}

func (r *PostgresGlobalUserChatRepository) ListRecentByUser(ctx context.Context, userID uuid.UUID) ([]domain.RecentGlobalUserChat, error) {
	if r == nil || r.conn == nil || userID == uuid.Nil {
		return nil, domain.ErrInvalidInput
	}

	rows, err := r.conn.QueryContext(ctx, `
		WITH candidate_chats AS (
			SELECT
				link.chat_id,
				CASE
					WHEN link.member_a_user_id = $1 THEN link.member_b_user_id
					ELSE link.member_a_user_id
				END AS interlocutor_user_id,
				COALESCE(last_message.last_activity_at, link.created_at AT TIME ZONE 'UTC') AS last_activity_at
			FROM global_user_chat_link link
			LEFT JOIN user_chat_postgres user_chat ON user_chat.id::text = link.chat_id
			LEFT JOIN LATERAL (
				SELECT NULLIF(message.elem ->> 'edited_at', '')::timestamptz AS last_activity_at
				FROM jsonb_array_elements(COALESCE(user_chat.recent_messages, '[]'::jsonb)) WITH ORDINALITY AS message(elem, ord)
				ORDER BY message.ord DESC
				LIMIT 1
			) AS last_message ON TRUE
			WHERE link.member_a_user_id = $1
			   OR link.member_b_user_id = $1
		),
		deduplicated AS (
			SELECT DISTINCT ON (candidate.interlocutor_user_id)
				candidate.chat_id,
				candidate.interlocutor_user_id,
				candidate.last_activity_at
			FROM candidate_chats candidate
			ORDER BY candidate.interlocutor_user_id, candidate.last_activity_at DESC, candidate.chat_id
		)
		SELECT
			deduplicated.chat_id,
			deduplicated.interlocutor_user_id,
			COALESCE(NULLIF(BTRIM(users.name), ''), NULLIF(BTRIM(users.email), ''), deduplicated.interlocutor_user_id::text) AS display_name,
			COALESCE(BTRIM(users.avatar_url), '') AS avatar_url,
			COALESCE(BTRIM(users.email), '') AS email,
			deduplicated.last_activity_at
		FROM deduplicated
		LEFT JOIN users ON users.id = deduplicated.interlocutor_user_id
		ORDER BY deduplicated.last_activity_at DESC, deduplicated.chat_id
	`, userID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	items := make([]domain.RecentGlobalUserChat, 0, 8)
	for rows.Next() {
		var item domain.RecentGlobalUserChat
		if err := rows.Scan(
			&item.ChatID,
			&item.UserID,
			&item.DisplayName,
			&item.AvatarURL,
			&item.Email,
			&item.LastActivityAt,
		); err != nil {
			return nil, err
		}
		item.ChatID = strings.TrimSpace(item.ChatID)
		item.DisplayName = strings.TrimSpace(item.DisplayName)
		item.AvatarURL = strings.TrimSpace(item.AvatarURL)
		item.Email = strings.TrimSpace(item.Email)
		items = append(items, item)
	}
	if err := rows.Err(); err != nil {
		return nil, err
	}
	return items, nil
}

func (r *PostgresGlobalUserChatRepository) WithScopeLock(ctx context.Context, scopeKey string, fn func(context.Context) error) error {
	if r == nil || r.conn == nil || strings.TrimSpace(scopeKey) == "" || fn == nil {
		return domain.ErrInvalidInput
	}

	conn, err := r.conn.Conn(ctx)
	if err != nil {
		return err
	}
	defer conn.Close()

	tx, err := conn.BeginTx(ctx, nil)
	if err != nil {
		return err
	}
	defer tx.Rollback()

	if _, err := tx.ExecContext(ctx, `SELECT pg_advisory_xact_lock($1)`, advisoryLockKey(scopeKey)); err != nil {
		return err
	}
	if err := fn(ctx); err != nil {
		return err
	}
	return tx.Commit()
}

type globalUserChatLinkScanner interface {
	Scan(dest ...interface{}) error
}

func scanGlobalUserChatLink(scanner globalUserChatLinkScanner) (*domain.GlobalUserChatLink, error) {
	var (
		link     domain.GlobalUserChatLink
		chatType string
	)
	if err := scanner.Scan(&link.ID, &link.ChatID, &chatType, &link.MemberAUserID, &link.MemberBUserID, &link.CreatedBy, &link.CreatedAt); err != nil {
		return nil, err
	}
	link.ChatType = domain.ChatType(strings.TrimSpace(chatType))
	link.ChatID = strings.TrimSpace(link.ChatID)
	return &link, nil
}
