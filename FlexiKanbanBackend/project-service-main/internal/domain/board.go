package domain

import (
	"time"

	"github.com/google/uuid"
)

// Board represents a list/board attached to a project.
type Board struct {
	ID               uuid.UUID              `json:"id"`
	ProjectID        uuid.UUID              `json:"project_id"`
	UserID           uuid.UUID              `json:"user_id"`
	TemplateID       *uuid.UUID             `json:"template_id,omitempty"`
	Title            string                 `json:"title"`
	TitleModerated   *string                `json:"-"`
	Comment          *string                `json:"comment,omitempty"`
	CommentModerated *string                `json:"-"`
	IsDeleted        bool                   `json:"is_deleted"`
	Status           map[string]interface{} `json:"status,omitempty"`
	ParentID         *uuid.UUID             `json:"parent_id,omitempty"`
	BoardStyle       map[string]interface{} `json:"board_style,omitempty"`
	PersonalStyle    map[string]interface{} `json:"personal_style,omitempty"`
	Position         *int                   `json:"position,omitempty"`
	Files            []*BoardFile           `json:"files,omitempty"`
}

// BoardFile represents a file attached to a board.
type BoardFile struct {
	ID                uuid.UUID `json:"id"`
	BoardID           uuid.UUID `json:"board_id"`
	FileURL           string    `json:"file_url"`
	FileType          string    `json:"file_type"`
	NeedsBlur         bool      `json:"needs_blur"`
	ModerationPending bool      `json:"moderation_pending"`
	ModerationHash    *string   `json:"-"`
	UploadedAt        time.Time `json:"uploaded_at"`
}

// BoardTemplate represents a reusable board template.
type BoardTemplate struct {
	ID          uuid.UUID              `json:"id"`
	AuthorID    uuid.UUID              `json:"author_id"`
	Name        string                 `json:"name"`
	WhoCanUse   []uuid.UUID            `json:"who_can_use,omitempty"`
	Description *string                `json:"description,omitempty"`
	Comment     *string                `json:"comment,omitempty"`
	Structure   map[string]interface{} `json:"structure,omitempty"`
	Status      map[string]interface{} `json:"status,omitempty"`
}

// BoardUpdate represents mutable board fields.
type BoardUpdate struct {
	ID            uuid.UUID
	ProjectID     uuid.UUID
	UserID        uuid.UUID
	Title         *string
	Comment       *string
	Status        *map[string]interface{}
	ParentID      *uuid.UUID
	BoardStyle    *map[string]interface{}
	PersonalStyle *map[string]interface{}
	TemplateID    *uuid.UUID
}
