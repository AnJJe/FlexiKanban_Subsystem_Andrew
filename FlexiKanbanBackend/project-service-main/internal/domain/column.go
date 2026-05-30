package domain

import "github.com/google/uuid"

// Column represents a column within a board.
type Column struct {
	ID               uuid.UUID              `json:"id"`
	BoardID          uuid.UUID              `json:"board_id"`
	Title            string                 `json:"title"`
	TitleModerated   *string                `json:"-"`
	Comment          *string                `json:"comment,omitempty"`
	CommentModerated *string                `json:"-"`
	Color            map[string]interface{} `json:"color"`
	Position         map[string]int         `json:"position,omitempty"`
	IsDeleted        bool                   `json:"is_deleted"`
	Status           map[string]interface{} `json:"status,omitempty"`
	VisibleForRoles  []string               `json:"visible_for_roles,omitempty"`
}

// ColumnUpdate represents mutable column fields.
type ColumnUpdate struct {
	ID              uuid.UUID
	BoardID         uuid.UUID
	ProjectID       uuid.UUID
	UserID          uuid.UUID
	Title           *string
	Comment         *string
	Color           *map[string]interface{}
	Status          *map[string]interface{}
	VisibleForRoles *[]string
}

// ColumnTemplate represents a reusable column template.
type ColumnTemplate struct {
	ID          uuid.UUID              `json:"id"`
	AuthorID    uuid.UUID              `json:"author_id"`
	Name        string                 `json:"name"`
	WhoCanUse   []uuid.UUID            `json:"who_can_use,omitempty"`
	Description *string                `json:"description,omitempty"`
	Comment     *string                `json:"comment,omitempty"`
	Structure   map[string]interface{} `json:"structure,omitempty"`
	Status      map[string]interface{} `json:"status,omitempty"`
}
