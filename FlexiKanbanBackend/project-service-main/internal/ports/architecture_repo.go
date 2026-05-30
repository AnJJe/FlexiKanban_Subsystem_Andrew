package ports

import (
	"context"

	"github.com/google/uuid"
	"project-service-main/internal/domain"
)

type ArchitectureRepository interface {
	ListLayers(ctx context.Context) ([]*domain.ArchitectureLayer, error)
	GetLayerByID(ctx context.Context, id uuid.UUID) (*domain.ArchitectureLayer, error)
	CreateLayer(ctx context.Context, layer *domain.ArchitectureLayer) error
	UpdateLayer(ctx context.Context, update *domain.ArchitectureLayerUpdate) error
	DeleteLayer(ctx context.Context, id uuid.UUID) error

	ListProjectEntries(ctx context.Context, projectID uuid.UUID, userID uuid.UUID, taskID *uuid.UUID, layerID *uuid.UUID, sourceType string) ([]*domain.ArchitectureEntry, error)
	GetProjectEntryByID(ctx context.Context, projectID uuid.UUID, userID uuid.UUID, entryID uuid.UUID) (*domain.ArchitectureEntry, error)
	CreateTaskEntry(ctx context.Context, entry *domain.ArchitectureEntry, projectID uuid.UUID, boardID uuid.UUID, taskID uuid.UUID, userID uuid.UUID) error
	UpdateProjectEntry(ctx context.Context, update *domain.ArchitectureEntryUpdate, projectID uuid.UUID, userID uuid.UUID) error
	DeleteProjectEntry(ctx context.Context, projectID uuid.UUID, userID uuid.UUID, entryID uuid.UUID) error
}
