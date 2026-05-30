package db

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"strings"
	"time"

	"github.com/google/uuid"
	"github.com/lib/pq"
	"project-service-main/internal/domain"
	"project-service-main/internal/ports"
)

// PostgresTaskRepository persists tasks in PostgreSQL.
type PostgresTaskRepository struct {
	conn *sql.DB
}

func NewPostgresTaskRepository(conn *sql.DB) ports.TaskRepository {
	return &PostgresTaskRepository{conn: conn}
}

func (r *PostgresTaskRepository) CreateTask(ctx context.Context, task *domain.Task, projectID uuid.UUID, userID uuid.UUID, columnID uuid.UUID) error {
	if task == nil {
		return domain.ErrInvalidInput
	}

	tx, err := r.conn.BeginTx(ctx, nil)
	if err != nil {
		return err
	}
	defer func() {
		_ = tx.Rollback()
	}()

	if err := ensureBoardOwned(ctx, tx, task.BoardID, projectID, userID); err != nil {
		return err
	}
	if err := ensureColumnOwned(ctx, tx, columnID, task.BoardID, projectID, userID); err != nil {
		return err
	}

	order, err := nextTaskOrder(ctx, tx, task.BoardID, projectID, userID, columnID)
	if err != nil {
		return err
	}

	statusPayload, err := mergeStatusWithOrder(task.Status, order)
	if err != nil {
		return domain.ErrInvalidInput
	}
	sprintPayload, err := marshalJSONMap(task.Sprint)
	if err != nil {
		return domain.ErrInvalidInput
	}

	var visibleRoles any
	if len(task.VisibleForRoles) > 0 {
		visibleRoles = pq.Array(task.VisibleForRoles)
	}
	var parentIDs any
	if len(task.ParentTaskIDs) > 0 {
		parentIDs = pq.Array(task.ParentTaskIDs)
	}

	_, err = tx.ExecContext(ctx, `
        INSERT INTO kanban_task (id, kanban_id, title, description, is_deleted, status, comment, visible_for_roles, parent_tasks_id, sub_project_id, priority, sprint, difficulty_of_implementation, color_indication)
        VALUES ($1, $2, $3, $4, false, $5, $6, $7, $8, $9, $10, $11, $12, $13)
    `,
		task.ID,
		task.BoardID,
		task.Title,
		nullableString(task.Description),
		nullableJSON(statusPayload),
		nullableString(task.Comment),
		visibleRoles,
		parentIDs,
		nullableUUID(task.SubProjectID),
		nullableString(task.Priority),
		nullableJSON(sprintPayload),
		nullableString(task.Difficulty),
		nullableString(task.ColorIndication),
	)
	if err != nil {
		return err
	}

	if task.StartDate != nil || task.EndDate != nil {
		if err := upsertTaskTime(ctx, tx, task.ID, task.StartDate, task.EndDate, task.StartDate != nil, task.EndDate != nil); err != nil {
			return err
		}
	}

	if _, err := tx.ExecContext(ctx, `
        INSERT INTO kanban_task_column (id, "column")
        VALUES ($1, $2)
    `, task.ID, columnID); err != nil {
		return err
	}

	if err := tx.Commit(); err != nil {
		return err
	}

	statusMap, _ := unmarshalJSONMap(statusPayload)
	task.Status = statusMap
	task.Position = extractOrder(statusMap)
	task.ColumnID = &columnID
	return nil
}

func (r *PostgresTaskRepository) UpdateTask(ctx context.Context, update *domain.TaskUpdate) error {
	if update == nil {
		return domain.ErrInvalidInput
	}

	setClauses := make([]string, 0, 10)
	args := make([]any, 0, 14)
	idx := 1

	if update.Title != nil {
		setClauses = append(setClauses, fmt.Sprintf("title = $%d", idx))
		args = append(args, *update.Title)
		idx++
	}
	if update.SubProjectSet {
		setClauses = append(setClauses, fmt.Sprintf("sub_project_id = $%d", idx))
		args = append(args, nullableUUID(update.SubProjectID))
		idx++
	}
	if update.Description != nil {
		setClauses = append(setClauses, fmt.Sprintf("description = $%d", idx))
		args = append(args, *update.Description)
		idx++
	}
	if update.Comment != nil {
		setClauses = append(setClauses, fmt.Sprintf("comment = $%d", idx))
		args = append(args, *update.Comment)
		idx++
	}
	if update.Status != nil {
		payload, err := marshalJSONMap(*update.Status)
		if err != nil {
			return domain.ErrInvalidInput
		}
		// Через оператор || делаем именно поверхностный merge JSONB:
		// новые ключи из patch побеждают, а весь остальной status в БД сохраняется без полной перезаписи.
		setClauses = append(setClauses, fmt.Sprintf("status = COALESCE(t.status, '{}'::jsonb) || $%d", idx))
		args = append(args, nullableJSON(payload))
		idx++
	}
	if update.VisibleForRoles != nil {
		setClauses = append(setClauses, fmt.Sprintf("visible_for_roles = $%d", idx))
		args = append(args, pq.Array(*update.VisibleForRoles))
		idx++
	}
	if update.ParentTaskIDs != nil {
		setClauses = append(setClauses, fmt.Sprintf("parent_tasks_id = $%d", idx))
		args = append(args, pq.Array(*update.ParentTaskIDs))
		idx++
	}
	if update.Priority != nil {
		setClauses = append(setClauses, fmt.Sprintf("priority = $%d", idx))
		args = append(args, *update.Priority)
		idx++
	}
	if update.Sprint != nil {
		payload, err := marshalJSONMap(*update.Sprint)
		if err != nil {
			return domain.ErrInvalidInput
		}
		setClauses = append(setClauses, fmt.Sprintf("sprint = $%d", idx))
		args = append(args, nullableJSON(payload))
		idx++
	}
	if update.Difficulty != nil {
		setClauses = append(setClauses, fmt.Sprintf("difficulty_of_implementation = $%d", idx))
		args = append(args, *update.Difficulty)
		idx++
	}
	if update.ColorIndication != nil {
		setClauses = append(setClauses, fmt.Sprintf("color_indication = $%d", idx))
		args = append(args, *update.ColorIndication)
		idx++
	}
	if len(setClauses) == 0 && !update.StartDateSet && !update.EndDateSet {
		return domain.ErrInvalidInput
	}

	tx, err := r.conn.BeginTx(ctx, nil)
	if err != nil {
		return err
	}
	defer func() {
		_ = tx.Rollback()
	}()

	if len(setClauses) > 0 {
		args = append(args, update.ID, update.BoardID, update.ProjectID, update.UserID)
		query := fmt.Sprintf(`
        UPDATE kanban_task t
        SET %s
        FROM kanban k
        WHERE t.id = $%d
          AND t.kanban_id = $%d
          AND k.id = t.kanban_id
          AND k.project_id = $%d
          AND project_has_access(k.project_id, $%d)
          AND t.is_deleted = false
          AND k.is_deleted = false
    `, strings.Join(setClauses, ", "), idx, idx+1, idx+2, idx+3)

		result, err := tx.ExecContext(ctx, query, args...)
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
	} else {
		if err := ensureTaskOwned(ctx, tx, update.ID, update.BoardID, update.ProjectID, update.UserID); err != nil {
			return err
		}
	}

	if update.StartDateSet || update.EndDateSet {
		if err := upsertTaskTime(ctx, tx, update.ID, update.StartDate, update.EndDate, update.StartDateSet, update.EndDateSet); err != nil {
			return err
		}
	}

	if err := tx.Commit(); err != nil {
		return err
	}
	return nil
}

func (r *PostgresTaskRepository) DeleteTask(ctx context.Context, id uuid.UUID, boardID uuid.UUID, projectID uuid.UUID, userID uuid.UUID) error {
	result, err := r.conn.ExecContext(ctx, `
        UPDATE kanban_task t
        SET is_deleted = true
        FROM kanban k
        WHERE t.id = $1
          AND t.kanban_id = $2
          AND k.id = t.kanban_id
          AND k.project_id = $3
          AND project_has_access(k.project_id, $4)
          AND t.is_deleted = false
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

func (r *PostgresTaskRepository) GetTaskByID(ctx context.Context, id uuid.UUID, boardID uuid.UUID, projectID uuid.UUID, userID uuid.UUID) (*domain.Task, error) {
	row := r.conn.QueryRowContext(ctx, `
        SELECT t.id,
               t.kanban_id,
               kc."column",
               t.sub_project_id,
               kt.start_date,
               kt.end_date,
               t.title,
               t.title_moderated,
               t.description,
               t.description_moderated,
               t.is_deleted,
               t.status,
               t.comment,
               t.comment_moderated,
               t.visible_for_roles,
               t.parent_tasks_id,
               t.priority,
               t.sprint,
               t.difficulty_of_implementation,
               t.color_indication
        FROM kanban_task t
        JOIN kanban k ON k.id = t.kanban_id
        LEFT JOIN kanban_task_column kc ON kc.id = t.id
        LEFT JOIN kanban_task_time kt ON kt.id = t.id
        WHERE t.id = $1
          AND t.kanban_id = $2
          AND k.project_id = $3
          AND project_has_access(k.project_id, $4)
          AND t.is_deleted = false
          AND k.is_deleted = false
    `, id, boardID, projectID, userID)

	task, err := scanTask(row)
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return nil, domain.ErrNotFound
		}
		return nil, err
	}
	return task, nil
}

func (r *PostgresTaskRepository) ListTasksByBoard(ctx context.Context, boardID uuid.UUID, projectID uuid.UUID, userID uuid.UUID) ([]*domain.Task, error) {
	rows, err := r.conn.QueryContext(ctx, `
        SELECT t.id,
               t.kanban_id,
               kc."column",
               t.sub_project_id,
               kt.start_date,
               kt.end_date,
               t.title,
               t.title_moderated,
               t.description,
               t.description_moderated,
               t.is_deleted,
               t.status,
               t.comment,
               t.comment_moderated,
               t.visible_for_roles,
               t.parent_tasks_id,
               t.priority,
               t.sprint,
               t.difficulty_of_implementation,
               t.color_indication
        FROM kanban_task t
        JOIN kanban k ON k.id = t.kanban_id
        LEFT JOIN kanban_task_column kc ON kc.id = t.id
        LEFT JOIN kanban_task_time kt ON kt.id = t.id
        WHERE t.kanban_id = $1
          AND k.project_id = $2
          AND project_has_access(k.project_id, $3)
          AND t.is_deleted = false
          AND k.is_deleted = false
        ORDER BY COALESCE((t.status->>'order')::int, 0), t.title
    `, boardID, projectID, userID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var tasks []*domain.Task
	for rows.Next() {
		task, err := scanTask(rows)
		if err != nil {
			return nil, err
		}
		tasks = append(tasks, task)
	}
	if err := rows.Err(); err != nil {
		return nil, err
	}
	return tasks, nil
}

func (r *PostgresTaskRepository) GetTasksByIDs(ctx context.Context, boardID uuid.UUID, projectID uuid.UUID, userID uuid.UUID, ids []uuid.UUID) ([]*domain.Task, error) {
	if len(ids) == 0 {
		return []*domain.Task{}, nil
	}
	rows, err := r.conn.QueryContext(ctx, `
        SELECT t.id,
               t.kanban_id,
               kc."column",
               t.sub_project_id,
               kt.start_date,
               kt.end_date,
               t.title,
               t.title_moderated,
               t.description,
               t.description_moderated,
               t.is_deleted,
               t.status,
               t.comment,
               t.comment_moderated,
               t.visible_for_roles,
               t.parent_tasks_id,
               t.priority,
               t.sprint,
               t.difficulty_of_implementation,
               t.color_indication
        FROM kanban_task t
        JOIN kanban k ON k.id = t.kanban_id
        LEFT JOIN kanban_task_column kc ON kc.id = t.id
        LEFT JOIN kanban_task_time kt ON kt.id = t.id
        WHERE t.kanban_id = $1
          AND k.project_id = $2
          AND project_has_access(k.project_id, $3)
          AND t.id = ANY($4)
          AND t.is_deleted = false
          AND k.is_deleted = false
    `, boardID, projectID, userID, pq.Array(ids))
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var tasks []*domain.Task
	for rows.Next() {
		task, err := scanTask(rows)
		if err != nil {
			return nil, err
		}
		tasks = append(tasks, task)
	}
	if err := rows.Err(); err != nil {
		return nil, err
	}
	return tasks, nil
}

func (r *PostgresTaskRepository) ListTasksBySubProjectID(ctx context.Context, subProjectID uuid.UUID, userID uuid.UUID) ([]*domain.Task, error) {
	rows, err := r.conn.QueryContext(ctx, `
        SELECT t.id,
               t.kanban_id,
               kc."column",
               t.sub_project_id,
               kt.start_date,
               kt.end_date,
               t.title,
               t.title_moderated,
               t.description,
               t.description_moderated,
               t.is_deleted,
               t.status,
               t.comment,
               t.comment_moderated,
               t.visible_for_roles,
               t.parent_tasks_id,
               t.priority,
               t.sprint,
               t.difficulty_of_implementation,
               t.color_indication
        FROM kanban_task t
        JOIN kanban k ON k.id = t.kanban_id
        LEFT JOIN kanban_task_column kc ON kc.id = t.id
        LEFT JOIN kanban_task_time kt ON kt.id = t.id
        WHERE t.sub_project_id = $1
          AND project_has_access(k.project_id, $2)
          AND t.is_deleted = false
          AND k.is_deleted = false
    `, subProjectID, userID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var tasks []*domain.Task
	for rows.Next() {
		task, err := scanTask(rows)
		if err != nil {
			return nil, err
		}
		tasks = append(tasks, task)
	}
	if err := rows.Err(); err != nil {
		return nil, err
	}
	return tasks, nil
}

func (r *PostgresTaskRepository) MoveTask(ctx context.Context, taskID uuid.UUID, boardID uuid.UUID, projectID uuid.UUID, userID uuid.UUID, toColumnID uuid.UUID, orderedIDs []uuid.UUID, position *int) error {
	tx, err := r.conn.BeginTx(ctx, nil)
	if err != nil {
		return err
	}
	defer func() {
		_ = tx.Rollback()
	}()

	if err := ensureBoardOwned(ctx, tx, boardID, projectID, userID); err != nil {
		return err
	}
	if err := ensureColumnOwned(ctx, tx, toColumnID, boardID, projectID, userID); err != nil {
		return err
	}

	if len(orderedIDs) > 0 {
		existing, err := fetchTaskIDs(ctx, tx, boardID, projectID, userID)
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
                INSERT INTO kanban_task_column (id, "column")
                VALUES ($1, $2)
                ON CONFLICT (id) DO UPDATE SET "column" = EXCLUDED."column"
            `, id, toColumnID); err != nil {
				return err
			}
			// При reorder пачки задач пишем только `status.order`,
			// потому что остальная часть JSONB status не должна измениться от одного перемещения.
			if _, err := tx.ExecContext(ctx, `
                UPDATE kanban_task t
                SET status = jsonb_set(COALESCE(t.status, '{}'::jsonb), '{order}', to_jsonb($1::int), true)
                FROM kanban k
                WHERE t.id = $2
                  AND t.kanban_id = $3
                  AND k.id = t.kanban_id
                  AND k.project_id = $4
                  AND project_has_access(k.project_id, $5)
                  AND t.is_deleted = false
                  AND k.is_deleted = false
            `, order, id, boardID, projectID, userID); err != nil {
				// order живёт внутри JSONB status по legacy-контракту фронта,
				// поэтому при reorder меняем только один ключ, а не пересобираем весь status.
				return err
			}
		}
	} else {
		if err := ensureTaskOwned(ctx, tx, taskID, boardID, projectID, userID); err != nil {
			return err
		}
		if _, err := tx.ExecContext(ctx, `
            INSERT INTO kanban_task_column (id, "column")
            VALUES ($1, $2)
            ON CONFLICT (id) DO UPDATE SET "column" = EXCLUDED."column"
        `, taskID, toColumnID); err != nil {
			return err
		}

		order := 0
		if position != nil {
			order = *position
		} else {
			maxOrder, err := nextTaskOrder(ctx, tx, boardID, projectID, userID, toColumnID)
			if err != nil {
				return err
			}
			order = maxOrder
		}

		// Для single move применяем ту же точечную стратегию:
		// меняем только `status.order`, а не пересобираем весь JSONB руками в приложении.
		if _, err := tx.ExecContext(ctx, `
            UPDATE kanban_task t
            SET status = jsonb_set(COALESCE(t.status, '{}'::jsonb), '{order}', to_jsonb($1::int), true)
            FROM kanban k
            WHERE t.id = $2
              AND t.kanban_id = $3
              AND k.id = t.kanban_id
              AND k.project_id = $4
              AND project_has_access(k.project_id, $5)
              AND t.is_deleted = false
              AND k.is_deleted = false
        `, order, taskID, boardID, projectID, userID); err != nil {
			// Даже при переносе одной задачи обновляем только status.order,
			// чтобы не затронуть соседние JSONB-поля вроде done/favorite/style.
			return err
		}
	}

	if err := tx.Commit(); err != nil {
		return err
	}
	return nil
}

func (r *PostgresTaskRepository) AddTaskFile(ctx context.Context, f *domain.TaskFile, projectID uuid.UUID, userID uuid.UUID) error {
	if f == nil {
		return domain.ErrInvalidInput
	}
	result, err := r.conn.ExecContext(ctx, `
        INSERT INTO kanban_task_files (id, kanban_task_id, file_url, file_type, needs_blur, moderation_pending, moderation_hash, uploaded_at)
        SELECT $1, $2, $3, $4, $5, $6, $7, $8
        WHERE EXISTS (
            SELECT 1
            FROM kanban_task t
            JOIN kanban k ON k.id = t.kanban_id
            WHERE t.id = $2 AND k.project_id = $9 AND project_has_access(k.project_id, $10) AND t.is_deleted = false AND k.is_deleted = false
        )
    `, f.ID, f.TaskID, f.FileURL, f.FileType, f.NeedsBlur, f.ModerationPending, nullableString(f.ModerationHash), f.UploadedAt, projectID, userID)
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

func (r *PostgresTaskRepository) GetTaskFileByID(ctx context.Context, fileID uuid.UUID, userID uuid.UUID) (*domain.TaskFile, error) {
	row := r.conn.QueryRowContext(ctx, `
        SELECT kf.id, kf.kanban_task_id, kf.file_url, kf.file_type, kf.needs_blur, kf.moderation_pending, kf.moderation_hash, kf.uploaded_at
        FROM kanban_task_files kf
        JOIN kanban_task t ON t.id = kf.kanban_task_id
        JOIN kanban k ON k.id = t.kanban_id
        WHERE kf.id = $1 AND project_has_access(k.project_id, $2) AND t.is_deleted = false AND k.is_deleted = false
    `, fileID, userID)

	var file domain.TaskFile
	var moderationHash sql.NullString
	if err := row.Scan(&file.ID, &file.TaskID, &file.FileURL, &file.FileType, &file.NeedsBlur, &file.ModerationPending, &moderationHash, &file.UploadedAt); err != nil {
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

func (r *PostgresTaskRepository) ListTaskFiles(ctx context.Context, taskID uuid.UUID, userID uuid.UUID) ([]*domain.TaskFile, error) {
	rows, err := r.conn.QueryContext(ctx, `
        SELECT kf.id, kf.kanban_task_id, kf.file_url, kf.file_type, kf.needs_blur, kf.moderation_pending, kf.moderation_hash, kf.uploaded_at
        FROM kanban_task_files kf
        JOIN kanban_task t ON t.id = kf.kanban_task_id
        JOIN kanban k ON k.id = t.kanban_id
        WHERE kf.kanban_task_id = $1 AND project_has_access(k.project_id, $2) AND t.is_deleted = false AND k.is_deleted = false
        ORDER BY kf.uploaded_at DESC
    `, taskID, userID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var files []*domain.TaskFile
	for rows.Next() {
		var file domain.TaskFile
		var moderationHash sql.NullString
		if err := rows.Scan(&file.ID, &file.TaskID, &file.FileURL, &file.FileType, &file.NeedsBlur, &file.ModerationPending, &moderationHash, &file.UploadedAt); err != nil {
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

func (r *PostgresTaskRepository) CountTaskFiles(ctx context.Context, taskID uuid.UUID, userID uuid.UUID) (int, error) {
	var count int
	if err := r.conn.QueryRowContext(ctx, `
        SELECT COUNT(*)
        FROM kanban_task_files kf
        JOIN kanban_task t ON t.id = kf.kanban_task_id
        JOIN kanban k ON k.id = t.kanban_id
        WHERE kf.kanban_task_id = $1 AND project_has_access(k.project_id, $2) AND t.is_deleted = false AND k.is_deleted = false
    `, taskID, userID).Scan(&count); err != nil {
		return 0, err
	}
	return count, nil
}

func (r *PostgresTaskRepository) DeleteTaskFile(ctx context.Context, fileID uuid.UUID, userID uuid.UUID) error {
	result, err := r.conn.ExecContext(ctx, `
        DELETE FROM kanban_task_files
        WHERE id = $1 AND kanban_task_id IN (
            SELECT t.id
            FROM kanban_task t
            JOIN kanban k ON k.id = t.kanban_id
            WHERE project_has_access(k.project_id, $2) AND t.is_deleted = false AND k.is_deleted = false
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

func (r *PostgresTaskRepository) UpsertTaskKanoAnalysis(ctx context.Context, taskID uuid.UUID, boardID uuid.UUID, projectID uuid.UUID, userID uuid.UUID, status string, rating *int64, comment *string) error {
	tx, err := r.conn.BeginTx(ctx, nil)
	if err != nil {
		return err
	}
	defer func() {
		_ = tx.Rollback()
	}()

	if err := ensureTaskOwned(ctx, tx, taskID, boardID, projectID, userID); err != nil {
		return err
	}

	commentProvided := comment != nil
	var commentValue any
	if commentProvided {
		commentValue = *comment
	}

	if _, err := tx.ExecContext(ctx, `
        INSERT INTO kano_task (
            id, kanban_id, title, description, performing, performing_img,
            is_deleted, status, comment, visible_for_roles
        )
        SELECT t.id,
               t.kanban_id,
               t.title,
               t.description,
               NULL,
               NULL,
               false,
               COALESCE(kt.status, '{}'::jsonb),
               CASE WHEN $1 THEN $2 ELSE t.comment END,
               t.visible_for_roles
        FROM kanban_task t
        LEFT JOIN kano_task kt ON kt.id = t.id
        WHERE t.id = $3
        ON CONFLICT (id) DO UPDATE
        SET kanban_id = EXCLUDED.kanban_id,
            title = EXCLUDED.title,
            description = EXCLUDED.description,
            is_deleted = false,
            status = EXCLUDED.status,
            comment = CASE WHEN $1 THEN EXCLUDED.comment ELSE kano_task.comment END,
            visible_for_roles = EXCLUDED.visible_for_roles
    `, commentProvided, commentValue, taskID); err != nil {
		return err
	}

	if _, err := tx.ExecContext(ctx, `
        INSERT INTO kano_task_status (id, status)
        VALUES ($1, $2)
        ON CONFLICT (id) DO UPDATE SET status = EXCLUDED.status
    `, taskID, status); err != nil {
		return err
	}

	if rating != nil {
		if _, err := tx.ExecContext(ctx, `
            INSERT INTO kano_task_rating (id, quanity, sum)
            VALUES ($1, 1, $2)
            ON CONFLICT (id) DO UPDATE
            SET quanity = EXCLUDED.quanity,
                sum = EXCLUDED.sum
        `, taskID, *rating); err != nil {
			return err
		}
	}

	if _, err := tx.ExecContext(ctx, `
        INSERT INTO kano_task_column (id, "column")
        SELECT kc.id, kc."column"
        FROM kanban_task_column kc
        WHERE kc.id = $1
        ON CONFLICT (id) DO UPDATE SET "column" = EXCLUDED."column"
    `, taskID); err != nil {
		return err
	}

	return tx.Commit()
}

func (r *PostgresTaskRepository) UpsertTaskMoscowAnalysis(ctx context.Context, taskID uuid.UUID, boardID uuid.UUID, projectID uuid.UUID, userID uuid.UUID, status string, rating *int64, comment *string) error {
	tx, err := r.conn.BeginTx(ctx, nil)
	if err != nil {
		return err
	}
	defer func() {
		_ = tx.Rollback()
	}()

	if err := ensureTaskOwned(ctx, tx, taskID, boardID, projectID, userID); err != nil {
		return err
	}

	commentProvided := comment != nil
	var commentValue any
	if commentProvided {
		commentValue = *comment
	}

	if _, err := tx.ExecContext(ctx, `
        INSERT INTO moscow_task (
            id, kanban_id, title, description, performing, performing_img,
            is_deleted, status, comment, visible_for_roles
        )
        SELECT t.id,
               t.kanban_id,
               t.title,
               t.description,
               NULL,
               NULL,
               false,
               COALESCE(mt.status, '{}'::jsonb),
               CASE WHEN $1 THEN $2 ELSE t.comment END,
               t.visible_for_roles
        FROM kanban_task t
        LEFT JOIN moscow_task mt ON mt.id = t.id
        WHERE t.id = $3
        ON CONFLICT (id) DO UPDATE
        SET kanban_id = EXCLUDED.kanban_id,
            title = EXCLUDED.title,
            description = EXCLUDED.description,
            is_deleted = false,
            status = EXCLUDED.status,
            comment = CASE WHEN $1 THEN EXCLUDED.comment ELSE moscow_task.comment END,
            visible_for_roles = EXCLUDED.visible_for_roles
    `, commentProvided, commentValue, taskID); err != nil {
		return err
	}

	if _, err := tx.ExecContext(ctx, `
        INSERT INTO moscow_task_status (id, status)
        VALUES ($1, $2)
        ON CONFLICT (id) DO UPDATE SET status = EXCLUDED.status
    `, taskID, status); err != nil {
		return err
	}

	if rating != nil {
		if _, err := tx.ExecContext(ctx, `
            INSERT INTO moscow_task_rating (id, quanity, sum)
            VALUES ($1, 1, $2)
            ON CONFLICT (id) DO UPDATE
            SET quanity = EXCLUDED.quanity,
                sum = EXCLUDED.sum
        `, taskID, *rating); err != nil {
			return err
		}
	}

	if _, err := tx.ExecContext(ctx, `
        INSERT INTO moscow_task_column (id, "column")
        SELECT kc.id, kc."column"
        FROM kanban_task_column kc
        WHERE kc.id = $1
        ON CONFLICT (id) DO UPDATE SET "column" = EXCLUDED."column"
    `, taskID); err != nil {
		return err
	}

	return tx.Commit()
}

func (r *PostgresTaskRepository) GetTaskKanoAnalysis(ctx context.Context, taskID uuid.UUID, boardID uuid.UUID, projectID uuid.UUID, userID uuid.UUID) (*domain.TaskAnalysisAspect, error) {
	return r.getTaskAnalysisAspect(ctx, taskID, boardID, projectID, userID, `
        SELECT ka.id::text,
               ks.status,
               kr.quanity,
               kr.sum,
               ka.comment
        FROM kanban_task t
        JOIN kanban k ON k.id = t.kanban_id
        LEFT JOIN kano_task ka ON ka.id = t.id AND ka.is_deleted = false
        LEFT JOIN kano_task_status ks ON ks.id = t.id
        LEFT JOIN kano_task_rating kr ON kr.id = t.id
        WHERE t.id = $1
          AND t.kanban_id = $2
          AND k.project_id = $3
          AND project_has_access(k.project_id, $4)
          AND t.is_deleted = false
          AND k.is_deleted = false
    `)
}

func (r *PostgresTaskRepository) GetTaskMoscowAnalysis(ctx context.Context, taskID uuid.UUID, boardID uuid.UUID, projectID uuid.UUID, userID uuid.UUID) (*domain.TaskAnalysisAspect, error) {
	return r.getTaskAnalysisAspect(ctx, taskID, boardID, projectID, userID, `
        SELECT ma.id::text,
               ms.status,
               mr.quanity,
               mr.sum,
               ma.comment
        FROM kanban_task t
        JOIN kanban k ON k.id = t.kanban_id
        LEFT JOIN moscow_task ma ON ma.id = t.id AND ma.is_deleted = false
        LEFT JOIN moscow_task_status ms ON ms.id = t.id
        LEFT JOIN moscow_task_rating mr ON mr.id = t.id
        WHERE t.id = $1
          AND t.kanban_id = $2
          AND k.project_id = $3
          AND project_has_access(k.project_id, $4)
          AND t.is_deleted = false
          AND k.is_deleted = false
    `)
}

func (r *PostgresTaskRepository) getTaskAnalysisAspect(ctx context.Context, taskID uuid.UUID, boardID uuid.UUID, projectID uuid.UUID, userID uuid.UUID, query string) (*domain.TaskAnalysisAspect, error) {
	row := r.conn.QueryRowContext(ctx, query, taskID, boardID, projectID, userID)

	var (
		analysisID sql.NullString
		status     sql.NullString
		quantity   sql.NullInt64
		sum        sql.NullInt64
		comment    sql.NullString
	)
	if err := row.Scan(&analysisID, &status, &quantity, &sum, &comment); err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return nil, domain.ErrNotFound
		}
		return nil, err
	}

	if !analysisID.Valid && !status.Valid && !quantity.Valid && !sum.Valid && !comment.Valid {
		return nil, nil
	}

	aspect := &domain.TaskAnalysisAspect{}
	if status.Valid {
		aspect.Status = status.String
	}
	if quantity.Valid {
		aspect.RatingQuantity = quantity.Int64
	}
	if sum.Valid {
		aspect.RatingSum = sum.Int64
	}
	if aspect.RatingQuantity > 0 {
		avg := float64(aspect.RatingSum) / float64(aspect.RatingQuantity)
		aspect.RatingAverage = &avg
	}
	if comment.Valid {
		value := comment.String
		aspect.Comment = &value
	}
	return aspect, nil
}

type taskScanner interface {
	Scan(dest ...any) error
}

func scanTask(scanner taskScanner) (*domain.Task, error) {
	var (
		task                 domain.Task
		description          sql.NullString
		titleModerated       sql.NullString
		descriptionModerated sql.NullString
		subProjectRaw        sql.NullString
		startDateRaw         sql.NullTime
		endDateRaw           sql.NullTime
		statusPayload        []byte
		comment              sql.NullString
		commentModerated     sql.NullString
		visibleRoles         []string
		parentIDs            []uuid.UUID
		priority             sql.NullString
		sprintPayload        []byte
		difficulty           sql.NullString
		colorIndication      sql.NullString
		columnIDRaw          sql.NullString
	)

	if err := scanner.Scan(
		&task.ID,
		&task.BoardID,
		&columnIDRaw,
		&subProjectRaw,
		&startDateRaw,
		&endDateRaw,
		&task.Title,
		&titleModerated,
		&description,
		&descriptionModerated,
		&task.IsDeleted,
		&statusPayload,
		&comment,
		&commentModerated,
		pq.Array(&visibleRoles),
		pq.Array(&parentIDs),
		&priority,
		&sprintPayload,
		&difficulty,
		&colorIndication,
	); err != nil {
		return nil, err
	}

	if columnIDRaw.Valid {
		if parsed, err := uuid.Parse(columnIDRaw.String); err == nil {
			task.ColumnID = &parsed
		}
	}
	if subProjectRaw.Valid {
		if parsed, err := uuid.Parse(subProjectRaw.String); err == nil {
			task.SubProjectID = &parsed
		}
	}
	if startDateRaw.Valid {
		task.StartDate = &startDateRaw.Time
	}
	if endDateRaw.Valid {
		task.EndDate = &endDateRaw.Time
	}
	if description.Valid {
		task.Description = &description.String
	}
	if titleModerated.Valid {
		task.TitleModerated = &titleModerated.String
	}
	if descriptionModerated.Valid {
		task.DescriptionModerated = &descriptionModerated.String
	}
	if comment.Valid {
		task.Comment = &comment.String
	}
	if commentModerated.Valid {
		task.CommentModerated = &commentModerated.String
	}
	if priority.Valid {
		task.Priority = &priority.String
	}
	if difficulty.Valid {
		task.Difficulty = &difficulty.String
	}
	if colorIndication.Valid {
		task.ColorIndication = &colorIndication.String
	}
	task.VisibleForRoles = visibleRoles
	task.ParentTaskIDs = parentIDs

	statusMap, err := unmarshalJSONMap(statusPayload)
	if err != nil {
		return nil, err
	}
	task.Status = statusMap
	task.Position = extractOrder(statusMap)

	if len(sprintPayload) > 0 {
		sprintMap, err := unmarshalJSONMap(sprintPayload)
		if err != nil {
			return nil, err
		}
		task.Sprint = sprintMap
	}

	return &task, nil
}

type sqlExecutor interface {
	ExecContext(ctx context.Context, query string, args ...any) (sql.Result, error)
}

func upsertTaskTime(ctx context.Context, exec sqlExecutor, taskID uuid.UUID, startDate *time.Time, endDate *time.Time, startSet bool, endSet bool) error {
	if !startSet && !endSet {
		return nil
	}
	_, err := exec.ExecContext(ctx, `
        INSERT INTO kanban_task_time (id, start_date, end_date)
        VALUES ($1, $2, $3)
        ON CONFLICT (id) DO UPDATE
        SET start_date = CASE WHEN $4 THEN $2 ELSE kanban_task_time.start_date END,
            end_date = CASE WHEN $5 THEN $3 ELSE kanban_task_time.end_date END
    `, taskID, startDate, endDate, startSet, endSet)
	return err
}

func ensureColumnOwned(ctx context.Context, tx *sql.Tx, columnID uuid.UUID, boardID uuid.UUID, projectID uuid.UUID, userID uuid.UUID) error {
	var exists bool
	if err := tx.QueryRowContext(ctx, `
        SELECT EXISTS (
            SELECT 1
            FROM columns c
            JOIN kanban k ON k.id = c.kanban_id
            WHERE c.id = $1
              AND c.kanban_id = $2
              AND k.project_id = $3
              AND project_has_access(k.project_id, $4)
              AND c.is_deleted = false
              AND k.is_deleted = false
        )
    `, columnID, boardID, projectID, userID).Scan(&exists); err != nil {
		return err
	}
	if !exists {
		return domain.ErrNotFound
	}
	return nil
}

func ensureTaskOwned(ctx context.Context, tx *sql.Tx, taskID uuid.UUID, boardID uuid.UUID, projectID uuid.UUID, userID uuid.UUID) error {
	var exists bool
	if err := tx.QueryRowContext(ctx, `
        SELECT EXISTS (
            SELECT 1
            FROM kanban_task t
            JOIN kanban k ON k.id = t.kanban_id
            WHERE t.id = $1
              AND t.kanban_id = $2
              AND k.project_id = $3
              AND project_has_access(k.project_id, $4)
              AND t.is_deleted = false
              AND k.is_deleted = false
        )
    `, taskID, boardID, projectID, userID).Scan(&exists); err != nil {
		return err
	}
	if !exists {
		return domain.ErrNotFound
	}
	return nil
}

func fetchTaskIDs(ctx context.Context, tx *sql.Tx, boardID uuid.UUID, projectID uuid.UUID, userID uuid.UUID) (map[uuid.UUID]struct{}, error) {
	rows, err := tx.QueryContext(ctx, `
        SELECT t.id
        FROM kanban_task t
        JOIN kanban k ON k.id = t.kanban_id
        WHERE t.kanban_id = $1
          AND k.project_id = $2
          AND project_has_access(k.project_id, $3)
          AND t.is_deleted = false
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

func nextTaskOrder(ctx context.Context, tx *sql.Tx, boardID uuid.UUID, projectID uuid.UUID, userID uuid.UUID, columnID uuid.UUID) (int, error) {
	var maxOrder sql.NullInt64
	err := tx.QueryRowContext(ctx, `
        SELECT MAX((t.status->>'order')::int)
        FROM kanban_task t
        JOIN kanban_task_column kc ON kc.id = t.id
        JOIN kanban k ON k.id = t.kanban_id
        WHERE t.kanban_id = $1
          AND k.project_id = $2
          AND project_has_access(k.project_id, $3)
          AND kc."column" = $4
          AND t.is_deleted = false
          AND k.is_deleted = false
    `, boardID, projectID, userID, columnID).Scan(&maxOrder)
	if err != nil {
		return 0, err
	}
	if !maxOrder.Valid {
		return 1, nil
	}
	return int(maxOrder.Int64) + 1, nil
}
