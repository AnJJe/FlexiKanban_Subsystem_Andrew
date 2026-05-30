package domain

import (
	"time"

	"github.com/google/uuid"
)

const (
	ArchitectureSourceCustom          = "custom"
	ArchitectureSourceTypeTaskDesc    = "task_description"
	ArchitectureSourceTypeTaskComment = "task_comment"
)

// ArchitectureLayer describes one reusable architectural layer/category.
type ArchitectureLayer struct {
	ID          uuid.UUID `json:"id"`
	Title       string    `json:"title"`
	Description *string   `json:"description,omitempty"`
	Source      string    `json:"source"`
	Position    *int      `json:"position,omitempty"`
}

// ArchitectureLayerUpdate contains mutable layer fields.
type ArchitectureLayerUpdate struct {
	ID          uuid.UUID
	Title       *string
	Description *string
	Source      *string
	Position    *int
}

// ArchitectureEntry stores an architectural excerpt linked to a task source.
type ArchitectureEntry struct {
	ID         uuid.UUID          `json:"id"`
	LayerID    uuid.UUID          `json:"layer_id"`
	Layer      *ArchitectureLayer `json:"layer,omitempty"`
	SourceType string             `json:"source_type"`
	SourceID   uuid.UUID          `json:"source_id"`
	Excerpt    string             `json:"excerpt"`
	Comment    *string            `json:"comment,omitempty"`
	CreatedAt  time.Time          `json:"created_at"`
}

// ArchitectureEntryUpdate contains mutable entry fields.
type ArchitectureEntryUpdate struct {
	ID      uuid.UUID
	LayerID *uuid.UUID
	Excerpt *string
	Comment *string
}
