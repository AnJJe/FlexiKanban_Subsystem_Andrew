package ports

import (
	"context"

	"github.com/google/uuid"
	"project-service-main/internal/domain"
)

type TaskRepository interface {
	CreateTask(ctx context.Context, task *domain.Task, projectID uuid.UUID, userID uuid.UUID, columnID uuid.UUID) error
	UpdateTask(ctx context.Context, update *domain.TaskUpdate) error
	DeleteTask(ctx context.Context, id uuid.UUID, boardID uuid.UUID, projectID uuid.UUID, userID uuid.UUID) error
	GetTaskByID(ctx context.Context, id uuid.UUID, boardID uuid.UUID, projectID uuid.UUID, userID uuid.UUID) (*domain.Task, error)
	GetTasksByIDs(ctx context.Context, boardID uuid.UUID, projectID uuid.UUID, userID uuid.UUID, ids []uuid.UUID) ([]*domain.Task, error)
	ListTasksByBoard(ctx context.Context, boardID uuid.UUID, projectID uuid.UUID, userID uuid.UUID) ([]*domain.Task, error)
	ListTasksBySubProjectID(ctx context.Context, subProjectID uuid.UUID, userID uuid.UUID) ([]*domain.Task, error)
	MoveTask(ctx context.Context, taskID uuid.UUID, boardID uuid.UUID, projectID uuid.UUID, userID uuid.UUID, toColumnID uuid.UUID, orderedIDs []uuid.UUID, position *int) error

	AddTaskFile(ctx context.Context, f *domain.TaskFile, projectID uuid.UUID, userID uuid.UUID) error
	GetTaskFileByID(ctx context.Context, fileID uuid.UUID, userID uuid.UUID) (*domain.TaskFile, error)
	ListTaskFiles(ctx context.Context, taskID uuid.UUID, userID uuid.UUID) ([]*domain.TaskFile, error)
	CountTaskFiles(ctx context.Context, taskID uuid.UUID, userID uuid.UUID) (int, error)
	DeleteTaskFile(ctx context.Context, fileID uuid.UUID, userID uuid.UUID) error

	UpsertTaskKanoAnalysis(ctx context.Context, taskID uuid.UUID, boardID uuid.UUID, projectID uuid.UUID, userID uuid.UUID, status string, rating *int64, comment *string) error
	UpsertTaskMoscowAnalysis(ctx context.Context, taskID uuid.UUID, boardID uuid.UUID, projectID uuid.UUID, userID uuid.UUID, status string, rating *int64, comment *string) error
	GetTaskKanoAnalysis(ctx context.Context, taskID uuid.UUID, boardID uuid.UUID, projectID uuid.UUID, userID uuid.UUID) (*domain.TaskAnalysisAspect, error)
	GetTaskMoscowAnalysis(ctx context.Context, taskID uuid.UUID, boardID uuid.UUID, projectID uuid.UUID, userID uuid.UUID) (*domain.TaskAnalysisAspect, error)
}
