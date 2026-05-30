package ports

import (
	"context"

	"github.com/google/uuid"
)

type ProjectFeatureStore interface {
	RefreshProjectFeatures(ctx context.Context, projectID uuid.UUID) error
	ListProjectFeatures(ctx context.Context, projectID uuid.UUID) (map[string]interface{}, error)
}
