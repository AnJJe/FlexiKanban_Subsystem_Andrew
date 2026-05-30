package chatsync

import (
	"context"
	"database/sql"
	"fmt"
	"os"
	"strings"
	"time"

	"github.com/google/uuid"
	"project-service-main/internal/domain"
)

const (
	defaultMockUserID         = "00000000-0000-0000-0000-000000000001"
	defaultMockUserName       = "Standalone User"
	defaultMockUserEmail      = "standalone@example.local"
	defaultMockProjectID      = "11111111-1111-1111-1111-111111111111"
	defaultMockKanbanID       = "22222222-2222-2222-2222-222222222222"
	defaultMockTaskID         = "33333333-3333-3333-3333-333333333333"
	defaultMockProjectChatID  = "44444444-4444-4444-4444-444444444444"
	defaultMockKanbanChatID   = "55555555-5555-5555-5555-555555555555"
	defaultMockTaskChatID     = "66666666-6666-6666-6666-666666666666"
	defaultMockProjectTitle   = "Mock Project"
	defaultMockKanbanTitle    = "Mock Board"
	defaultMockTaskTitle      = "Mock Task"
	defaultMockProjectChatTTL = "Mock Project Chat"
	defaultMockKanbanChatTTL  = "Mock Board Chat"
	defaultMockTaskChatTTL    = "Mock Task Chat"
)

// MockSeed describes seeded mock entities.
type MockSeed struct {
	UserID          uuid.UUID
	ProjectID       uuid.UUID
	KanbanID        uuid.UUID
	TaskID          uuid.UUID
	ProjectChatID   string
	KanbanChatID    string
	TaskChatID      string
	ProjectChatType domain.ChatType
	KanbanChatType  domain.ChatType
	TaskChatType    domain.ChatType
}

// SeedMock inserts minimal chat metadata for standalone testing.
func SeedMock(ctx context.Context, repo *Repository, cfg Config) (*MockSeed, error) {
	if repo == nil || repo.db == nil {
		return nil, nil
	}
	mock, err := loadMockConfig()
	if err != nil {
		return nil, err
	}

	if err := upsertMockUser(ctx, repo.db, mock); err != nil {
		return nil, err
	}
	if err := upsertMockProject(ctx, repo.db, mock); err != nil {
		return nil, err
	}
	if err := upsertMockKanban(ctx, repo.db, mock); err != nil {
		return nil, err
	}
	if err := upsertMockTask(ctx, repo.db, mock); err != nil {
		return nil, err
	}

	members := []MemberSnapshot{
		{
			UserID:      mock.UserID.String(),
			DisplayName: mock.UserName,
			AvatarURL:   mock.UserAvatarURL,
		},
	}

	projectMeta := ChatMetadata{
		PGID:      mock.ProjectID,
		ChatID:    mock.ProjectChatID,
		ChatType:  domain.ChatTypeProject,
		Title:     mock.ProjectChatTitle,
		AvatarURL: mock.UserAvatarURL,
		Members:   members,
	}
	if err := repo.UpsertChatMetadata(ctx, projectMeta); err != nil {
		return nil, err
	}

	kanbanMeta := ChatMetadata{
		PGID:      mock.KanbanID,
		ChatID:    mock.KanbanChatID,
		ChatType:  domain.ChatTypeKanban,
		Title:     mock.KanbanChatTitle,
		AvatarURL: mock.UserAvatarURL,
		Members:   members,
	}
	if err := repo.UpsertChatMetadata(ctx, kanbanMeta); err != nil {
		return nil, err
	}

	taskMeta := ChatMetadata{
		PGID:      mock.TaskID,
		ChatID:    mock.TaskChatID,
		ChatType:  domain.ChatTypeTask,
		Title:     mock.TaskChatTitle,
		AvatarURL: mock.UserAvatarURL,
		Members:   members,
	}
	if err := repo.UpsertChatMetadata(ctx, taskMeta); err != nil {
		return nil, err
	}

	if err := upsertMockChatLink(ctx, repo.db, mock.ProjectChatID, domain.ChatTypeProject, mock.ProjectID, nil, nil, mock.UserID); err != nil {
		return nil, err
	}
	if err := upsertMockChatLink(ctx, repo.db, mock.KanbanChatID, domain.ChatTypeKanban, mock.ProjectID, &mock.KanbanID, nil, mock.UserID); err != nil {
		return nil, err
	}
	if err := upsertMockChatLink(ctx, repo.db, mock.TaskChatID, domain.ChatTypeTask, mock.ProjectID, &mock.KanbanID, &mock.TaskID, mock.UserID); err != nil {
		return nil, err
	}

	if err := repo.UpsertMapping(ctx, ChatMapping{
		PGID:           mock.ProjectID,
		ExternalChatID: mock.ProjectChatID,
		ExternalDBType: "mock",
		ShardID:        "mock",
		LinkType:       LinkTypeProject,
		SyncStatus:     "synced",
		Meta: map[string]string{
			"mode": "mock",
		},
	}); err != nil {
		return nil, err
	}
	if err := repo.UpsertMapping(ctx, ChatMapping{
		PGID:           mock.KanbanID,
		ExternalChatID: mock.KanbanChatID,
		ExternalDBType: "mock",
		ShardID:        "mock",
		LinkType:       LinkTypeKanban,
		SyncStatus:     "synced",
		Meta: map[string]string{
			"mode": "mock",
		},
	}); err != nil {
		return nil, err
	}
	if err := repo.UpsertMapping(ctx, ChatMapping{
		PGID:           mock.TaskID,
		ExternalChatID: mock.TaskChatID,
		ExternalDBType: "mock",
		ShardID:        "mock",
		LinkType:       LinkTypeTask,
		SyncStatus:     "synced",
		Meta: map[string]string{
			"mode": "mock",
		},
	}); err != nil {
		return nil, err
	}

	seedMessages := []struct {
		linkType LinkType
		pgID     uuid.UUID
		chatID   string
		chatType domain.ChatType
		content  string
	}{
		{LinkTypeProject, mock.ProjectID, mock.ProjectChatID, domain.ChatTypeProject, "Mock project chat message"},
		{LinkTypeKanban, mock.KanbanID, mock.KanbanChatID, domain.ChatTypeKanban, "Mock board chat message"},
		{LinkTypeTask, mock.TaskID, mock.TaskChatID, domain.ChatTypeTask, "Mock task chat message"},
	}

	for _, item := range seedMessages {
		if has, err := hasRecentMessages(ctx, repo.db, item.linkType, item.pgID); err == nil && has {
			continue
		}
		snapshot := MessageSnapshot{
			MessageID: uuid.NewString(),
			ChatID:    item.chatID,
			ChatType:  string(item.chatType),
			Sender: MemberSnapshot{
				UserID:      mock.UserID.String(),
				DisplayName: mock.UserName,
				AvatarURL:   mock.UserAvatarURL,
			},
			EditedAt: time.Now().UTC().Format(time.RFC3339Nano),
			Content:  item.content,
			Status:   "sent",
		}
		_ = repo.AppendRecentMessage(ctx, item.linkType, item.pgID, snapshot, cfg.RecentMessagesCap)
	}

	return &MockSeed{
		UserID:          mock.UserID,
		ProjectID:       mock.ProjectID,
		KanbanID:        mock.KanbanID,
		TaskID:          mock.TaskID,
		ProjectChatID:   mock.ProjectChatID,
		KanbanChatID:    mock.KanbanChatID,
		TaskChatID:      mock.TaskChatID,
		ProjectChatType: domain.ChatTypeProject,
		KanbanChatType:  domain.ChatTypeKanban,
		TaskChatType:    domain.ChatTypeTask,
	}, nil
}

type mockConfig struct {
	UserID           uuid.UUID
	UserName         string
	UserEmail        string
	UserAvatarURL    string
	ProjectID        uuid.UUID
	ProjectTitle     string
	KanbanID         uuid.UUID
	KanbanTitle      string
	TaskID           uuid.UUID
	TaskTitle        string
	ProjectChatID    string
	KanbanChatID     string
	TaskChatID       string
	ProjectChatTitle string
	KanbanChatTitle  string
	TaskChatTitle    string
}

func loadMockConfig() (mockConfig, error) {
	userIDRaw := firstNonEmpty(os.Getenv("CHAT_SYNC_MOCK_USER_ID"), os.Getenv("USER_SYNC_MOCK_ID"), defaultMockUserID)
	userID, err := uuid.Parse(strings.TrimSpace(userIDRaw))
	if err != nil {
		return mockConfig{}, fmt.Errorf("mock user id invalid: %w", err)
	}

	projectIDRaw := firstNonEmpty(os.Getenv("CHAT_SYNC_MOCK_PROJECT_ID"), defaultMockProjectID)
	projectID, err := uuid.Parse(strings.TrimSpace(projectIDRaw))
	if err != nil {
		return mockConfig{}, fmt.Errorf("mock project id invalid: %w", err)
	}

	kanbanIDRaw := firstNonEmpty(os.Getenv("CHAT_SYNC_MOCK_KANBAN_ID"), defaultMockKanbanID)
	kanbanID, err := uuid.Parse(strings.TrimSpace(kanbanIDRaw))
	if err != nil {
		return mockConfig{}, fmt.Errorf("mock kanban id invalid: %w", err)
	}

	taskIDRaw := firstNonEmpty(os.Getenv("CHAT_SYNC_MOCK_TASK_ID"), defaultMockTaskID)
	taskID, err := uuid.Parse(strings.TrimSpace(taskIDRaw))
	if err != nil {
		return mockConfig{}, fmt.Errorf("mock task id invalid: %w", err)
	}

	return mockConfig{
		UserID:           userID,
		UserName:         firstNonEmpty(os.Getenv("CHAT_SYNC_MOCK_USER_NAME"), os.Getenv("USER_SYNC_MOCK_NAME"), defaultMockUserName),
		UserEmail:        firstNonEmpty(os.Getenv("CHAT_SYNC_MOCK_USER_EMAIL"), os.Getenv("USER_SYNC_MOCK_EMAIL"), defaultMockUserEmail),
		UserAvatarURL:    strings.TrimSpace(os.Getenv("CHAT_SYNC_MOCK_USER_AVATAR_URL")),
		ProjectID:        projectID,
		ProjectTitle:     firstNonEmpty(os.Getenv("CHAT_SYNC_MOCK_PROJECT_TITLE"), defaultMockProjectTitle),
		KanbanID:         kanbanID,
		KanbanTitle:      firstNonEmpty(os.Getenv("CHAT_SYNC_MOCK_KANBAN_TITLE"), defaultMockKanbanTitle),
		TaskID:           taskID,
		TaskTitle:        firstNonEmpty(os.Getenv("CHAT_SYNC_MOCK_TASK_TITLE"), defaultMockTaskTitle),
		ProjectChatID:    firstNonEmpty(os.Getenv("CHAT_SYNC_MOCK_PROJECT_CHAT_ID"), defaultMockProjectChatID),
		KanbanChatID:     firstNonEmpty(os.Getenv("CHAT_SYNC_MOCK_KANBAN_CHAT_ID"), defaultMockKanbanChatID),
		TaskChatID:       firstNonEmpty(os.Getenv("CHAT_SYNC_MOCK_TASK_CHAT_ID"), defaultMockTaskChatID),
		ProjectChatTitle: firstNonEmpty(os.Getenv("CHAT_SYNC_MOCK_PROJECT_CHAT_TITLE"), defaultMockProjectChatTTL),
		KanbanChatTitle:  firstNonEmpty(os.Getenv("CHAT_SYNC_MOCK_KANBAN_CHAT_TITLE"), defaultMockKanbanChatTTL),
		TaskChatTitle:    firstNonEmpty(os.Getenv("CHAT_SYNC_MOCK_TASK_CHAT_TITLE"), defaultMockTaskChatTTL),
	}, nil
}

func upsertMockUser(ctx context.Context, db *sql.DB, cfg mockConfig) error {
	if db == nil {
		return nil
	}
	_, err := db.ExecContext(ctx, `
        INSERT INTO users (id, name, avatar_url, email)
        VALUES ($1, $2, $3, $4)
        ON CONFLICT (id) DO UPDATE
        SET name = EXCLUDED.name,
            avatar_url = EXCLUDED.avatar_url,
            email = EXCLUDED.email
    `, cfg.UserID, cfg.UserName, nullIfEmpty(cfg.UserAvatarURL), cfg.UserEmail)
	if err != nil {
		return fmt.Errorf("upsert mock user: %w", err)
	}
	return nil
}

func upsertMockProject(ctx context.Context, db *sql.DB, cfg mockConfig) error {
	_, err := db.ExecContext(ctx, `
        INSERT INTO project (id, user_id, title, comment, is_deleted)
        VALUES ($1, $2, $3, $4, false)
        ON CONFLICT (id) DO UPDATE
        SET title = EXCLUDED.title,
            comment = EXCLUDED.comment,
            is_deleted = false
    `, cfg.ProjectID, cfg.UserID, cfg.ProjectTitle, "mock project for chat")
	if err != nil {
		return fmt.Errorf("upsert mock project: %w", err)
	}
	return nil
}

func upsertMockKanban(ctx context.Context, db *sql.DB, cfg mockConfig) error {
	_, err := db.ExecContext(ctx, `
        INSERT INTO kanban (id, project_id, user_id, title, comment, is_deleted)
        VALUES ($1, $2, $3, $4, $5, false)
        ON CONFLICT (id) DO UPDATE
        SET title = EXCLUDED.title,
            comment = EXCLUDED.comment,
            is_deleted = false
    `, cfg.KanbanID, cfg.ProjectID, cfg.UserID, cfg.KanbanTitle, "mock board for chat")
	if err != nil {
		return fmt.Errorf("upsert mock kanban: %w", err)
	}
	return nil
}

func upsertMockTask(ctx context.Context, db *sql.DB, cfg mockConfig) error {
	_, err := db.ExecContext(ctx, `
        INSERT INTO kanban_task (id, kanban_id, title, description, is_deleted)
        VALUES ($1, $2, $3, $4, false)
        ON CONFLICT (id) DO UPDATE
        SET title = EXCLUDED.title,
            description = EXCLUDED.description,
            is_deleted = false
    `, cfg.TaskID, cfg.KanbanID, cfg.TaskTitle, "mock task for chat")
	if err != nil {
		return fmt.Errorf("upsert mock task: %w", err)
	}
	return nil
}

func upsertMockChatLink(ctx context.Context, db *sql.DB, chatID string, chatType domain.ChatType, projectID uuid.UUID, boardID, taskID *uuid.UUID, createdBy uuid.UUID) error {
	_, err := db.ExecContext(ctx, `
        INSERT INTO chat_link (id, chat_id, chat_type, project_id, board_id, task_id, created_by, created_at)
        VALUES ($1, $2, $3, $4, $5, $6, $7, NOW())
        ON CONFLICT (chat_id) DO NOTHING
    `, uuid.New(), strings.TrimSpace(chatID), string(chatType), projectID, boardID, taskID, createdBy)
	if err != nil {
		return fmt.Errorf("upsert mock chat link: %w", err)
	}
	return nil
}

func hasRecentMessages(ctx context.Context, db *sql.DB, linkType LinkType, pgID uuid.UUID) (bool, error) {
	table, idColumn, err := linkType.Table()
	if err != nil {
		return false, err
	}
	row := db.QueryRowContext(ctx, fmt.Sprintf(`
        SELECT COALESCE(jsonb_array_length(recent_messages), 0)
        FROM %s
        WHERE %s = $1
    `, table, idColumn), pgID)
	var length int
	if err := row.Scan(&length); err != nil {
		if err == sql.ErrNoRows {
			return false, nil
		}
		return false, err
	}
	return length > 0, nil
}

func nullIfEmpty(val string) any {
	trimmed := strings.TrimSpace(val)
	if trimmed == "" {
		return nil
	}
	return trimmed
}
