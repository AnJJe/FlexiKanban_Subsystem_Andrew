package app

import (
	"context"
	"errors"
	"testing"

	"github.com/google/uuid"
	"project-service-main/internal/domain"
	"project-service-main/internal/ports"
)

type mockChatProvisioner struct {
	inputs []ports.CreateChatInput
	err    error
}

func (m *mockChatProvisioner) CreateChat(ctx context.Context, input ports.CreateChatInput) error {
	if m.err != nil {
		return m.err
	}
	m.inputs = append(m.inputs, input)
	return nil
}

type mockProjectRepositoryForAutoChat struct {
	project *domain.Project
	err     error
}

func (m *mockProjectRepositoryForAutoChat) Create(context.Context, *domain.Project) error {
	return nil
}
func (m *mockProjectRepositoryForAutoChat) Update(context.Context, *domain.ProjectUpdate) error {
	return nil
}
func (m *mockProjectRepositoryForAutoChat) Delete(context.Context, uuid.UUID, uuid.UUID) error {
	return nil
}
func (m *mockProjectRepositoryForAutoChat) GetByID(context.Context, uuid.UUID, uuid.UUID) (*domain.Project, error) {
	if m.err != nil {
		return nil, m.err
	}
	return m.project, nil
}
func (m *mockProjectRepositoryForAutoChat) GetByIDs(context.Context, []uuid.UUID, uuid.UUID) ([]*domain.Project, error) {
	return nil, nil
}
func (m *mockProjectRepositoryForAutoChat) ListByUser(context.Context, uuid.UUID) ([]*domain.Project, error) {
	return nil, nil
}
func (m *mockProjectRepositoryForAutoChat) CountByUser(context.Context, uuid.UUID) (int, error) {
	return 0, nil
}
func (m *mockProjectRepositoryForAutoChat) Reorder(context.Context, uuid.UUID, []uuid.UUID) error {
	return nil
}
func (m *mockProjectRepositoryForAutoChat) CreateTemplate(context.Context, *domain.ProjectTemplate) error {
	return nil
}
func (m *mockProjectRepositoryForAutoChat) GetTemplateByID(context.Context, uuid.UUID, uuid.UUID) (*domain.ProjectTemplate, error) {
	return nil, nil
}
func (m *mockProjectRepositoryForAutoChat) ListTemplates(context.Context, uuid.UUID) ([]*domain.ProjectTemplate, error) {
	return nil, nil
}
func (m *mockProjectRepositoryForAutoChat) DeleteTemplate(context.Context, uuid.UUID, uuid.UUID) error {
	return nil
}
func (m *mockProjectRepositoryForAutoChat) AddFile(context.Context, *domain.ProjectFile, uuid.UUID) error {
	return nil
}
func (m *mockProjectRepositoryForAutoChat) GetFileByID(context.Context, uuid.UUID, uuid.UUID) (*domain.ProjectFile, error) {
	return nil, nil
}
func (m *mockProjectRepositoryForAutoChat) ListFiles(context.Context, uuid.UUID, uuid.UUID) ([]*domain.ProjectFile, error) {
	return nil, nil
}
func (m *mockProjectRepositoryForAutoChat) CountFiles(context.Context, uuid.UUID, uuid.UUID) (int, error) {
	return 0, nil
}
func (m *mockProjectRepositoryForAutoChat) DeleteFile(context.Context, uuid.UUID, uuid.UUID) error {
	return nil
}
func (m *mockProjectRepositoryForAutoChat) UpdateAvatar(context.Context, uuid.UUID, uuid.UUID, string, string, *string, bool) error {
	return nil
}
func (m *mockProjectRepositoryForAutoChat) ClearAvatar(context.Context, uuid.UUID, uuid.UUID) error {
	return nil
}

type mockBoardRepositoryForAutoChat struct {
	board   *domain.Board
	boards  []*domain.Board
	err     error
	listErr error
}

func (m *mockBoardRepositoryForAutoChat) CreateBoard(context.Context, *domain.Board) error {
	return nil
}
func (m *mockBoardRepositoryForAutoChat) UpdateBoard(context.Context, *domain.BoardUpdate) error {
	return nil
}
func (m *mockBoardRepositoryForAutoChat) DeleteBoard(context.Context, uuid.UUID, uuid.UUID, uuid.UUID) error {
	return nil
}
func (m *mockBoardRepositoryForAutoChat) getBoardByID(id uuid.UUID, projectID uuid.UUID) (*domain.Board, error) {
	if m.err != nil {
		return nil, m.err
	}
	if m.board != nil && m.board.ID == id && (projectID == uuid.Nil || m.board.ProjectID == projectID) {
		return m.board, nil
	}
	for _, board := range m.boards {
		if board != nil && board.ID == id && (projectID == uuid.Nil || board.ProjectID == projectID) {
			return board, nil
		}
	}
	return nil, domain.ErrNotFound
}
func (m *mockBoardRepositoryForAutoChat) GetBoardByID(ctx context.Context, id uuid.UUID, projectID uuid.UUID, userID uuid.UUID) (*domain.Board, error) {
	return m.getBoardByID(id, projectID)
}
func (m *mockBoardRepositoryForAutoChat) ListBoardsByProject(context.Context, uuid.UUID, uuid.UUID) ([]*domain.Board, error) {
	if m.listErr != nil {
		return nil, m.listErr
	}
	if len(m.boards) > 0 {
		out := make([]*domain.Board, len(m.boards))
		copy(out, m.boards)
		return out, nil
	}
	if m.board != nil {
		return []*domain.Board{m.board}, nil
	}
	return nil, nil
}
func (m *mockBoardRepositoryForAutoChat) ReorderBoards(context.Context, uuid.UUID, uuid.UUID, []uuid.UUID) error {
	return nil
}
func (m *mockBoardRepositoryForAutoChat) AddBoardFile(context.Context, *domain.BoardFile, uuid.UUID) error {
	return nil
}
func (m *mockBoardRepositoryForAutoChat) GetBoardFileByID(context.Context, uuid.UUID, uuid.UUID) (*domain.BoardFile, error) {
	return nil, nil
}
func (m *mockBoardRepositoryForAutoChat) ListBoardFiles(context.Context, uuid.UUID, uuid.UUID) ([]*domain.BoardFile, error) {
	return nil, nil
}
func (m *mockBoardRepositoryForAutoChat) CountBoardFiles(context.Context, uuid.UUID, uuid.UUID) (int, error) {
	return 0, nil
}
func (m *mockBoardRepositoryForAutoChat) DeleteBoardFile(context.Context, uuid.UUID, uuid.UUID) error {
	return nil
}
func (m *mockBoardRepositoryForAutoChat) CreateTemplate(context.Context, *domain.BoardTemplate) error {
	return nil
}
func (m *mockBoardRepositoryForAutoChat) GetTemplateByID(context.Context, uuid.UUID, uuid.UUID) (*domain.BoardTemplate, error) {
	return nil, nil
}
func (m *mockBoardRepositoryForAutoChat) ListTemplates(context.Context, uuid.UUID) ([]*domain.BoardTemplate, error) {
	return nil, nil
}
func (m *mockBoardRepositoryForAutoChat) DeleteTemplate(context.Context, uuid.UUID, uuid.UUID) error {
	return nil
}

type mockTaskRepositoryForAutoChat struct {
	task  *domain.Task
	tasks []*domain.Task
	err   error
}

func (m *mockTaskRepositoryForAutoChat) CreateTask(context.Context, *domain.Task, uuid.UUID, uuid.UUID, uuid.UUID) error {
	return nil
}
func (m *mockTaskRepositoryForAutoChat) UpdateTask(context.Context, *domain.TaskUpdate) error {
	return nil
}
func (m *mockTaskRepositoryForAutoChat) DeleteTask(context.Context, uuid.UUID, uuid.UUID, uuid.UUID, uuid.UUID) error {
	return nil
}
func (m *mockTaskRepositoryForAutoChat) getTaskByID(id uuid.UUID, boardID uuid.UUID) (*domain.Task, error) {
	if m.err != nil {
		return nil, m.err
	}
	if m.task != nil && m.task.ID == id && m.task.BoardID == boardID {
		return m.task, nil
	}
	for _, task := range m.tasks {
		if task != nil && task.ID == id && task.BoardID == boardID {
			return task, nil
		}
	}
	return nil, domain.ErrNotFound
}
func (m *mockTaskRepositoryForAutoChat) GetTaskByID(ctx context.Context, id uuid.UUID, boardID uuid.UUID, projectID uuid.UUID, userID uuid.UUID) (*domain.Task, error) {
	return m.getTaskByID(id, boardID)
}
func (m *mockTaskRepositoryForAutoChat) ListTasksByBoard(context.Context, uuid.UUID, uuid.UUID, uuid.UUID) ([]*domain.Task, error) {
	return nil, nil
}
func (m *mockTaskRepositoryForAutoChat) ListTasksBySubProjectID(context.Context, uuid.UUID, uuid.UUID) ([]*domain.Task, error) {
	return nil, nil
}
func (m *mockTaskRepositoryForAutoChat) MoveTask(context.Context, uuid.UUID, uuid.UUID, uuid.UUID, uuid.UUID, uuid.UUID, []uuid.UUID, *int) error {
	return nil
}
func (m *mockTaskRepositoryForAutoChat) GetTasksByIDs(context.Context, uuid.UUID, uuid.UUID, uuid.UUID, []uuid.UUID) ([]*domain.Task, error) {
	return nil, nil
}
func (m *mockTaskRepositoryForAutoChat) AddTaskFile(context.Context, *domain.TaskFile, uuid.UUID, uuid.UUID) error {
	return nil
}
func (m *mockTaskRepositoryForAutoChat) GetTaskFileByID(context.Context, uuid.UUID, uuid.UUID) (*domain.TaskFile, error) {
	return nil, nil
}
func (m *mockTaskRepositoryForAutoChat) ListTaskFiles(context.Context, uuid.UUID, uuid.UUID) ([]*domain.TaskFile, error) {
	return nil, nil
}
func (m *mockTaskRepositoryForAutoChat) CountTaskFiles(context.Context, uuid.UUID, uuid.UUID) (int, error) {
	return 0, nil
}
func (m *mockTaskRepositoryForAutoChat) DeleteTaskFile(context.Context, uuid.UUID, uuid.UUID) error {
	return nil
}
func (m *mockTaskRepositoryForAutoChat) UpsertTaskKanoAnalysis(context.Context, uuid.UUID, uuid.UUID, uuid.UUID, uuid.UUID, string, *int64, *string) error {
	return nil
}
func (m *mockTaskRepositoryForAutoChat) UpsertTaskMoscowAnalysis(context.Context, uuid.UUID, uuid.UUID, uuid.UUID, uuid.UUID, string, *int64, *string) error {
	return nil
}
func (m *mockTaskRepositoryForAutoChat) GetTaskKanoAnalysis(context.Context, uuid.UUID, uuid.UUID, uuid.UUID, uuid.UUID) (*domain.TaskAnalysisAspect, error) {
	return nil, nil
}
func (m *mockTaskRepositoryForAutoChat) GetTaskMoscowAnalysis(context.Context, uuid.UUID, uuid.UUID, uuid.UUID, uuid.UUID) (*domain.TaskAnalysisAspect, error) {
	return nil, nil
}

func TestAutoChatUseCaseEnsureProjectChatCreatesDeterministicLink(t *testing.T) {
	t.Parallel()

	userID := uuid.New()
	projectID := uuid.New()
	avatar := "https://cdn.example.com/project.png"

	accessRepo := &mockAccessRepository{projectAllowed: true}
	chatRepo := &mockChatLinkRepository{
		getByScope: func(chatType domain.ChatType, projectID uuid.UUID, boardID, taskID *uuid.UUID, userID uuid.UUID) (*domain.ChatLink, error) {
			return nil, domain.ErrNotFound
		},
	}
	provisioner := &mockChatProvisioner{}
	projectRepo := &mockProjectRepositoryForAutoChat{
		project: &domain.Project{
			ID:        projectID,
			UserID:    userID,
			Title:     "Roadmap",
			AvatarURL: &avatar,
		},
	}

	uc := NewAutoChatUseCase(
		NewAccessUseCase(accessRepo),
		projectRepo,
		&mockBoardRepositoryForAutoChat{},
		&mockTaskRepositoryForAutoChat{},
		chatRepo,
		provisioner,
	)

	link, err := uc.EnsureProjectChat(context.Background(), projectID, userID)
	if err != nil {
		t.Fatalf("ensure project chat: %v", err)
	}
	if link == nil {
		t.Fatal("expected chat link")
	}
	if link.ChatID != projectID.String() {
		t.Fatalf("expected deterministic project chat id %s, got %s", projectID, link.ChatID)
	}
	if len(provisioner.inputs) != 1 {
		t.Fatalf("expected one create call, got %d", len(provisioner.inputs))
	}
	if provisioner.inputs[0].ExternalParentID != projectID.String() {
		t.Fatalf("expected external parent id %s, got %s", projectID, provisioner.inputs[0].ExternalParentID)
	}
}

func TestAutoChatUseCaseEnsureBoardChatIgnoresTaskLinks(t *testing.T) {
	t.Parallel()

	userID := uuid.New()
	projectID := uuid.New()
	boardID := uuid.New()
	taskID := uuid.New()

	accessRepo := &mockAccessRepository{boardAllowed: true}
	chatRepo := &mockChatLinkRepository{
		boardLinks: []*domain.ChatLink{
			{
				ID:        uuid.New(),
				ChatID:    taskID.String(),
				ChatType:  domain.ChatTypeTask,
				ProjectID: projectID,
				BoardID:   &boardID,
				TaskID:    &taskID,
				CreatedBy: userID,
			},
		},
		getByScope: func(chatType domain.ChatType, projectID uuid.UUID, boardID, taskID *uuid.UUID, userID uuid.UUID) (*domain.ChatLink, error) {
			return nil, domain.ErrNotFound
		},
	}
	provisioner := &mockChatProvisioner{}
	boardRepo := &mockBoardRepositoryForAutoChat{
		board: &domain.Board{
			ID:        boardID,
			ProjectID: projectID,
			UserID:    userID,
			Title:     "Development",
		},
	}

	uc := NewAutoChatUseCase(
		NewAccessUseCase(accessRepo),
		&mockProjectRepositoryForAutoChat{},
		boardRepo,
		&mockTaskRepositoryForAutoChat{},
		chatRepo,
		provisioner,
	)

	link, err := uc.EnsureBoardChat(context.Background(), projectID, boardID, userID)
	if err != nil {
		t.Fatalf("ensure board chat: %v", err)
	}
	if link == nil || link.ChatType != domain.ChatTypeKanban {
		t.Fatalf("expected kanban chat link, got %#v", link)
	}
	if len(provisioner.inputs) != 1 {
		t.Fatalf("expected board chat creation, got %d calls", len(provisioner.inputs))
	}
}

func TestAutoChatUseCaseEnsureTaskChatReusesExistingLink(t *testing.T) {
	t.Parallel()

	userID := uuid.New()
	projectID := uuid.New()
	boardID := uuid.New()
	taskID := uuid.New()

	accessRepo := &mockAccessRepository{taskAllowed: true}
	existing := &domain.ChatLink{
		ID:        uuid.New(),
		ChatID:    taskID.String(),
		ChatType:  domain.ChatTypeTask,
		ProjectID: projectID,
		BoardID:   &boardID,
		TaskID:    &taskID,
		CreatedBy: userID,
	}
	chatRepo := &mockChatLinkRepository{
		taskLinks: []*domain.ChatLink{existing},
		getByScope: func(chatType domain.ChatType, projectID uuid.UUID, boardID, taskID *uuid.UUID, userID uuid.UUID) (*domain.ChatLink, error) {
			return existing, nil
		},
	}
	provisioner := &mockChatProvisioner{}

	uc := NewAutoChatUseCase(
		NewAccessUseCase(accessRepo),
		&mockProjectRepositoryForAutoChat{},
		&mockBoardRepositoryForAutoChat{},
		&mockTaskRepositoryForAutoChat{},
		chatRepo,
		provisioner,
	)

	link, err := uc.EnsureTaskChat(context.Background(), projectID, boardID, taskID, userID)
	if err != nil {
		t.Fatalf("ensure task chat: %v", err)
	}
	if link != existing {
		t.Fatalf("expected existing link to be reused")
	}
	if len(provisioner.inputs) != 0 {
		t.Fatalf("expected no create call, got %d", len(provisioner.inputs))
	}
}

func TestAutoChatUseCaseEnsureProjectChatDoesNotCreateTwiceInsideLock(t *testing.T) {
	t.Parallel()

	userID := uuid.New()
	projectID := uuid.New()
	existing := &domain.ChatLink{
		ID:        uuid.New(),
		ChatID:    "legacy-project-chat",
		ChatType:  domain.ChatTypeProject,
		ProjectID: projectID,
		CreatedBy: userID,
	}
	checks := 0

	chatRepo := &mockChatLinkRepository{
		getByScope: func(chatType domain.ChatType, projectID uuid.UUID, boardID, taskID *uuid.UUID, userID uuid.UUID) (*domain.ChatLink, error) {
			checks++
			if checks == 1 {
				return nil, domain.ErrNotFound
			}
			return existing, nil
		},
	}
	provisioner := &mockChatProvisioner{}

	uc := NewAutoChatUseCase(
		NewAccessUseCase(&mockAccessRepository{projectAllowed: true}),
		&mockProjectRepositoryForAutoChat{
			project: &domain.Project{ID: projectID, UserID: userID, Title: "Alpha"},
		},
		&mockBoardRepositoryForAutoChat{},
		&mockTaskRepositoryForAutoChat{},
		chatRepo,
		provisioner,
	)

	link, err := uc.EnsureProjectChat(context.Background(), projectID, userID)
	if err != nil {
		t.Fatalf("ensure project chat: %v", err)
	}
	if link != existing {
		t.Fatalf("expected link returned from second scope check")
	}
	if len(provisioner.inputs) != 0 {
		t.Fatalf("expected no create call when chat appeared under lock, got %d", len(provisioner.inputs))
	}
}

func TestAutoChatUseCaseEnsureProjectChatReturnsProvisioningError(t *testing.T) {
	t.Parallel()

	userID := uuid.New()
	projectID := uuid.New()

	uc := NewAutoChatUseCase(
		NewAccessUseCase(&mockAccessRepository{projectAllowed: true}),
		&mockProjectRepositoryForAutoChat{
			project: &domain.Project{ID: projectID, UserID: userID, Title: "Ops"},
		},
		&mockBoardRepositoryForAutoChat{},
		&mockTaskRepositoryForAutoChat{},
		&mockChatLinkRepository{
			getByScope: func(chatType domain.ChatType, projectID uuid.UUID, boardID, taskID *uuid.UUID, userID uuid.UUID) (*domain.ChatLink, error) {
				return nil, domain.ErrNotFound
			},
		},
		&mockChatProvisioner{err: errors.New("chat-service down")},
	)

	if _, err := uc.EnsureProjectChat(context.Background(), projectID, userID); err == nil {
		t.Fatal("expected provisioning error")
	}
}

func TestAutoChatUseCaseEnsureChatByIDCreatesProjectChat(t *testing.T) {
	t.Parallel()

	userID := uuid.New()
	projectID := uuid.New()

	uc := NewAutoChatUseCase(
		NewAccessUseCase(&mockAccessRepository{projectAllowed: true}),
		&mockProjectRepositoryForAutoChat{
			project: &domain.Project{ID: projectID, UserID: userID, Title: "Alpha"},
		},
		&mockBoardRepositoryForAutoChat{},
		&mockTaskRepositoryForAutoChat{},
		&mockChatLinkRepository{
			getByScope: func(chatType domain.ChatType, projectID uuid.UUID, boardID, taskID *uuid.UUID, userID uuid.UUID) (*domain.ChatLink, error) {
				return nil, domain.ErrNotFound
			},
		},
		&mockChatProvisioner{},
	)

	link, err := uc.EnsureChatByID(context.Background(), projectID, projectID.String(), userID)
	if err != nil {
		t.Fatalf("ensure chat by id: %v", err)
	}
	if link == nil || link.ChatType != domain.ChatTypeProject {
		t.Fatalf("expected project chat link, got %#v", link)
	}
}

func TestAutoChatUseCaseEnsureChatByIDCreatesBoardChat(t *testing.T) {
	t.Parallel()

	userID := uuid.New()
	projectID := uuid.New()
	boardID := uuid.New()

	uc := NewAutoChatUseCase(
		NewAccessUseCase(&mockAccessRepository{boardAllowed: true}),
		&mockProjectRepositoryForAutoChat{},
		&mockBoardRepositoryForAutoChat{
			board: &domain.Board{ID: boardID, ProjectID: projectID, UserID: userID, Title: "Delivery"},
		},
		&mockTaskRepositoryForAutoChat{},
		&mockChatLinkRepository{
			getByScope: func(chatType domain.ChatType, projectID uuid.UUID, boardID, taskID *uuid.UUID, userID uuid.UUID) (*domain.ChatLink, error) {
				return nil, domain.ErrNotFound
			},
		},
		&mockChatProvisioner{},
	)

	link, err := uc.EnsureChatByID(context.Background(), projectID, boardID.String(), userID)
	if err != nil {
		t.Fatalf("ensure chat by id: %v", err)
	}
	if link == nil || link.ChatType != domain.ChatTypeKanban {
		t.Fatalf("expected board chat link, got %#v", link)
	}
}

func TestAutoChatUseCaseEnsureChatByIDCreatesTaskChat(t *testing.T) {
	t.Parallel()

	userID := uuid.New()
	projectID := uuid.New()
	boardID := uuid.New()
	taskID := uuid.New()

	uc := NewAutoChatUseCase(
		NewAccessUseCase(&mockAccessRepository{taskAllowed: true}),
		&mockProjectRepositoryForAutoChat{},
		&mockBoardRepositoryForAutoChat{
			boards: []*domain.Board{
				{ID: boardID, ProjectID: projectID, UserID: userID, Title: "Delivery"},
			},
		},
		&mockTaskRepositoryForAutoChat{
			tasks: []*domain.Task{
				{ID: taskID, BoardID: boardID, Title: "Ship"},
			},
		},
		&mockChatLinkRepository{
			getByScope: func(chatType domain.ChatType, projectID uuid.UUID, boardID, taskID *uuid.UUID, userID uuid.UUID) (*domain.ChatLink, error) {
				return nil, domain.ErrNotFound
			},
		},
		&mockChatProvisioner{},
	)

	link, err := uc.EnsureChatByID(context.Background(), projectID, taskID.String(), userID)
	if err != nil {
		t.Fatalf("ensure chat by id: %v", err)
	}
	if link == nil || link.ChatType != domain.ChatTypeTask {
		t.Fatalf("expected task chat link, got %#v", link)
	}
	if link.BoardID == nil || *link.BoardID != boardID {
		t.Fatalf("expected task board id %s, got %#v", boardID, link.BoardID)
	}
}
