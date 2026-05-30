package ports

import (
	"context"

	"github.com/google/uuid"
	"project-service-main/internal/domain"
)

type ColumnRepository interface {
	CreateColumn(ctx context.Context, column *domain.Column, projectID uuid.UUID, userID uuid.UUID, groupKey string) error
	UpdateColumn(ctx context.Context, update *domain.ColumnUpdate) error
	DeleteColumn(ctx context.Context, id uuid.UUID, boardID uuid.UUID, projectID uuid.UUID, userID uuid.UUID) error
	GetColumnByID(ctx context.Context, id uuid.UUID, boardID uuid.UUID, projectID uuid.UUID, userID uuid.UUID) (*domain.Column, error)
	ListColumnsByBoard(ctx context.Context, boardID uuid.UUID, projectID uuid.UUID, userID uuid.UUID, groupKey string) ([]*domain.Column, error)
	ReorderColumns(ctx context.Context, boardID uuid.UUID, projectID uuid.UUID, userID uuid.UUID, groupKey string, orderedIDs []uuid.UUID) error

	CreateColumnTemplate(ctx context.Context, template *domain.ColumnTemplate) error
	GetColumnTemplateByID(ctx context.Context, id uuid.UUID, userID uuid.UUID) (*domain.ColumnTemplate, error)
	ListColumnTemplates(ctx context.Context, userID uuid.UUID) ([]*domain.ColumnTemplate, error)
	DeleteColumnTemplate(ctx context.Context, id uuid.UUID, userID uuid.UUID) error
}
