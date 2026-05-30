package app

import (
	"context"
	"strings"

	"github.com/google/uuid"
	"project-service-main/internal/domain"
)

const maxTaskAnalysisRating = 100

type TaskAnalysisAspectInput struct {
	Status  string
	Rating  *int64
	Comment *string
}

type UpsertTaskAnalysisInput struct {
	ProjectID       uuid.UUID
	BoardID         uuid.UUID
	TaskID          uuid.UUID
	UserID          uuid.UUID
	TaskIDs         []uuid.UUID
	IncludeSubtasks bool
	Kano            *TaskAnalysisAspectInput
	Moscow          *TaskAnalysisAspectInput
}

type GetTaskAnalysisInput struct {
	ProjectID       uuid.UUID
	BoardID         uuid.UUID
	TaskID          uuid.UUID
	UserID          uuid.UUID
	TaskIDs         []uuid.UUID
	IncludeSubtasks bool
}

func (uc *TaskUseCase) UpsertTaskAnalysis(ctx context.Context, input UpsertTaskAnalysisInput) (*domain.TaskAnalysisReport, error) {
	if input.ProjectID == uuid.Nil || input.BoardID == uuid.Nil || input.TaskID == uuid.Nil || input.UserID == uuid.Nil {
		return nil, domain.ErrInvalidInput
	}
	if input.Kano == nil && input.Moscow == nil {
		return nil, domain.ErrInvalidInput
	}

	scopeIDs, err := uc.resolveTaskAnalysisScope(ctx, input.TaskID, input.BoardID, input.ProjectID, input.UserID, input.TaskIDs, input.IncludeSubtasks)
	if err != nil {
		return nil, err
	}

	if input.Kano != nil {
		status, rating, comment, err := normalizeKanoAspect(input.Kano)
		if err != nil {
			return nil, err
		}
		for _, taskID := range scopeIDs {
			if err := uc.repo.UpsertTaskKanoAnalysis(ctx, taskID, input.BoardID, input.ProjectID, input.UserID, status, rating, comment); err != nil {
				return nil, err
			}
		}
	}

	if input.Moscow != nil {
		status, rating, comment, err := normalizeMoscowAspect(input.Moscow)
		if err != nil {
			return nil, err
		}
		for _, taskID := range scopeIDs {
			if err := uc.repo.UpsertTaskMoscowAnalysis(ctx, taskID, input.BoardID, input.ProjectID, input.UserID, status, rating, comment); err != nil {
				return nil, err
			}
		}
	}

	return uc.buildTaskAnalysisReport(ctx, input.TaskID, input.BoardID, input.ProjectID, input.UserID, scopeIDs, input.IncludeSubtasks)
}

func (uc *TaskUseCase) GetTaskAnalysis(ctx context.Context, input GetTaskAnalysisInput) (*domain.TaskAnalysisReport, error) {
	if input.ProjectID == uuid.Nil || input.BoardID == uuid.Nil || input.TaskID == uuid.Nil || input.UserID == uuid.Nil {
		return nil, domain.ErrInvalidInput
	}

	scopeIDs, err := uc.resolveTaskAnalysisScope(ctx, input.TaskID, input.BoardID, input.ProjectID, input.UserID, input.TaskIDs, input.IncludeSubtasks)
	if err != nil {
		return nil, err
	}
	return uc.buildTaskAnalysisReport(ctx, input.TaskID, input.BoardID, input.ProjectID, input.UserID, scopeIDs, input.IncludeSubtasks)
}

func (uc *TaskUseCase) resolveTaskAnalysisScope(
	ctx context.Context,
	rootTaskID uuid.UUID,
	boardID uuid.UUID,
	projectID uuid.UUID,
	userID uuid.UUID,
	extraTaskIDs []uuid.UUID,
	includeSubtasks bool,
) ([]uuid.UUID, error) {
	ids := make([]uuid.UUID, 0, 1+len(extraTaskIDs))
	ids = append(ids, rootTaskID)
	if len(extraTaskIDs) > 0 {
		normalized, err := normalizeUUIDList(extraTaskIDs)
		if err != nil {
			return nil, err
		}
		ids = append(ids, normalized...)
	}

	ids = uniqueTaskIDs(ids)
	if len(ids) == 0 {
		return nil, domain.ErrInvalidInput
	}

	tasks, err := uc.repo.GetTasksByIDs(ctx, boardID, projectID, userID, ids)
	if err != nil {
		return nil, err
	}
	if len(tasks) != len(ids) {
		return nil, domain.ErrNotFound
	}

	if !includeSubtasks {
		return ids, nil
	}

	boardTasks, err := uc.repo.ListTasksByBoard(ctx, boardID, projectID, userID)
	if err != nil {
		return nil, err
	}

	children := make(map[uuid.UUID][]uuid.UUID)
	for _, task := range boardTasks {
		for _, parentID := range task.ParentTaskIDs {
			children[parentID] = append(children[parentID], task.ID)
		}
	}

	seen := make(map[uuid.UUID]struct{}, len(ids))
	queue := make([]uuid.UUID, 0, len(ids))
	for _, id := range ids {
		if _, exists := seen[id]; exists {
			continue
		}
		seen[id] = struct{}{}
		queue = append(queue, id)
	}

	for len(queue) > 0 {
		current := queue[0]
		queue = queue[1:]
		for _, childID := range children[current] {
			if _, exists := seen[childID]; exists {
				continue
			}
			seen[childID] = struct{}{}
			ids = append(ids, childID)
			queue = append(queue, childID)
		}
	}

	return uniqueTaskIDs(ids), nil
}

func (uc *TaskUseCase) buildTaskAnalysisReport(
	ctx context.Context,
	rootTaskID uuid.UUID,
	boardID uuid.UUID,
	projectID uuid.UUID,
	userID uuid.UUID,
	scopeIDs []uuid.UUID,
	includeSubtasks bool,
) (*domain.TaskAnalysisReport, error) {
	snapshots := make([]domain.TaskAnalysisSnapshot, 0, len(scopeIDs))
	var kanoSummary *domain.TaskAnalysisSummary
	var moscowSummary *domain.TaskAnalysisSummary

	for _, taskID := range scopeIDs {
		snapshot := domain.TaskAnalysisSnapshot{TaskID: taskID}

		kanoAspect, err := uc.repo.GetTaskKanoAnalysis(ctx, taskID, boardID, projectID, userID)
		if err != nil {
			return nil, err
		}
		if kanoAspect != nil {
			snapshot.Kano = kanoAspect
			kanoSummary = appendAnalysisSummary(kanoSummary, kanoAspect)
		}

		moscowAspect, err := uc.repo.GetTaskMoscowAnalysis(ctx, taskID, boardID, projectID, userID)
		if err != nil {
			return nil, err
		}
		if moscowAspect != nil {
			snapshot.Moscow = moscowAspect
			moscowSummary = appendAnalysisSummary(moscowSummary, moscowAspect)
		}

		snapshots = append(snapshots, snapshot)
	}

	return &domain.TaskAnalysisReport{
		RootTaskID:      rootTaskID,
		ScopeTaskIDs:    scopeIDs,
		IncludeSubtasks: includeSubtasks,
		Tasks:           snapshots,
		KanoSummary:     finalizeAnalysisSummary(kanoSummary),
		MoscowSummary:   finalizeAnalysisSummary(moscowSummary),
	}, nil
}

func appendAnalysisSummary(summary *domain.TaskAnalysisSummary, aspect *domain.TaskAnalysisAspect) *domain.TaskAnalysisSummary {
	if aspect == nil {
		return summary
	}
	if summary == nil {
		summary = &domain.TaskAnalysisSummary{Distribution: make(map[string]int)}
	}
	if aspect.Status != "" {
		summary.Distribution[aspect.Status]++
	}
	if aspect.RatingQuantity > 0 {
		summary.RatedTasks++
		summary.RatingQuantity += aspect.RatingQuantity
		summary.RatingSum += aspect.RatingSum
	}
	return summary
}

func finalizeAnalysisSummary(summary *domain.TaskAnalysisSummary) *domain.TaskAnalysisSummary {
	if summary == nil {
		return nil
	}
	if summary.Distribution == nil {
		summary.Distribution = make(map[string]int)
	}
	if summary.RatingQuantity > 0 {
		avg := float64(summary.RatingSum) / float64(summary.RatingQuantity)
		summary.RatingAverage = &avg
	}
	return summary
}

func uniqueTaskIDs(values []uuid.UUID) []uuid.UUID {
	if len(values) == 0 {
		return nil
	}
	result := make([]uuid.UUID, 0, len(values))
	seen := make(map[uuid.UUID]struct{}, len(values))
	for _, id := range values {
		if id == uuid.Nil {
			continue
		}
		if _, exists := seen[id]; exists {
			continue
		}
		seen[id] = struct{}{}
		result = append(result, id)
	}
	return result
}

func normalizeKanoAspect(input *TaskAnalysisAspectInput) (string, *int64, *string, error) {
	if input == nil {
		return "", nil, nil, domain.ErrInvalidInput
	}
	status, err := normalizeKanoStatus(input.Status)
	if err != nil {
		return "", nil, nil, err
	}
	rating, err := normalizeAnalysisRating(input.Rating)
	if err != nil {
		return "", nil, nil, err
	}
	comment, err := normalizeAnalysisComment(input.Comment)
	if err != nil {
		return "", nil, nil, err
	}
	return status, rating, comment, nil
}

func normalizeMoscowAspect(input *TaskAnalysisAspectInput) (string, *int64, *string, error) {
	if input == nil {
		return "", nil, nil, domain.ErrInvalidInput
	}
	status, err := normalizeMoscowStatus(input.Status)
	if err != nil {
		return "", nil, nil, err
	}
	rating, err := normalizeAnalysisRating(input.Rating)
	if err != nil {
		return "", nil, nil, err
	}
	comment, err := normalizeAnalysisComment(input.Comment)
	if err != nil {
		return "", nil, nil, err
	}
	return status, rating, comment, nil
}

func normalizeKanoStatus(raw string) (string, error) {
	token := normalizeAnalysisToken(raw)
	switch token {
	case "must_be", "mustbe", "basic", "expected", "обязательное":
		return "must_be", nil
	case "performance", "one_dimensional", "onedimensional", "linear", "линейное":
		return "performance", nil
	case "attractive", "delighter", "excitement", "восторг":
		return "attractive", nil
	case "indifferent", "neutral", "безразличное":
		return "indifferent", nil
	case "reverse", "обратное":
		return "reverse", nil
	case "questionable", "unknown", "сомнительное":
		return "questionable", nil
	default:
		return "", domain.ErrInvalidInput
	}
}

func normalizeMoscowStatus(raw string) (string, error) {
	token := normalizeAnalysisToken(raw)
	switch token {
	case "must_have", "must", "musthave", "обязательно":
		return "must_have", nil
	case "should_have", "should", "shouldhave", "желательно":
		return "should_have", nil
	case "could_have", "could", "couldhave", "возможно":
		return "could_have", nil
	case "wont_have", "wont", "wonthave", "wont_have_for_now", "not_now", "не_сейчас", "не_будет":
		return "wont_have", nil
	default:
		return "", domain.ErrInvalidInput
	}
}

func normalizeAnalysisToken(raw string) string {
	value := strings.ToLower(strings.TrimSpace(raw))
	if value == "" {
		return ""
	}
	replacer := strings.NewReplacer(
		"-", "_",
		" ", "_",
		"'", "",
		"\"", "",
		"/", "_",
	)
	value = replacer.Replace(value)
	for strings.Contains(value, "__") {
		value = strings.ReplaceAll(value, "__", "_")
	}
	return strings.Trim(value, "_")
}

func normalizeAnalysisRating(raw *int64) (*int64, error) {
	if raw == nil {
		return nil, nil
	}
	if *raw < 0 || *raw > maxTaskAnalysisRating {
		return nil, domain.ErrInvalidInput
	}
	value := *raw
	return &value, nil
}

func normalizeAnalysisComment(raw *string) (*string, error) {
	if raw == nil {
		return nil, nil
	}
	trimmed := strings.TrimSpace(*raw)
	if len([]rune(trimmed)) > maxCommentLen {
		return nil, domain.ErrInvalidInput
	}
	result := trimmed
	return &result, nil
}
