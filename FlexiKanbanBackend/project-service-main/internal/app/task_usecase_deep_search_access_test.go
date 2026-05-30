package app

import (
	"context"
	"testing"

	"github.com/google/uuid"
	"project-service-main/internal/domain"
)

func TestTaskUseCaseSearchTasksDeepSkipsInaccessibleSubprojects(t *testing.T) {
	t.Parallel()

	userID := uuid.New()
	rootProjectID := uuid.New()
	rootBoardID := uuid.New()
	hiddenSubprojectID := uuid.New()

	projectRepo := &invitationProjectRepoMock{
		projectsByID: map[uuid.UUID]*domain.Project{
			rootProjectID: &domain.Project{ID: rootProjectID, UserID: userID, Title: "Root"},
		},
	}
	boardRepo := &invitationBoardRepoMock{
		getBoardByIDFn: func(_ context.Context, boardID uuid.UUID, projectID uuid.UUID, viewerID uuid.UUID) (*domain.Board, error) {
			if boardID != rootBoardID || projectID != rootProjectID || viewerID != userID {
				return nil, domain.ErrNotFound
			}
			return &domain.Board{ID: rootBoardID, ProjectID: rootProjectID, Title: "Root Board"}, nil
		},
		listBoardsByProjectFn: func(_ context.Context, projectID uuid.UUID, viewerID uuid.UUID) ([]*domain.Board, error) {
			if viewerID != userID {
				return nil, domain.ErrNotFound
			}
			if projectID == hiddenSubprojectID {
				return nil, domain.ErrNotFound
			}
			if projectID == rootProjectID {
				return []*domain.Board{{ID: rootBoardID, ProjectID: rootProjectID, Title: "Root Board"}}, nil
			}
			return []*domain.Board{}, nil
		},
	}
	taskRepo := &invitationTaskRepoMock{
		listTasksByBoardFn: func(_ context.Context, boardID uuid.UUID, projectID uuid.UUID, viewerID uuid.UUID) ([]*domain.Task, error) {
			if viewerID != userID {
				return nil, domain.ErrNotFound
			}
			if boardID == rootBoardID && projectID == rootProjectID {
				return []*domain.Task{
					{
						ID:           uuid.New(),
						BoardID:      rootBoardID,
						Title:        "Parent task",
						SubProjectID: &hiddenSubprojectID,
					},
				}, nil
			}
			return []*domain.Task{}, nil
		},
	}

	uc := NewTaskUseCase(taskRepo, boardRepo, projectRepo, nil, nil)
	tasks, total, err := uc.SearchTasks(context.Background(), SearchTasksInput{
		ProjectID: rootProjectID,
		BoardID:   rootBoardID,
		UserID:    userID,
		Mode:      SearchModeDeep,
	})
	if err != nil {
		t.Fatalf("expected.error=nil actual.error=%v", err)
	}
	if total != 1 {
		t.Fatalf("expected.total=1 actual=%d", total)
	}
	if len(tasks) != 1 {
		t.Fatalf("expected.tasks-len=1 actual=%d", len(tasks))
	}
	if tasks[0].Title != "Parent task" {
		t.Fatalf("expected.task-title=Parent task actual=%s", tasks[0].Title)
	}
}
