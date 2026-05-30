package domain

import (
	"time"

	"github.com/google/uuid"
)

// Task represents a task in a kanban board.
type Task struct {
	ID                   uuid.UUID              `json:"id"`
	BoardID              uuid.UUID              `json:"board_id"`
	ColumnID             *uuid.UUID             `json:"column_id,omitempty"`
	SubProjectID         *uuid.UUID             `json:"sub_project_id,omitempty"`
	StartDate            *time.Time             `json:"start_date,omitempty"`
	EndDate              *time.Time             `json:"end_date,omitempty"`
	Title                string                 `json:"title"`
	TitleModerated       *string                `json:"-"`
	Description          *string                `json:"description,omitempty"`
	DescriptionModerated *string                `json:"-"`
	Comment              *string                `json:"comment,omitempty"`
	CommentModerated     *string                `json:"-"`
	IsDeleted            bool                   `json:"is_deleted"`
	Status               map[string]interface{} `json:"status,omitempty"`
	VisibleForRoles      []string               `json:"visible_for_roles,omitempty"`
	ParentTaskIDs        []uuid.UUID            `json:"parent_task_ids,omitempty"`
	Priority             *string                `json:"priority,omitempty"`
	Sprint               map[string]interface{} `json:"sprint,omitempty"`
	Difficulty           *string                `json:"difficulty,omitempty"`
	ColorIndication      *string                `json:"color_indication,omitempty"`
	Position             *int                   `json:"position,omitempty"`
	Assignees            []string               `json:"assignees,omitempty"`
	AssigneesImg         []string               `json:"assignees_img,omitempty"`
	Reviewers            []string               `json:"reviewers,omitempty"`
	Links                []string               `json:"links,omitempty"`
	Favorite             *bool                  `json:"favorite,omitempty"`
	Done                 *bool                  `json:"done,omitempty"`
	Style                map[string]interface{} `json:"style,omitempty"`
	Files                []*TaskFile            `json:"files,omitempty"`
	Path                 []TaskPathNode         `json:"path,omitempty"`
	Alerts               []TaskAlert            `json:"alerts,omitempty"`
}

// TaskPathNode describes a breadcrumb to reach a task in deep search.
type TaskPathNode struct {
	Kind  string    `json:"kind"`
	ID    uuid.UUID `json:"id"`
	Title string    `json:"title,omitempty"`
}

// TaskAlert describes a warning or question related to a task.
type TaskAlert struct {
	Type            string                 `json:"type"`
	Message         string                 `json:"message"`
	ParentTaskID    *uuid.UUID             `json:"parent_task_id,omitempty"`
	SuggestedSprint map[string]interface{} `json:"suggested_sprint,omitempty"`
}

// TaskFile represents a file attached to a task.
type TaskFile struct {
	ID                uuid.UUID `json:"id"`
	TaskID            uuid.UUID `json:"task_id"`
	FileURL           string    `json:"file_url"`
	FileType          string    `json:"file_type"`
	NeedsBlur         bool      `json:"needs_blur"`
	ModerationPending bool      `json:"moderation_pending"`
	ModerationHash    *string   `json:"-"`
	UploadedAt        time.Time `json:"uploaded_at"`
}

// TaskUpdate represents mutable task fields.
type TaskUpdate struct {
	ID              uuid.UUID
	BoardID         uuid.UUID
	ProjectID       uuid.UUID
	UserID          uuid.UUID
	SubProjectID    *uuid.UUID
	SubProjectSet   bool
	StartDate       *time.Time
	EndDate         *time.Time
	StartDateSet    bool
	EndDateSet      bool
	Title           *string
	Description     *string
	Comment         *string
	Status          *map[string]interface{}
	VisibleForRoles *[]string
	ParentTaskIDs   *[]uuid.UUID
	Priority        *string
	Sprint          *map[string]interface{}
	Difficulty      *string
	ColorIndication *string
}
