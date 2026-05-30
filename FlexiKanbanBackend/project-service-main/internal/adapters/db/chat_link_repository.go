package db

import (
	"context"
	"database/sql"
	"errors"
	"hash/fnv"
	"strings"

	"github.com/google/uuid"
	"github.com/lib/pq"
	"project-service-main/internal/domain"
)

// PostgresChatLinkRepository stores chat links in Postgres.
type PostgresChatLinkRepository struct {
	conn *sql.DB
}

// NewPostgresChatLinkRepository constructs chat link repository.
func NewPostgresChatLinkRepository(conn *sql.DB) *PostgresChatLinkRepository {
	return &PostgresChatLinkRepository{conn: conn}
}

func (r *PostgresChatLinkRepository) Create(ctx context.Context, link *domain.ChatLink) error {
	if link == nil || link.ID == uuid.Nil || link.ProjectID == uuid.Nil || link.CreatedBy == uuid.Nil || strings.TrimSpace(link.ChatID) == "" {
		return domain.ErrInvalidInput
	}
	_, err := r.conn.ExecContext(ctx, `
        INSERT INTO chat_link (id, chat_id, chat_type, project_id, board_id, task_id, created_by, created_at)
        VALUES ($1, $2, $3, $4, $5, $6, $7, $8)
    `, link.ID, strings.TrimSpace(link.ChatID), string(link.ChatType), link.ProjectID, nullableUUID(link.BoardID), nullableUUID(link.TaskID), link.CreatedBy, link.CreatedAt)
	if err != nil {
		if isUniqueViolation(err) {
			return domain.ErrAlreadyExists
		}
		return err
	}
	return nil
}

func (r *PostgresChatLinkRepository) ListByProject(ctx context.Context, projectID, userID uuid.UUID) ([]*domain.ChatLink, error) {
	rows, err := r.conn.QueryContext(ctx, `
        SELECT id, chat_id, chat_type, project_id, board_id, task_id, created_by, created_at
        FROM chat_link
        WHERE project_id = $1
          AND project_has_access(project_id, $2)
        ORDER BY created_at DESC
    `, projectID, userID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	return scanChatLinks(rows)
}

func (r *PostgresChatLinkRepository) ListByBoard(ctx context.Context, projectID, boardID, userID uuid.UUID) ([]*domain.ChatLink, error) {
	rows, err := r.conn.QueryContext(ctx, `
        SELECT id, chat_id, chat_type, project_id, board_id, task_id, created_by, created_at
        FROM chat_link
        WHERE project_id = $1
          AND board_id = $2
          AND project_has_access(project_id, $3)
        ORDER BY created_at DESC
    `, projectID, boardID, userID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	return scanChatLinks(rows)
}

func (r *PostgresChatLinkRepository) ListByTask(ctx context.Context, projectID, boardID, taskID, userID uuid.UUID) ([]*domain.ChatLink, error) {
	rows, err := r.conn.QueryContext(ctx, `
        SELECT id, chat_id, chat_type, project_id, board_id, task_id, created_by, created_at
        FROM chat_link
        WHERE project_id = $1
          AND board_id = $2
          AND task_id = $3
          AND project_has_access(project_id, $4)
        ORDER BY created_at DESC
    `, projectID, boardID, taskID, userID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	return scanChatLinks(rows)
}

func (r *PostgresChatLinkRepository) GetByChatIDForUser(ctx context.Context, chatID string, userID uuid.UUID) (*domain.ChatLink, error) {
	trimmed := strings.TrimSpace(chatID)
	if trimmed == "" {
		return nil, domain.ErrInvalidChatID
	}
	row := r.conn.QueryRowContext(ctx, `
        SELECT id, chat_id, chat_type, project_id, board_id, task_id, created_by, created_at
        FROM chat_link
        WHERE chat_id = $1
          AND project_has_access(project_id, $2)
    `, trimmed, userID)
	link, err := scanChatLink(row)
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return nil, domain.ErrNotFound
		}
		return nil, err
	}
	return link, nil
}

func (r *PostgresChatLinkRepository) GetByScopeForUser(ctx context.Context, chatType domain.ChatType, projectID uuid.UUID, boardID, taskID *uuid.UUID, userID uuid.UUID) (*domain.ChatLink, error) {
	if projectID == uuid.Nil || userID == uuid.Nil {
		return nil, domain.ErrInvalidInput
	}

	query := `
        SELECT id, chat_id, chat_type, project_id, board_id, task_id, created_by, created_at
        FROM chat_link
        WHERE project_id = $1
          AND project_has_access(project_id, $2)
    `
	args := []any{projectID, userID}

	switch chatType {
	case domain.ChatTypeProject:
		query += `
          AND chat_type = 'project'
          AND board_id IS NULL
          AND task_id IS NULL
        `
	case domain.ChatTypeKanban:
		if boardID == nil || *boardID == uuid.Nil || taskID != nil {
			return nil, domain.ErrInvalidInput
		}
		query += `
          AND chat_type = 'kanban'
          AND board_id = $3
          AND task_id IS NULL
        `
		args = append(args, *boardID)
	case domain.ChatTypeTask:
		if boardID == nil || taskID == nil || *boardID == uuid.Nil || *taskID == uuid.Nil {
			return nil, domain.ErrInvalidInput
		}
		query += `
          AND chat_type = 'task'
          AND board_id = $3
          AND task_id = $4
        `
		args = append(args, *boardID, *taskID)
	default:
		return nil, domain.ErrInvalidChatType
	}

	row := r.conn.QueryRowContext(ctx, query, args...)
	link, err := scanChatLink(row)
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return nil, domain.ErrNotFound
		}
		return nil, err
	}
	return link, nil
}

func (r *PostgresChatLinkRepository) WithScopeLock(ctx context.Context, scopeKey string, fn func(context.Context) error) error {
	if strings.TrimSpace(scopeKey) == "" || fn == nil {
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

func scanChatLinks(rows *sql.Rows) ([]*domain.ChatLink, error) {
	var out []*domain.ChatLink
	for rows.Next() {
		link, err := scanChatLink(rows)
		if err != nil {
			return nil, err
		}
		out = append(out, link)
	}
	if err := rows.Err(); err != nil {
		return nil, err
	}
	return out, nil
}

type chatLinkScanner interface {
	Scan(dest ...interface{}) error
}

func scanChatLink(scanner chatLinkScanner) (*domain.ChatLink, error) {
	var (
		link       domain.ChatLink
		chatType   string
		boardIDRaw sql.NullString
		taskIDRaw  sql.NullString
	)
	if err := scanner.Scan(&link.ID, &link.ChatID, &chatType, &link.ProjectID, &boardIDRaw, &taskIDRaw, &link.CreatedBy, &link.CreatedAt); err != nil {
		return nil, err
	}
	link.ChatType = domain.ChatType(chatType)
	if boardIDRaw.Valid {
		id, err := uuid.Parse(boardIDRaw.String)
		if err != nil {
			return nil, err
		}
		link.BoardID = &id
	}
	if taskIDRaw.Valid {
		id, err := uuid.Parse(taskIDRaw.String)
		if err != nil {
			return nil, err
		}
		link.TaskID = &id
	}
	return &link, nil
}

func isUniqueViolation(err error) bool {
	var pqErr *pq.Error
	if errors.As(err, &pqErr) {
		return pqErr.Code == "23505"
	}
	return false
}

func advisoryLockKey(scopeKey string) int64 {
	hasher := fnv.New64a()
	_, _ = hasher.Write([]byte(scopeKey))
	return int64(hasher.Sum64())
}
