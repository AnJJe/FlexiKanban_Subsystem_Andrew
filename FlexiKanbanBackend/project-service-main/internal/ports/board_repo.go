package ports

import (
	"context"

	"github.com/google/uuid"
	"project-service-main/internal/domain"
)

type BoardRepository interface {
	CreateBoard(ctx context.Context, board *domain.Board) error
	UpdateBoard(ctx context.Context, update *domain.BoardUpdate) error
	DeleteBoard(ctx context.Context, id uuid.UUID, projectID uuid.UUID, userID uuid.UUID) error
	GetBoardByID(ctx context.Context, id uuid.UUID, projectID uuid.UUID, userID uuid.UUID) (*domain.Board, error)
	ListBoardsByProject(ctx context.Context, projectID uuid.UUID, userID uuid.UUID) ([]*domain.Board, error)
	ReorderBoards(ctx context.Context, projectID uuid.UUID, userID uuid.UUID, orderedIDs []uuid.UUID) error

	AddBoardFile(ctx context.Context, f *domain.BoardFile, userID uuid.UUID) error
	GetBoardFileByID(ctx context.Context, fileID uuid.UUID, userID uuid.UUID) (*domain.BoardFile, error)
	ListBoardFiles(ctx context.Context, boardID uuid.UUID, userID uuid.UUID) ([]*domain.BoardFile, error)
	CountBoardFiles(ctx context.Context, boardID uuid.UUID, userID uuid.UUID) (int, error)
	DeleteBoardFile(ctx context.Context, fileID uuid.UUID, userID uuid.UUID) error

	CreateTemplate(ctx context.Context, template *domain.BoardTemplate) error
	GetTemplateByID(ctx context.Context, id uuid.UUID, userID uuid.UUID) (*domain.BoardTemplate, error)
	ListTemplates(ctx context.Context, userID uuid.UUID) ([]*domain.BoardTemplate, error)
	DeleteTemplate(ctx context.Context, id uuid.UUID, userID uuid.UUID) error
}
