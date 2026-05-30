package db

import (
	"context"
	"database/sql"
	"errors"
	"strings"

	"github.com/google/uuid"
	"github.com/lib/pq"
	"project-service-main/internal/domain"
	"project-service-main/internal/ports"
)

// PostgresUserDirectoryRepository provides project-scoped user directory lookups.
type PostgresUserDirectoryRepository struct {
	conn *sql.DB
}

// NewPostgresUserDirectoryRepository constructs a project user directory repository.
func NewPostgresUserDirectoryRepository(conn *sql.DB) ports.UserDirectoryRepository {
	if conn == nil {
		return nil
	}
	return &PostgresUserDirectoryRepository{conn: conn}
}

func (r *PostgresUserDirectoryRepository) GetByID(ctx context.Context, userID uuid.UUID) (*domain.UserDirectoryEntry, error) {
	if r == nil || r.conn == nil || userID == uuid.Nil {
		return nil, domain.ErrInvalidInput
	}
	row := r.conn.QueryRowContext(ctx, `
		SELECT id, name, avatar_url, email
		FROM users
		WHERE id = $1
	`, userID)
	entry, err := scanUserDirectoryEntry(row)
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return nil, domain.ErrNotFound
		}
		return nil, err
	}
	return entry, nil
}

func (r *PostgresUserDirectoryRepository) SearchUsers(ctx context.Context, query string, limit int) ([]domain.UserDirectoryEntry, error) {
	if r == nil || r.conn == nil {
		return nil, domain.ErrInvalidInput
	}
	if limit <= 0 {
		limit = 20
	}
	if limit > 100 {
		limit = 100
	}

	normalizedQuery := strings.ToLower(strings.TrimSpace(query))
	rows, err := r.conn.QueryContext(ctx, `
        SELECT id, name, avatar_url, email
        FROM users
        WHERE $1 = ''
           OR LOWER(name) LIKE '%' || $1 || '%'
           OR LOWER(COALESCE(email, '')) LIKE '%' || $1 || '%'
           OR LOWER(id::text) LIKE '%' || $1 || '%'
        ORDER BY
            CASE
                WHEN $1 = '' THEN 0
                WHEN LOWER(name) LIKE $1 || '%' THEN 0
                WHEN LOWER(name) LIKE '%' || $1 || '%' THEN 1
                WHEN LOWER(COALESCE(email, '')) LIKE $1 || '%' THEN 2
                WHEN LOWER(COALESCE(email, '')) LIKE '%' || $1 || '%' THEN 3
                WHEN LOWER(id::text) LIKE $1 || '%' THEN 4
                WHEN LOWER(id::text) LIKE '%' || $1 || '%' THEN 5
                ELSE 6
            END,
            LOWER(name),
            LOWER(COALESCE(email, '')),
            id
        LIMIT $2
    `, normalizedQuery, limit)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	items := make([]domain.UserDirectoryEntry, 0, limit)
	for rows.Next() {
		entry, scanErr := scanUserDirectoryEntry(rows)
		if scanErr != nil {
			return nil, scanErr
		}
		items = append(items, *entry)
	}
	if err := rows.Err(); err != nil {
		return nil, err
	}
	return items, nil
}

func (r *PostgresUserDirectoryRepository) ListProjectParticipants(ctx context.Context, projectID uuid.UUID) ([]domain.UserDirectoryEntry, error) {
	if r == nil || r.conn == nil || projectID == uuid.Nil {
		return nil, domain.ErrInvalidInput
	}
	rows, err := r.conn.QueryContext(ctx, `
		WITH participants AS (
			SELECT p.user_id AS user_id
			FROM project p
			WHERE p.id = $1
			  AND p.is_deleted = false
			UNION
			SELECT i.invitee_id AS user_id
			FROM invitation i
			JOIN project p ON p.id = i.project_id
			WHERE i.project_id = $1
			  AND i.is_active = true
			  AND p.is_deleted = false
		)
		SELECT u.id, u.name, u.avatar_url, u.email
		FROM participants
		JOIN users u ON u.id = participants.user_id
		WHERE project_has_access($1, participants.user_id)
		ORDER BY LOWER(u.name), LOWER(COALESCE(u.email, '')), u.id
	`, projectID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	items := make([]domain.UserDirectoryEntry, 0, 16)
	for rows.Next() {
		entry, scanErr := scanUserDirectoryEntry(rows)
		if scanErr != nil {
			return nil, scanErr
		}
		items = append(items, *entry)
	}
	if err := rows.Err(); err != nil {
		return nil, err
	}
	return items, nil
}

func (r *PostgresUserDirectoryRepository) GetProjectParticipant(ctx context.Context, projectID, userID uuid.UUID) (*domain.UserDirectoryEntry, error) {
	if r == nil || r.conn == nil || projectID == uuid.Nil || userID == uuid.Nil {
		return nil, domain.ErrInvalidInput
	}
	row := r.conn.QueryRowContext(ctx, `
		WITH participants AS (
			SELECT p.user_id AS user_id
			FROM project p
			WHERE p.id = $1
			  AND p.is_deleted = false
			UNION
			SELECT i.invitee_id AS user_id
			FROM invitation i
			JOIN project p ON p.id = i.project_id
			WHERE i.project_id = $1
			  AND i.is_active = true
			  AND p.is_deleted = false
		)
		SELECT u.id, u.name, u.avatar_url, u.email
		FROM participants
		JOIN users u ON u.id = participants.user_id
		WHERE participants.user_id = $2
		  AND project_has_access($1, participants.user_id)
		LIMIT 1
	`, projectID, userID)
	entry, err := scanUserDirectoryEntry(row)
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return nil, domain.ErrNotFound
		}
		return nil, err
	}
	return entry, nil
}

func (r *PostgresUserDirectoryRepository) ListSharedProjects(
	ctx context.Context,
	viewerID, userID uuid.UUID,
) ([]domain.SharedProjectSummary, error) {
	if r == nil || r.conn == nil || viewerID == uuid.Nil || userID == uuid.Nil {
		return nil, domain.ErrInvalidInput
	}
	if viewerID == userID {
		return nil, nil
	}

	rows, err := r.conn.QueryContext(ctx, `
		WITH common_projects AS (
			SELECT p.id, p.title
			FROM project p
			WHERE p.is_deleted = false
			  AND project_has_access(p.id, $1)
			  AND project_has_access(p.id, $2)
		),
		shared_edges AS (
			SELECT DISTINCT
				k.project_id AS parent_project_id,
				t.sub_project_id AS child_project_id
			FROM kanban_task t
			JOIN kanban k ON k.id = t.kanban_id
			WHERE t.sub_project_id IS NOT NULL
			  AND t.is_deleted = false
			  AND k.is_deleted = false
			  AND EXISTS (
					SELECT 1
					FROM common_projects parent_project
					WHERE parent_project.id = k.project_id
			  )
			  AND EXISTS (
					SELECT 1
					FROM common_projects child_project
					WHERE child_project.id = t.sub_project_id
			  )
		)
		SELECT
			cp.id,
			cp.title,
			COALESCE(
				ARRAY(
					SELECT DISTINCT se.parent_project_id::text
					FROM shared_edges se
					WHERE se.child_project_id = cp.id
					ORDER BY se.parent_project_id::text
				),
				ARRAY[]::text[]
			) AS parent_project_ids
		FROM common_projects cp
		ORDER BY
			CASE
				WHEN EXISTS (
					SELECT 1
					FROM shared_edges se
					WHERE se.child_project_id = cp.id
				) THEN 1
				ELSE 0
			END,
			LOWER(cp.title),
			cp.id
	`, viewerID, userID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	items := make([]domain.SharedProjectSummary, 0, 8)
	for rows.Next() {
		var (
			item         domain.SharedProjectSummary
			title        string
			rawParentIDs []string
		)
		if err := rows.Scan(&item.ProjectID, &title, pq.Array(&rawParentIDs)); err != nil {
			return nil, err
		}

		item.Title = strings.TrimSpace(title)
		if len(rawParentIDs) > 0 {
			item.ParentProjectIDs = make([]uuid.UUID, 0, len(rawParentIDs))
			for _, rawParentID := range rawParentIDs {
				parentProjectID, parseErr := uuid.Parse(strings.TrimSpace(rawParentID))
				if parseErr != nil {
					return nil, parseErr
				}
				item.ParentProjectIDs = append(item.ParentProjectIDs, parentProjectID)
			}
			item.IsNested = len(item.ParentProjectIDs) > 0
		}
		items = append(items, item)
	}
	if err := rows.Err(); err != nil {
		return nil, err
	}
	return items, nil
}

type userDirectoryScanner interface {
	Scan(dest ...interface{}) error
}

func scanUserDirectoryEntry(scanner userDirectoryScanner) (*domain.UserDirectoryEntry, error) {
	var (
		entry  domain.UserDirectoryEntry
		avatar sql.NullString
		email  sql.NullString
	)
	if err := scanner.Scan(&entry.ID, &entry.DisplayName, &avatar, &email); err != nil {
		return nil, err
	}
	entry.DisplayName = strings.TrimSpace(entry.DisplayName)
	if avatar.Valid {
		entry.AvatarURL = strings.TrimSpace(avatar.String)
	}
	if email.Valid {
		entry.Email = strings.TrimSpace(email.String)
	}
	return &entry, nil
}
