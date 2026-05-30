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

// PostgresBoardRepository persists boards in PostgreSQL.
type PostgresBoardRepository struct {
	conn *sql.DB
}

func NewPostgresBoardRepository(conn *sql.DB) ports.BoardRepository {
	return &PostgresBoardRepository{conn: conn}
}

func (r *PostgresBoardRepository) CreateBoard(ctx context.Context, board *domain.Board) error {
	if board == nil {
		return domain.ErrInvalidInput
	}

	tx, err := r.conn.BeginTx(ctx, nil)
	if err != nil {
		return err
	}
	defer func() {
		_ = tx.Rollback()
	}()

	if err := ensureProjectOwned(ctx, tx, board.ProjectID, board.UserID); err != nil {
		return err
	}

	order, err := nextBoardOrder(ctx, tx, board.ProjectID, board.UserID)
	if err != nil {
		return err
	}
	board.Position = &order

	statusPayload, err := mergeStatusWithOrder(board.Status, order)
	if err != nil {
		return domain.ErrInvalidInput
	}

	boardStylePayload, err := marshalJSONMap(board.BoardStyle)
	if err != nil {
		return domain.ErrInvalidInput
	}
	personalStylePayload, err := marshalJSONMap(board.PersonalStyle)
	if err != nil {
		return domain.ErrInvalidInput
	}

	_, err = tx.ExecContext(ctx, `
        INSERT INTO kanban (id, project_id, user_id, template_id, title, comment, is_deleted, status, parent_id, board_style, personal_style)
        VALUES ($1, $2, $3, $4, $5, $6, false, $7, $8, $9, $10)
    `,
		board.ID,
		board.ProjectID,
		board.UserID,
		nullableUUID(board.TemplateID),
		board.Title,
		nullableString(board.Comment),
		nullableJSON(statusPayload),
		nullableUUID(board.ParentID),
		nullableJSON(boardStylePayload),
		nullableJSON(personalStylePayload),
	)
	if err != nil {
		return err
	}

	if err := tx.Commit(); err != nil {
		return err
	}
	board.Status, _ = unmarshalJSONMap(statusPayload)
	return nil
}

func (r *PostgresBoardRepository) UpdateBoard(ctx context.Context, update *domain.BoardUpdate) error {
	if update == nil {
		return domain.ErrInvalidInput
	}

	setClauses := make([]string, 0, 6)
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
	if update.BoardStyle != nil {
		payload, err := marshalJSONMap(*update.BoardStyle)
		if err != nil {
			return domain.ErrInvalidInput
		}
		setClauses = append(setClauses, fmt.Sprintf("board_style = $%d", idx))
		args = append(args, nullableJSON(payload))
		idx++
	}
	if update.PersonalStyle != nil {
		payload, err := marshalJSONMap(*update.PersonalStyle)
		if err != nil {
			return domain.ErrInvalidInput
		}
		setClauses = append(setClauses, fmt.Sprintf("personal_style = $%d", idx))
		args = append(args, nullableJSON(payload))
		idx++
	}
	if update.Status != nil {
		payload, err := marshalJSONMap(*update.Status)
		if err != nil {
			return domain.ErrInvalidInput
		}
		setClauses = append(setClauses, fmt.Sprintf("status = COALESCE(status, '{}'::jsonb) || $%d", idx))
		args = append(args, nullableJSON(payload))
		idx++
	}
	if update.ParentID != nil {
		setClauses = append(setClauses, fmt.Sprintf("parent_id = $%d", idx))
		args = append(args, nullableUUID(update.ParentID))
		idx++
	}
	if update.TemplateID != nil {
		setClauses = append(setClauses, fmt.Sprintf("template_id = $%d", idx))
		args = append(args, nullableUUID(update.TemplateID))
		idx++
	}
	if len(setClauses) == 0 {
		return domain.ErrInvalidInput
	}

	args = append(args, update.ID, update.ProjectID, update.UserID)
	query := fmt.Sprintf(`
        UPDATE kanban
        SET %s
        WHERE id = $%d AND project_id = $%d AND is_deleted = false AND project_has_access(project_id, $%d)
    `, strings.Join(setClauses, ", "), idx, idx+1, idx+2)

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

func (r *PostgresBoardRepository) DeleteBoard(ctx context.Context, id uuid.UUID, projectID uuid.UUID, userID uuid.UUID) error {
	result, err := r.conn.ExecContext(ctx, `
        UPDATE kanban
        SET is_deleted = true
        WHERE id = $1 AND project_id = $2 AND is_deleted = false AND project_has_access(project_id, $3)
    `, id, projectID, userID)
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

func (r *PostgresBoardRepository) GetBoardByID(ctx context.Context, id uuid.UUID, projectID uuid.UUID, userID uuid.UUID) (*domain.Board, error) {
	row := r.conn.QueryRowContext(ctx, `
        SELECT id,
               project_id,
               user_id,
               template_id,
               title,
               title_moderated,
               comment,
               comment_moderated,
               is_deleted,
               status,
               parent_id,
               board_style,
               personal_style
        FROM kanban
        WHERE id = $1 AND project_id = $2 AND is_deleted = false AND project_has_access(project_id, $3)
    `, id, projectID, userID)

	board, err := scanBoard(row)
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return nil, domain.ErrNotFound
		}
		return nil, err
	}
	return board, nil
}

func (r *PostgresBoardRepository) ListBoardsByProject(ctx context.Context, projectID uuid.UUID, userID uuid.UUID) ([]*domain.Board, error) {
	rows, err := r.conn.QueryContext(ctx, `
        SELECT id,
               project_id,
               user_id,
               template_id,
               title,
               title_moderated,
               comment,
               comment_moderated,
               is_deleted,
               status,
               parent_id,
               board_style,
               personal_style
        FROM kanban
        WHERE project_id = $1 AND is_deleted = false AND project_has_access(project_id, $2)
        ORDER BY COALESCE((status->>'order')::int, 0), title
    `, projectID, userID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var boards []*domain.Board
	for rows.Next() {
		board, err := scanBoard(rows)
		if err != nil {
			return nil, err
		}
		boards = append(boards, board)
	}
	if err := rows.Err(); err != nil {
		return nil, err
	}
	return boards, nil
}

func (r *PostgresBoardRepository) ReorderBoards(ctx context.Context, projectID uuid.UUID, userID uuid.UUID, orderedIDs []uuid.UUID) error {
	tx, err := r.conn.BeginTx(ctx, nil)
	if err != nil {
		return err
	}
	defer func() {
		_ = tx.Rollback()
	}()

	existing, err := fetchBoardIDs(ctx, tx, projectID, userID)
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
            UPDATE kanban
            SET status = jsonb_set(COALESCE(status, '{}'::jsonb), '{order}', to_jsonb($1::int), true)
            WHERE id = $2 AND project_id = $3 AND is_deleted = false AND project_has_access(project_id, $4)
        `, order, id, projectID, userID); err != nil {
			return err
		}
	}

	if err := tx.Commit(); err != nil {
		return err
	}
	return nil
}

func (r *PostgresBoardRepository) AddBoardFile(ctx context.Context, f *domain.BoardFile, userID uuid.UUID) error {
	if f == nil {
		return domain.ErrInvalidInput
	}
	result, err := r.conn.ExecContext(ctx, `
        INSERT INTO kanban_file (id, kanban_id, file_url, file_type, needs_blur, moderation_pending, moderation_hash, uploaded_at)
        SELECT $1, $2, $3, $4, $5, $6, $7, $8
        WHERE EXISTS (
            SELECT 1 FROM kanban WHERE id = $2 AND is_deleted = false AND project_has_access(project_id, $9)
        )
    `, f.ID, f.BoardID, f.FileURL, f.FileType, f.NeedsBlur, f.ModerationPending, nullableString(f.ModerationHash), f.UploadedAt, userID)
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

func (r *PostgresBoardRepository) GetBoardFileByID(ctx context.Context, fileID uuid.UUID, userID uuid.UUID) (*domain.BoardFile, error) {
	row := r.conn.QueryRowContext(ctx, `
        SELECT kf.id, kf.kanban_id, kf.file_url, kf.file_type, kf.needs_blur, kf.moderation_pending, kf.moderation_hash, kf.uploaded_at
        FROM kanban_file kf
        JOIN kanban k ON k.id = kf.kanban_id
        WHERE kf.id = $1 AND k.is_deleted = false AND project_has_access(k.project_id, $2)
    `, fileID, userID)

	var file domain.BoardFile
	var moderationHash sql.NullString
	if err := row.Scan(&file.ID, &file.BoardID, &file.FileURL, &file.FileType, &file.NeedsBlur, &file.ModerationPending, &moderationHash, &file.UploadedAt); err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return nil, domain.ErrNotFound
		}
		return nil, err
	}
	if moderationHash.Valid {
		file.ModerationHash = &moderationHash.String
	}
	return &file, nil
}

func (r *PostgresBoardRepository) ListBoardFiles(ctx context.Context, boardID uuid.UUID, userID uuid.UUID) ([]*domain.BoardFile, error) {
	rows, err := r.conn.QueryContext(ctx, `
        SELECT kf.id, kf.kanban_id, kf.file_url, kf.file_type, kf.needs_blur, kf.moderation_pending, kf.moderation_hash, kf.uploaded_at
        FROM kanban_file kf
        JOIN kanban k ON k.id = kf.kanban_id
        WHERE kf.kanban_id = $1 AND k.is_deleted = false AND project_has_access(k.project_id, $2)
        ORDER BY kf.uploaded_at DESC
    `, boardID, userID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var files []*domain.BoardFile
	for rows.Next() {
		var file domain.BoardFile
		var moderationHash sql.NullString
		if err := rows.Scan(&file.ID, &file.BoardID, &file.FileURL, &file.FileType, &file.NeedsBlur, &file.ModerationPending, &moderationHash, &file.UploadedAt); err != nil {
			return nil, err
		}
		if moderationHash.Valid {
			file.ModerationHash = &moderationHash.String
		}
		files = append(files, &file)
	}
	if err := rows.Err(); err != nil {
		return nil, err
	}
	return files, nil
}

func (r *PostgresBoardRepository) CountBoardFiles(ctx context.Context, boardID uuid.UUID, userID uuid.UUID) (int, error) {
	var count int
	if err := r.conn.QueryRowContext(ctx, `
        SELECT COUNT(*)
        FROM kanban_file kf
        JOIN kanban k ON k.id = kf.kanban_id
        WHERE kf.kanban_id = $1 AND k.is_deleted = false AND project_has_access(k.project_id, $2)
    `, boardID, userID).Scan(&count); err != nil {
		return 0, err
	}
	return count, nil
}

func (r *PostgresBoardRepository) DeleteBoardFile(ctx context.Context, fileID uuid.UUID, userID uuid.UUID) error {
	result, err := r.conn.ExecContext(ctx, `
        DELETE FROM kanban_file
        WHERE id = $1 AND kanban_id IN (
            SELECT id FROM kanban WHERE is_deleted = false AND project_has_access(project_id, $2)
        )
    `, fileID, userID)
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

func (r *PostgresBoardRepository) CreateTemplate(ctx context.Context, template *domain.BoardTemplate) error {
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
        INSERT INTO kanban_template (id, author_id, name, who_can_use, description, comment, structure, status)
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

func (r *PostgresBoardRepository) GetTemplateByID(ctx context.Context, id uuid.UUID, userID uuid.UUID) (*domain.BoardTemplate, error) {
	row := r.conn.QueryRowContext(ctx, `
        SELECT id, author_id, name, who_can_use, description, comment, structure, status
        FROM kanban_template
        WHERE id = $1
          AND (author_id = $2 OR $2 = ANY(who_can_use) OR who_can_use IS NULL OR array_length(who_can_use, 1) = 0)
    `, id, userID)

	template, err := scanBoardTemplate(row)
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return nil, domain.ErrNotFound
		}
		return nil, err
	}
	return template, nil
}

func (r *PostgresBoardRepository) ListTemplates(ctx context.Context, userID uuid.UUID) ([]*domain.BoardTemplate, error) {
	rows, err := r.conn.QueryContext(ctx, `
        SELECT id, author_id, name, who_can_use, description, comment, structure, status
        FROM kanban_template
        WHERE author_id = $1 OR $1 = ANY(who_can_use) OR who_can_use IS NULL OR array_length(who_can_use, 1) = 0
        ORDER BY name
    `, userID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var templates []*domain.BoardTemplate
	for rows.Next() {
		template, err := scanBoardTemplate(rows)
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

func (r *PostgresBoardRepository) DeleteTemplate(ctx context.Context, id uuid.UUID, userID uuid.UUID) error {
	result, err := r.conn.ExecContext(ctx, `
        DELETE FROM kanban_template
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

type boardScanner interface {
	Scan(dest ...any) error
}

func scanBoard(scanner boardScanner) (*domain.Board, error) {
	var (
		board             domain.Board
		templateIDRaw     sql.NullString
		titleModerated    sql.NullString
		comment           sql.NullString
		commentModerated  sql.NullString
		statusPayload     []byte
		parentIDRaw       sql.NullString
		boardStylePayload []byte
		personalStyleRaw  []byte
	)

	if err := scanner.Scan(
		&board.ID,
		&board.ProjectID,
		&board.UserID,
		&templateIDRaw,
		&board.Title,
		&titleModerated,
		&comment,
		&commentModerated,
		&board.IsDeleted,
		&statusPayload,
		&parentIDRaw,
		&boardStylePayload,
		&personalStyleRaw,
	); err != nil {
		return nil, err
	}

	if titleModerated.Valid {
		board.TitleModerated = &titleModerated.String
	}
	if comment.Valid {
		board.Comment = &comment.String
	}
	if commentModerated.Valid {
		board.CommentModerated = &commentModerated.String
	}
	if templateIDRaw.Valid {
		if parsed, err := uuid.Parse(templateIDRaw.String); err == nil {
			board.TemplateID = &parsed
		}
	}
	if parentIDRaw.Valid {
		if parsed, err := uuid.Parse(parentIDRaw.String); err == nil {
			board.ParentID = &parsed
		}
	}

	statusMap, err := unmarshalJSONMap(statusPayload)
	if err != nil {
		return nil, err
	}
	board.Status = statusMap
	board.Position = extractOrder(statusMap)

	if len(boardStylePayload) > 0 {
		var boardStyle map[string]interface{}
		if err := json.Unmarshal(boardStylePayload, &boardStyle); err != nil {
			return nil, err
		}
		board.BoardStyle = boardStyle
	}
	if len(personalStyleRaw) > 0 {
		var personalStyle map[string]interface{}
		if err := json.Unmarshal(personalStyleRaw, &personalStyle); err != nil {
			return nil, err
		}
		board.PersonalStyle = personalStyle
	}

	return &board, nil
}

type templateScanner interface {
	Scan(dest ...any) error
}

func scanBoardTemplate(scanner templateScanner) (*domain.BoardTemplate, error) {
	var (
		template     domain.BoardTemplate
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
	template.Structure = structureMap
	template.Status = statusMap

	return &template, nil
}

func ensureProjectOwned(ctx context.Context, tx *sql.Tx, projectID uuid.UUID, userID uuid.UUID) error {
	var exists bool
	if err := tx.QueryRowContext(ctx, `SELECT project_has_access($1, $2)`, projectID, userID).Scan(&exists); err != nil {
		return err
	}
	if !exists {
		return domain.ErrNotFound
	}
	return nil
}

func fetchBoardIDs(ctx context.Context, tx *sql.Tx, projectID uuid.UUID, userID uuid.UUID) (map[uuid.UUID]struct{}, error) {
	rows, err := tx.QueryContext(ctx, `
        SELECT id FROM kanban WHERE project_id = $1 AND is_deleted = false AND project_has_access(project_id, $2)
    `, projectID, userID)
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

func nextBoardOrder(ctx context.Context, tx *sql.Tx, projectID uuid.UUID, userID uuid.UUID) (int, error) {
	var maxOrder sql.NullInt64
	err := tx.QueryRowContext(ctx, `
        SELECT MAX((status->>'order')::int)
        FROM kanban
        WHERE project_id = $1 AND is_deleted = false AND project_has_access(project_id, $2)
    `, projectID, userID).Scan(&maxOrder)
	if err != nil {
		return 0, err
	}
	if !maxOrder.Valid {
		return 1, nil
	}
	return int(maxOrder.Int64) + 1, nil
}

func extractOrder(status map[string]interface{}) *int {
	if status == nil {
		return nil
	}
	raw, ok := status["order"]
	if !ok {
		return nil
	}
	switch v := raw.(type) {
	case float64:
		val := int(v)
		return &val
	case int:
		val := v
		return &val
	case int64:
		val := int(v)
		return &val
	default:
		return nil
	}
}

func mergeStatusWithOrder(status map[string]interface{}, order int) ([]byte, error) {
	merged := make(map[string]interface{}, len(status)+1)
	for k, v := range status {
		merged[k] = v
	}
	merged["order"] = order
	return json.Marshal(merged)
}

func marshalJSONMap(value map[string]interface{}) ([]byte, error) {
	if value == nil {
		return nil, nil
	}
	return json.Marshal(value)
}

func unmarshalJSONMap(payload []byte) (map[string]interface{}, error) {
	if len(payload) == 0 {
		return nil, nil
	}
	var result map[string]interface{}
	if err := json.Unmarshal(payload, &result); err != nil {
		return nil, err
	}
	return result, nil
}

func nullableUUID(value *uuid.UUID) any {
	if value == nil || *value == uuid.Nil {
		return nil
	}
	return *value
}
