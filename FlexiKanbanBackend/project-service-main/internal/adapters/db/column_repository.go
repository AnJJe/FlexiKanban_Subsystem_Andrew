package db

import (
	"context"
	"database/sql"
	"encoding/json"
	"errors"
	"fmt"
	"strings"

	"github.com/google/uuid"
	"github.com/lib/pq"
	"project-service-main/internal/domain"
	"project-service-main/internal/ports"
)

// PostgresColumnRepository persists columns in PostgreSQL.
type PostgresColumnRepository struct {
	conn *sql.DB
}

func NewPostgresColumnRepository(conn *sql.DB) ports.ColumnRepository {
	return &PostgresColumnRepository{conn: conn}
}

func (r *PostgresColumnRepository) CreateColumn(ctx context.Context, column *domain.Column, projectID uuid.UUID, userID uuid.UUID, groupKey string) error {
	if column == nil {
		return domain.ErrInvalidInput
	}

	tx, err := r.conn.BeginTx(ctx, nil)
	if err != nil {
		return err
	}
	defer func() {
		_ = tx.Rollback()
	}()

	if err := ensureBoardOwned(ctx, tx, column.BoardID, projectID, userID); err != nil {
		return err
	}

	order, err := nextColumnOrder(ctx, tx, column.BoardID, projectID, userID, groupKey)
	if err != nil {
		return err
	}

	positionPayload, err := mergePositionWithOrder(column.Position, groupKey, order)
	if err != nil {
		return domain.ErrInvalidInput
	}
	colorPayload, err := marshalJSONMap(column.Color)
	if err != nil {
		return domain.ErrInvalidInput
	}
	statusPayload, err := marshalJSONMap(column.Status)
	if err != nil {
		return domain.ErrInvalidInput
	}

	var visibleRoles any
	if len(column.VisibleForRoles) > 0 {
		visibleRoles = pq.Array(column.VisibleForRoles)
	}

	_, err = tx.ExecContext(ctx, `
        INSERT INTO columns (id, kanban_id, title, comment, color, position, is_deleted, status, visible_for_roles)
        VALUES ($1, $2, $3, $4, $5, $6, false, $7, $8)
    `,
		column.ID,
		column.BoardID,
		column.Title,
		nullableString(column.Comment),
		nullableJSON(colorPayload),
		nullableJSON(positionPayload),
		nullableJSON(statusPayload),
		visibleRoles,
	)
	if err != nil {
		return err
	}

	if err := tx.Commit(); err != nil {
		return err
	}

	column.Position, _ = unmarshalPositionMap(positionPayload)
	return nil
}

func (r *PostgresColumnRepository) UpdateColumn(ctx context.Context, update *domain.ColumnUpdate) error {
	if update == nil {
		return domain.ErrInvalidInput
	}

	setClauses := make([]string, 0, 5)
	args := make([]any, 0, 8)
	idx := 1

	if update.Title != nil {
		setClauses = append(setClauses, fmt.Sprintf("title = $%d", idx))
		args = append(args, *update.Title)
		idx++
	}
	if update.Comment != nil {
		setClauses = append(setClauses, fmt.Sprintf("comment = $%d", idx))
		args = append(args, *update.Comment)
		idx++
	}
	if update.Color != nil {
		payload, err := marshalJSONMap(*update.Color)
		if err != nil {
			return domain.ErrInvalidInput
		}
		setClauses = append(setClauses, fmt.Sprintf("color = $%d", idx))
		args = append(args, nullableJSON(payload))
		idx++
	}
	if update.Status != nil {
		payload, err := marshalJSONMap(*update.Status)
		if err != nil {
			return domain.ErrInvalidInput
		}
		setClauses = append(setClauses, fmt.Sprintf("status = COALESCE(c.status, '{}'::jsonb) || $%d", idx))
		args = append(args, nullableJSON(payload))
		idx++
	}
	if update.VisibleForRoles != nil {
		setClauses = append(setClauses, fmt.Sprintf("visible_for_roles = $%d", idx))
		args = append(args, pq.Array(*update.VisibleForRoles))
		idx++
	}
	if len(setClauses) == 0 {
		return domain.ErrInvalidInput
	}

	args = append(args, update.ID, update.BoardID, update.ProjectID, update.UserID)
	query := fmt.Sprintf(`
        UPDATE columns c
        SET %s
        FROM kanban k
        WHERE c.id = $%d
          AND c.kanban_id = $%d
          AND k.id = c.kanban_id
          AND k.project_id = $%d
          AND project_has_access(k.project_id, $%d)
          AND c.is_deleted = false
          AND k.is_deleted = false
    `, strings.Join(setClauses, ", "), idx, idx+1, idx+2, idx+3)

	result, err := r.conn.ExecContext(ctx, query, args...)
	if err != nil {
		return err
	}
	rows, err := result.RowsAffected()
	if err != nil {
		return err
	}
	if rows == 0 {
		return domain.ErrNotFound
	}
	return nil
}

func (r *PostgresColumnRepository) DeleteColumn(ctx context.Context, id uuid.UUID, boardID uuid.UUID, projectID uuid.UUID, userID uuid.UUID) error {
	result, err := r.conn.ExecContext(ctx, `
        UPDATE columns c
        SET is_deleted = true
        FROM kanban k
        WHERE c.id = $1
          AND c.kanban_id = $2
          AND k.id = c.kanban_id
          AND k.project_id = $3
          AND project_has_access(k.project_id, $4)
          AND c.is_deleted = false
          AND k.is_deleted = false
    `, id, boardID, projectID, userID)
	if err != nil {
		return err
	}
	rows, err := result.RowsAffected()
	if err != nil {
		return err
	}
	if rows == 0 {
		return domain.ErrNotFound
	}
	return nil
}

func (r *PostgresColumnRepository) GetColumnByID(ctx context.Context, id uuid.UUID, boardID uuid.UUID, projectID uuid.UUID, userID uuid.UUID) (*domain.Column, error) {
	row := r.conn.QueryRowContext(ctx, `
        SELECT c.id,
               c.kanban_id,
               c.title,
               c.title_moderated,
               c.comment,
               c.comment_moderated,
               c.color,
               c.position,
               c.is_deleted,
               c.status,
               c.visible_for_roles
        FROM columns c
        JOIN kanban k ON k.id = c.kanban_id
        WHERE c.id = $1
          AND c.kanban_id = $2
          AND k.project_id = $3
          AND project_has_access(k.project_id, $4)
          AND c.is_deleted = false
          AND k.is_deleted = false
    `, id, boardID, projectID, userID)

	column, err := scanColumn(row)
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return nil, domain.ErrNotFound
		}
		return nil, err
	}
	return column, nil
}

func (r *PostgresColumnRepository) ListColumnsByBoard(ctx context.Context, boardID uuid.UUID, projectID uuid.UUID, userID uuid.UUID, groupKey string) ([]*domain.Column, error) {
	rows, err := r.conn.QueryContext(ctx, `
        SELECT c.id,
               c.kanban_id,
               c.title,
               c.title_moderated,
               c.comment,
               c.comment_moderated,
               c.color,
               c.position,
               c.is_deleted,
               c.status,
               c.visible_for_roles
        FROM columns c
        JOIN kanban k ON k.id = c.kanban_id
        WHERE c.kanban_id = $1
          AND k.project_id = $2
          AND project_has_access(k.project_id, $3)
          AND c.is_deleted = false
          AND k.is_deleted = false
        ORDER BY COALESCE((c.position->>$4)::int, 0), c.title
    `, boardID, projectID, userID, groupKey)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var columns []*domain.Column
	for rows.Next() {
		column, err := scanColumn(rows)
		if err != nil {
			return nil, err
		}
		columns = append(columns, column)
	}
	if err := rows.Err(); err != nil {
		return nil, err
	}
	return columns, nil
}

func (r *PostgresColumnRepository) ReorderColumns(ctx context.Context, boardID uuid.UUID, projectID uuid.UUID, userID uuid.UUID, groupKey string, orderedIDs []uuid.UUID) error {
	tx, err := r.conn.BeginTx(ctx, nil)
	if err != nil {
		return err
	}
	defer func() {
		_ = tx.Rollback()
	}()

	existing, err := fetchColumnIDs(ctx, tx, boardID, projectID, userID)
	if err != nil {
		return err
	}
	for _, id := range orderedIDs {
		if _, ok := existing[id]; !ok {
			return domain.ErrNotFound
		}
	}

	for idx, id := range orderedIDs {
		order := idx + 1
		if _, err := tx.ExecContext(ctx, `
            UPDATE columns c
            SET position = jsonb_set(COALESCE(c.position, '{}'::jsonb), ARRAY[$1], to_jsonb($2::int), true)
            FROM kanban k
            WHERE c.id = $3
              AND c.kanban_id = $4
              AND k.id = c.kanban_id
              AND k.project_id = $5
              AND project_has_access(k.project_id, $6)
              AND c.is_deleted = false
              AND k.is_deleted = false
        `, groupKey, order, id, boardID, projectID, userID); err != nil {
			return err
		}
	}

	if err := tx.Commit(); err != nil {
		return err
	}
	return nil
}

func (r *PostgresColumnRepository) CreateColumnTemplate(ctx context.Context, template *domain.ColumnTemplate) error {
	if template == nil {
		return domain.ErrInvalidInput
	}

	structurePayload, err := marshalJSONMap(template.Structure)
	if err != nil {
		return domain.ErrInvalidInput
	}
	statusPayload, err := marshalJSONMap(template.Status)
	if err != nil {
		return domain.ErrInvalidInput
	}

	var whoCanUse any
	if len(template.WhoCanUse) > 0 {
		whoCanUse = pq.Array(template.WhoCanUse)
	}

	_, err = r.conn.ExecContext(ctx, `
        INSERT INTO column_template (id, author_id, name, who_can_use, description, comment, structure, status)
        VALUES ($1, $2, $3, $4, $5, $6, $7, $8)
    `,
		template.ID,
		template.AuthorID,
		template.Name,
		whoCanUse,
		nullableString(template.Description),
		nullableString(template.Comment),
		nullableJSON(structurePayload),
		nullableJSON(statusPayload),
	)
	if err != nil {
		return err
	}
	return nil
}

func (r *PostgresColumnRepository) GetColumnTemplateByID(ctx context.Context, id uuid.UUID, userID uuid.UUID) (*domain.ColumnTemplate, error) {
	row := r.conn.QueryRowContext(ctx, `
        SELECT id, author_id, name, who_can_use, description, comment, structure, status
        FROM column_template
        WHERE id = $1
          AND (author_id = $2 OR $2 = ANY(who_can_use) OR who_can_use IS NULL OR array_length(who_can_use, 1) = 0)
    `, id, userID)

	template, err := scanColumnTemplate(row)
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return nil, domain.ErrNotFound
		}
		return nil, err
	}
	return template, nil
}

func (r *PostgresColumnRepository) ListColumnTemplates(ctx context.Context, userID uuid.UUID) ([]*domain.ColumnTemplate, error) {
	rows, err := r.conn.QueryContext(ctx, `
        SELECT id, author_id, name, who_can_use, description, comment, structure, status
        FROM column_template
        WHERE author_id = $1 OR $1 = ANY(who_can_use) OR who_can_use IS NULL OR array_length(who_can_use, 1) = 0
        ORDER BY name
    `, userID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var templates []*domain.ColumnTemplate
	for rows.Next() {
		template, err := scanColumnTemplate(rows)
		if err != nil {
			return nil, err
		}
		templates = append(templates, template)
	}
	if err := rows.Err(); err != nil {
		return nil, err
	}
	return templates, nil
}

func (r *PostgresColumnRepository) DeleteColumnTemplate(ctx context.Context, id uuid.UUID, userID uuid.UUID) error {
	result, err := r.conn.ExecContext(ctx, `
        DELETE FROM column_template
        WHERE id = $1 AND author_id = $2
    `, id, userID)
	if err != nil {
		return err
	}
	rows, err := result.RowsAffected()
	if err != nil {
		return err
	}
	if rows == 0 {
		return domain.ErrNotFound
	}
	return nil
}

type columnScanner interface {
	Scan(dest ...any) error
}

func scanColumn(scanner columnScanner) (*domain.Column, error) {
	var (
		column           domain.Column
		titleModerated   sql.NullString
		comment          sql.NullString
		commentModerated sql.NullString
		colorPayload     []byte
		positionPayload  []byte
		statusPayload    []byte
		visibleRoles     []string
	)

	if err := scanner.Scan(
		&column.ID,
		&column.BoardID,
		&column.Title,
		&titleModerated,
		&comment,
		&commentModerated,
		&colorPayload,
		&positionPayload,
		&column.IsDeleted,
		&statusPayload,
		pq.Array(&visibleRoles),
	); err != nil {
		return nil, err
	}

	if titleModerated.Valid {
		column.TitleModerated = &titleModerated.String
	}
	if comment.Valid {
		column.Comment = &comment.String
	}
	if commentModerated.Valid {
		column.CommentModerated = &commentModerated.String
	}
	if len(colorPayload) > 0 {
		colorMap, err := unmarshalJSONMap(colorPayload)
		if err != nil {
			return nil, err
		}
		column.Color = colorMap
	}
	if len(positionPayload) > 0 {
		posMap, err := unmarshalPositionMap(positionPayload)
		if err != nil {
			return nil, err
		}
		column.Position = posMap
	}
	statusMap, err := unmarshalJSONMap(statusPayload)
	if err != nil {
		return nil, err
	}
	column.Status = statusMap
	column.VisibleForRoles = visibleRoles

	return &column, nil
}

type columnTemplateScanner interface {
	Scan(dest ...any) error
}

func scanColumnTemplate(scanner columnTemplateScanner) (*domain.ColumnTemplate, error) {
	var (
		template     domain.ColumnTemplate
		whoCanUse    []uuid.UUID
		description  sql.NullString
		comment      sql.NullString
		structureRaw []byte
		statusRaw    []byte
	)

	if err := scanner.Scan(
		&template.ID,
		&template.AuthorID,
		&template.Name,
		pq.Array(&whoCanUse),
		&description,
		&comment,
		&structureRaw,
		&statusRaw,
	); err != nil {
		return nil, err
	}

	if description.Valid {
		template.Description = &description.String
	}
	if comment.Valid {
		template.Comment = &comment.String
	}
	template.WhoCanUse = whoCanUse

	structureMap, err := unmarshalJSONMap(structureRaw)
	if err != nil {
		return nil, err
	}
	statusMap, err := unmarshalJSONMap(statusRaw)
	if err != nil {
		return nil, err
	}
	if len(structureMap) > 0 {
		template.Structure = structureMap
	}
	if len(statusMap) > 0 {
		template.Status = statusMap
	}

	return &template, nil
}

func ensureBoardOwned(ctx context.Context, tx *sql.Tx, boardID uuid.UUID, projectID uuid.UUID, userID uuid.UUID) error {
	var exists bool
	if err := tx.QueryRowContext(ctx, `
        SELECT EXISTS (
            SELECT 1 FROM kanban WHERE id = $1 AND project_id = $2 AND is_deleted = false AND project_has_access(project_id, $3)
        )
    `, boardID, projectID, userID).Scan(&exists); err != nil {
		return err
	}
	if !exists {
		return domain.ErrNotFound
	}
	return nil
}

func fetchColumnIDs(ctx context.Context, tx *sql.Tx, boardID uuid.UUID, projectID uuid.UUID, userID uuid.UUID) (map[uuid.UUID]struct{}, error) {
	rows, err := tx.QueryContext(ctx, `
        SELECT c.id
        FROM columns c
        JOIN kanban k ON k.id = c.kanban_id
        WHERE c.kanban_id = $1
          AND k.project_id = $2
          AND project_has_access(k.project_id, $3)
          AND c.is_deleted = false
          AND k.is_deleted = false
    `, boardID, projectID, userID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	ids := make(map[uuid.UUID]struct{})
	for rows.Next() {
		var id uuid.UUID
		if err := rows.Scan(&id); err != nil {
			return nil, err
		}
		ids[id] = struct{}{}
	}
	if err := rows.Err(); err != nil {
		return nil, err
	}
	return ids, nil
}

func nextColumnOrder(ctx context.Context, tx *sql.Tx, boardID uuid.UUID, projectID uuid.UUID, userID uuid.UUID, groupKey string) (int, error) {
	var maxOrder sql.NullInt64
	err := tx.QueryRowContext(ctx, `
        SELECT MAX((c.position->>$4)::int)
        FROM columns c
        JOIN kanban k ON k.id = c.kanban_id
        WHERE c.kanban_id = $1
          AND k.project_id = $2
          AND project_has_access(k.project_id, $3)
          AND c.is_deleted = false
          AND k.is_deleted = false
    `, boardID, projectID, userID, groupKey).Scan(&maxOrder)
	if err != nil {
		return 0, err
	}
	if !maxOrder.Valid {
		return 1, nil
	}
	return int(maxOrder.Int64) + 1, nil
}

func mergePositionWithOrder(position map[string]int, groupKey string, order int) ([]byte, error) {
	merged := make(map[string]int, len(position)+1)
	for k, v := range position {
		merged[k] = v
	}
	merged[groupKey] = order
	return json.Marshal(merged)
}

func unmarshalPositionMap(payload []byte) (map[string]int, error) {
	if len(payload) == 0 {
		return nil, nil
	}
	var result map[string]int
	if err := json.Unmarshal(payload, &result); err != nil {
		return nil, err
	}
	return result, nil
}
