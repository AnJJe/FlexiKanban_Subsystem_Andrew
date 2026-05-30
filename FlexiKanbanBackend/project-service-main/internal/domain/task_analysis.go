package domain

import "github.com/google/uuid"

// TaskAnalysisAspect stores one analysis axis (Kano or MoSCoW) for a task.
type TaskAnalysisAspect struct {
	Status         string   `json:"status,omitempty"`
	RatingQuantity int64    `json:"rating_quantity,omitempty"`
	RatingSum      int64    `json:"rating_sum,omitempty"`
	RatingAverage  *float64 `json:"rating_average,omitempty"`
	Comment        *string  `json:"comment,omitempty"`
}

// TaskAnalysisSnapshot contains analysis values for one task in the scope.
type TaskAnalysisSnapshot struct {
	TaskID uuid.UUID           `json:"task_id"`
	Kano   *TaskAnalysisAspect `json:"kano,omitempty"`
	Moscow *TaskAnalysisAspect `json:"moscow,omitempty"`
}

// TaskAnalysisSummary aggregates statuses and ratings across a task scope.
type TaskAnalysisSummary struct {
	Distribution   map[string]int `json:"distribution,omitempty"`
	RatedTasks     int            `json:"rated_tasks"`
	RatingQuantity int64          `json:"rating_quantity"`
	RatingSum      int64          `json:"rating_sum"`
	RatingAverage  *float64       `json:"rating_average,omitempty"`
}

// TaskAnalysisReport is returned by analysis endpoints.
type TaskAnalysisReport struct {
	RootTaskID      uuid.UUID              `json:"root_task_id"`
	ScopeTaskIDs    []uuid.UUID            `json:"scope_task_ids"`
	IncludeSubtasks bool                   `json:"include_subtasks"`
	Tasks           []TaskAnalysisSnapshot `json:"tasks"`
	KanoSummary     *TaskAnalysisSummary   `json:"kano_summary,omitempty"`
	MoscowSummary   *TaskAnalysisSummary   `json:"moscow_summary,omitempty"`
}
