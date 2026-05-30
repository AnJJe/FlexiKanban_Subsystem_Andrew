package app

import (
	"context"
	"errors"
	"strings"
	"testing"

	"github.com/google/uuid"
	"project-service-main/internal/domain"
)

type updateTaskRepoMock struct {
	updateErr    error
	getTaskErr   error
	reloadedTask *domain.Task
}

func (m *updateTaskRepoMock) CreateTask(context.Context, *domain.Task, uuid.UUID, uuid.UUID, uuid.UUID) error {
	return nil
}

func (m *updateTaskRepoMock) UpdateTask(context.Context, *domain.TaskUpdate) error {
	return m.updateErr
}

func (m *updateTaskRepoMock) DeleteTask(context.Context, uuid.UUID, uuid.UUID, uuid.UUID, uuid.UUID) error {
	return nil
}

func (m *updateTaskRepoMock) GetTaskByID(context.Context, uuid.UUID, uuid.UUID, uuid.UUID, uuid.UUID) (*domain.Task, error) {
	if m.getTaskErr != nil {
		return nil, m.getTaskErr
	}
	if m.reloadedTask != nil {
		return m.reloadedTask, nil
	}
	return &domain.Task{}, nil
}

func (m *updateTaskRepoMock) GetTasksByIDs(context.Context, uuid.UUID, uuid.UUID, uuid.UUID, []uuid.UUID) ([]*domain.Task, error) {
	return nil, nil
}

func (m *updateTaskRepoMock) ListTasksByBoard(context.Context, uuid.UUID, uuid.UUID, uuid.UUID) ([]*domain.Task, error) {
	return nil, nil
}

func (m *updateTaskRepoMock) ListTasksBySubProjectID(context.Context, uuid.UUID, uuid.UUID) ([]*domain.Task, error) {
	return nil, nil
}

func (m *updateTaskRepoMock) MoveTask(context.Context, uuid.UUID, uuid.UUID, uuid.UUID, uuid.UUID, uuid.UUID, []uuid.UUID, *int) error {
	return nil
}

func (m *updateTaskRepoMock) AddTaskFile(context.Context, *domain.TaskFile, uuid.UUID, uuid.UUID) error {
	return nil
}

func (m *updateTaskRepoMock) GetTaskFileByID(context.Context, uuid.UUID, uuid.UUID) (*domain.TaskFile, error) {
	return nil, nil
}

func (m *updateTaskRepoMock) ListTaskFiles(context.Context, uuid.UUID, uuid.UUID) ([]*domain.TaskFile, error) {
	return nil, nil
}

func (m *updateTaskRepoMock) CountTaskFiles(context.Context, uuid.UUID, uuid.UUID) (int, error) {
	return 0, nil
}

func (m *updateTaskRepoMock) DeleteTaskFile(context.Context, uuid.UUID, uuid.UUID) error {
	return nil
}

func (m *updateTaskRepoMock) UpsertTaskKanoAnalysis(context.Context, uuid.UUID, uuid.UUID, uuid.UUID, uuid.UUID, string, *int64, *string) error {
	return nil
}

func (m *updateTaskRepoMock) UpsertTaskMoscowAnalysis(context.Context, uuid.UUID, uuid.UUID, uuid.UUID, uuid.UUID, string, *int64, *string) error {
	return nil
}

func (m *updateTaskRepoMock) GetTaskKanoAnalysis(context.Context, uuid.UUID, uuid.UUID, uuid.UUID, uuid.UUID) (*domain.TaskAnalysisAspect, error) {
	return nil, nil
}

func (m *updateTaskRepoMock) GetTaskMoscowAnalysis(context.Context, uuid.UUID, uuid.UUID, uuid.UUID, uuid.UUID) (*domain.TaskAnalysisAspect, error) {
	return nil, nil
}

func TestUpdateTaskWrapsPersistenceErrorsWithStageContext(t *testing.T) {
	t.Parallel()

	rootCause := errors.New("column status does not exist")
	repo := &updateTaskRepoMock{updateErr: rootCause}
	uc := NewTaskUseCase(repo, nil, nil, nil, nil)

	title := "Updated title"
	_, err := uc.UpdateTask(context.Background(), UpdateTaskInput{
		ID:        uuid.New(),
		ProjectID: uuid.New(),
		BoardID:   uuid.New(),
		UserID:    uuid.New(),
		Title:     &title,
	})
	if err == nil {
		t.Fatal("expected update-task error, got nil")
	}
	if !strings.Contains(err.Error(), "persist task update") {
		t.Fatalf("expected.error to contain stage context actual.error=%v", err)
	}
	if !errors.Is(err, rootCause) {
		t.Fatalf("expected wrapped root cause actual.error=%v", err)
	}
}

func TestUpdateTaskWrapsReloadErrorsWithStageContext(t *testing.T) {
	t.Parallel()

	rootCause := errors.New("scan task: invalid jsonb in status")
	repo := &updateTaskRepoMock{
		getTaskErr: rootCause,
	}
	uc := NewTaskUseCase(repo, nil, nil, nil, nil)

	title := "Updated title"
	_, err := uc.UpdateTask(context.Background(), UpdateTaskInput{
		ID:        uuid.New(),
		ProjectID: uuid.New(),
		BoardID:   uuid.New(),
		UserID:    uuid.New(),
		Title:     &title,
	})
	if err == nil {
		t.Fatal("expected update-task error, got nil")
	}
	if !strings.Contains(err.Error(), "reload task after update") {
		t.Fatalf("expected.error to contain reload stage context actual.error=%v", err)
	}
	if !errors.Is(err, rootCause) {
		t.Fatalf("expected wrapped root cause actual.error=%v", err)
	}
}
