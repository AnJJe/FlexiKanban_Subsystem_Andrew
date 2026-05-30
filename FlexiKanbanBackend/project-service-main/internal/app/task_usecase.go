package app

import (
	"compress/gzip"
	"context"
	"encoding/json"
	"fmt"
	"io"
	"os"
	"sort"
	"strconv"
	"strings"
	"time"

	"github.com/google/uuid"
	"project-service-main/internal/domain"
	"project-service-main/internal/ports"
)

type TaskUseCase struct {
	repo         ports.TaskRepository
	boardRepo    ports.BoardRepository
	projectRepo  ports.ProjectRepository
	storage      ports.FileStorage
	projectCache ports.ProjectCache
	featureStore ports.ProjectFeatureStore
}

const (
	SearchModeLevel = "level"
	SearchModeDeep  = "deep"
)

type CreateTaskInput struct {
	ProjectID       uuid.UUID
	BoardID         uuid.UUID
	ColumnID        uuid.UUID
	UserID          uuid.UUID
	SubProjectID    *uuid.UUID
	StartDate       *time.Time
	EndDate         *time.Time
	Title           string
	Description     *string
	Comment         *string
	Priority        *string
	Sprint          map[string]interface{}
	Difficulty      *string
	ColorIndication *string
	VisibleForRoles []string
	ParentTaskIDs   []uuid.UUID
	Status          map[string]interface{}
	Style           map[string]interface{}
	Assignees       []string
	AssigneesImg    []string
	Reviewers       []string
	Links           []string
	Favorite        *bool
	Done            *bool
}

type UpdateTaskInput struct {
	ID              uuid.UUID
	ProjectID       uuid.UUID
	BoardID         uuid.UUID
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
	Priority        *string
	Sprint          *map[string]interface{}
	Difficulty      *string
	ColorIndication *string
	VisibleForRoles *[]string
	ParentTaskIDs   *[]uuid.UUID
	Status          *map[string]interface{}
	Style           *map[string]interface{}
	Assignees       *[]string
	AssigneesImg    *[]string
	Reviewers       *[]string
	Links           *[]string
	Favorite        *bool
	Done            *bool
}

type MoveTaskInput struct {
	ProjectID  uuid.UUID
	BoardID    uuid.UUID
	TaskID     uuid.UUID
	UserID     uuid.UUID
	ToColumnID uuid.UUID
	OrderedIDs []uuid.UUID
	Position   *int
}

type SearchTasksInput struct {
	ProjectID  uuid.UUID
	BoardID    uuid.UUID
	UserID     uuid.UUID
	Query      *string
	ColumnID   *uuid.UUID
	ColumnIDs  []uuid.UUID
	Priority   *string
	SprintID   *string
	AssigneeID *uuid.UUID
	ReviewerID *uuid.UUID
	Favorite   *bool
	Done       *bool
	Limit      *int
	Offset     *int
	Mode       string
}

type TaskFileUploadInput struct {
	TaskID    uuid.UUID
	ProjectID uuid.UUID
	BoardID   uuid.UUID
	UserID    uuid.UUID
	TempPath  string
	FileName  string
	Size      int64
	Sniff     []byte
}

func NewTaskUseCase(
	repo ports.TaskRepository,
	boardRepo ports.BoardRepository,
	projectRepo ports.ProjectRepository,
	storage ports.FileStorage,
	projectCache ports.ProjectCache,
) *TaskUseCase {
	return &TaskUseCase{
		repo:         repo,
		boardRepo:    boardRepo,
		projectRepo:  projectRepo,
		storage:      storage,
		projectCache: projectCache,
	}
}

func (uc *TaskUseCase) SetFeatureStore(store ports.ProjectFeatureStore) {
	if uc == nil {
		return
	}
	uc.featureStore = store
}

func (uc *TaskUseCase) CreateTask(ctx context.Context, input CreateTaskInput) (*domain.Task, error) {
	if input.ProjectID == uuid.Nil || input.BoardID == uuid.Nil || input.ColumnID == uuid.Nil || input.UserID == uuid.Nil {
		return nil, domain.ErrInvalidInput
	}

	validatedTitle, err := validateRequiredText(input.Title, maxTitleLen)
	if err != nil {
		return nil, err
	}
	validatedDescription, err := validateOptionalText(input.Description, maxCommentLen)
	if err != nil {
		return nil, err
	}
	validatedComment, err := validateOptionalText(input.Comment, maxCommentLen)
	if err != nil {
		return nil, err
	}
	validatedPriority, err := validateTaskPriority(input.Priority)
	if err != nil {
		return nil, err
	}
	validatedDifficulty, err := validateTaskDifficulty(input.Difficulty)
	if err != nil {
		return nil, err
	}
	validatedColor, err := validateTaskColor(input.ColorIndication)
	if err != nil {
		return nil, err
	}
	validatedSprint, err := validateTaskSprint(input.Sprint)
	if err != nil {
		return nil, err
	}
	validatedVisibleRoles, err := validateRoleList(input.VisibleForRoles)
	if err != nil {
		return nil, err
	}
	validatedAssignees, err := validateUUIDStringList(input.Assignees, maxRolesPerEntity)
	if err != nil {
		return nil, err
	}
	validatedAssigneesImg, err := validateLinkList(input.AssigneesImg)
	if err != nil {
		return nil, err
	}
	validatedReviewers, err := validateUUIDStringList(input.Reviewers, maxRolesPerEntity)
	if err != nil {
		return nil, err
	}
	validatedLinks, err := validateLinkList(input.Links)
	if err != nil {
		return nil, err
	}
	validatedStyle, err := validateBoardStyle(input.Style)
	if err != nil {
		return nil, err
	}
	if input.StartDate != nil && input.EndDate != nil && input.StartDate.After(*input.EndDate) {
		return nil, domain.ErrInvalidInput
	}
	parentIDs, err := normalizeUUIDList(input.ParentTaskIDs)
	if err != nil {
		return nil, err
	}
	if input.SubProjectID != nil {
		if *input.SubProjectID == uuid.Nil || *input.SubProjectID == input.ProjectID {
			return nil, domain.ErrInvalidInput
		}
		if uc.projectRepo == nil {
			return nil, domain.ErrInternal
		}
		if _, err := uc.projectRepo.GetByID(ctx, *input.SubProjectID, input.UserID); err != nil {
			return nil, err
		}
	}
	status, err := validateTaskStatus(input.Status)
	if err != nil {
		return nil, err
	}

	status = mergeTaskStatus(status, taskStatusFields{
		Favorite:     input.Favorite,
		Done:         input.Done,
		Assignees:    validatedAssignees,
		AssigneesImg: validatedAssigneesImg,
		Reviewers:    validatedReviewers,
		Links:        validatedLinks,
		Style:        validatedStyle,
	})
	status, err = validateTaskStatus(status)
	if err != nil {
		return nil, err
	}

	task := &domain.Task{
		ID:              uuid.New(),
		BoardID:         input.BoardID,
		ColumnID:        &input.ColumnID,
		SubProjectID:    input.SubProjectID,
		StartDate:       input.StartDate,
		EndDate:         input.EndDate,
		Title:           validatedTitle,
		Description:     validatedDescription,
		Comment:         validatedComment,
		IsDeleted:       false,
		Status:          status,
		VisibleForRoles: validatedVisibleRoles,
		ParentTaskIDs:   parentIDs,
		Priority:        validatedPriority,
		Sprint:          validatedSprint,
		Difficulty:      validatedDifficulty,
		ColorIndication: validatedColor,
	}

	if containsUUID(parentIDs, task.ID) {
		return nil, domain.ErrInvalidInput
	}

	if err := uc.ensureDependencies(ctx, input.BoardID, input.ProjectID, input.UserID, parentIDs, statusBool(status, "done"), newCompletionCache()); err != nil {
		return nil, err
	}

	if err := uc.repo.CreateTask(ctx, task, input.ProjectID, input.UserID, input.ColumnID); err != nil {
		return nil, err
	}

	hydrateTaskDerivedFields(task)
	alerts, err := uc.findSprintConflicts(ctx, input.ProjectID, input.UserID, task.StartDate, task.EndDate, validatedSprint)
	if err != nil {
		return nil, err
	}
	task.Alerts = alerts
	if err := uc.applyTaskAutoDone(ctx, task, input.ProjectID, input.UserID, newCompletionCache()); err != nil {
		return nil, err
	}
	syncProjectFeatures(ctx, uc.featureStore, input.ProjectID)
	return task, nil
}

func (uc *TaskUseCase) UpdateTask(ctx context.Context, input UpdateTaskInput) (*domain.Task, error) {
	if input.ID == uuid.Nil || input.ProjectID == uuid.Nil || input.BoardID == uuid.Nil || input.UserID == uuid.Nil {
		return nil, domain.ErrInvalidInput
	}
	if input.Title == nil && input.Description == nil && input.Comment == nil && input.Priority == nil && input.Sprint == nil &&
		input.Difficulty == nil && input.ColorIndication == nil && input.VisibleForRoles == nil && input.ParentTaskIDs == nil &&
		input.Status == nil && input.Style == nil && input.Assignees == nil && input.AssigneesImg == nil && input.Reviewers == nil &&
		input.Links == nil && input.Favorite == nil && input.Done == nil && !input.SubProjectSet && !input.StartDateSet && !input.EndDateSet {
		return nil, domain.ErrInvalidInput
	}

	if input.SubProjectSet {
		if input.SubProjectID != nil {
			if *input.SubProjectID == uuid.Nil || *input.SubProjectID == input.ProjectID {
				return nil, domain.ErrInvalidInput
			}
			if uc.projectRepo == nil {
				return nil, domain.ErrInternal
			}
			if _, err := uc.projectRepo.GetByID(ctx, *input.SubProjectID, input.UserID); err != nil {
				return nil, err
			}
		}
	}

	var title *string
	if input.Title != nil {
		validatedTitle, err := validateRequiredText(*input.Title, maxTitleLen)
		if err != nil {
			return nil, err
		}
		title = &validatedTitle
	}
	validatedDescription, err := validateOptionalText(input.Description, maxCommentLen)
	if err != nil {
		return nil, err
	}
	validatedComment, err := validateOptionalText(input.Comment, maxCommentLen)
	if err != nil {
		return nil, err
	}
	validatedPriority, err := validateTaskPriority(input.Priority)
	if err != nil {
		return nil, err
	}
	validatedDifficulty, err := validateTaskDifficulty(input.Difficulty)
	if err != nil {
		return nil, err
	}
	validatedColor, err := validateTaskColor(input.ColorIndication)
	if err != nil {
		return nil, err
	}
	var validatedSprint *map[string]interface{}
	if input.Sprint != nil {
		validated, err := validateTaskSprint(*input.Sprint)
		if err != nil {
			return nil, err
		}
		validatedSprint = &validated
	}
	var validatedRoles *[]string
	if input.VisibleForRoles != nil {
		validated, err := validateRoleList(*input.VisibleForRoles)
		if err != nil {
			return nil, err
		}
		validatedRoles = &validated
	}
	var validatedAssignees []string
	if input.Assignees != nil {
		validated, err := validateUUIDStringList(*input.Assignees, maxRolesPerEntity)
		if err != nil {
			return nil, err
		}
		validatedAssignees = validated
	}
	var validatedAssigneesImg []string
	if input.AssigneesImg != nil {
		validated, err := validateLinkList(*input.AssigneesImg)
		if err != nil {
			return nil, err
		}
		validatedAssigneesImg = validated
	}
	var validatedReviewers []string
	if input.Reviewers != nil {
		validated, err := validateUUIDStringList(*input.Reviewers, maxRolesPerEntity)
		if err != nil {
			return nil, err
		}
		validatedReviewers = validated
	}
	var validatedLinks []string
	if input.Links != nil {
		validated, err := validateLinkList(*input.Links)
		if err != nil {
			return nil, err
		}
		validatedLinks = validated
	}
	var validatedStyle map[string]interface{}
	if input.Style != nil {
		validated, err := validateBoardStyle(*input.Style)
		if err != nil {
			return nil, err
		}
		validatedStyle = validated
	}
	var currentTask *domain.Task
	getCurrent := func() (*domain.Task, error) {
		if currentTask != nil {
			return currentTask, nil
		}
		task, err := uc.repo.GetTaskByID(ctx, input.ID, input.BoardID, input.ProjectID, input.UserID)
		if err != nil {
			return nil, err
		}
		hydrateTaskDerivedFields(task)
		currentTask = task
		return task, nil
	}
	if input.StartDateSet || input.EndDateSet {
		current, err := getCurrent()
		if err != nil {
			return nil, err
		}
		start := current.StartDate
		end := current.EndDate
		if input.StartDateSet {
			start = input.StartDate
		}
		if input.EndDateSet {
			end = input.EndDate
		}
		if start != nil && end != nil && start.After(*end) {
			return nil, domain.ErrInvalidInput
		}
	}
	var parentIDs *[]uuid.UUID
	var dependencies []uuid.UUID
	depsProvided := false
	if input.ParentTaskIDs != nil {
		normalized, err := normalizeUUIDList(*input.ParentTaskIDs)
		if err != nil {
			return nil, err
		}
		if containsUUID(normalized, input.ID) {
			return nil, domain.ErrInvalidInput
		}
		parentIDs = &normalized
		dependencies = normalized
		depsProvided = true
	}
	targetDone := resolveDoneInput(input.Done, input.Status)
	cache := newCompletionCache()
	var currentDone bool
	if depsProvided {
		if targetDone == nil {
			current, err := getCurrent()
			if err != nil {
				return nil, err
			}
			if err := uc.applyTaskAutoDone(ctx, current, input.ProjectID, input.UserID, cache); err != nil {
				return nil, err
			}
			currentDone = isTaskDone(current)
		}
	} else if targetDone != nil && *targetDone {
		current, err := getCurrent()
		if err != nil {
			return nil, err
		}
		if err := uc.applyTaskAutoDone(ctx, current, input.ProjectID, input.UserID, cache); err != nil {
			return nil, err
		}
		dependencies = current.ParentTaskIDs
		currentDone = isTaskDone(current)
	}

	requireDone := targetDone != nil && *targetDone
	if !requireDone && depsProvided && currentDone {
		requireDone = true
	}
	if depsProvided || requireDone {
		if err := uc.ensureDependencies(ctx, input.BoardID, input.ProjectID, input.UserID, dependencies, requireDone, cache); err != nil {
			return nil, err
		}
	}
	statusPatch, err := buildStatusPatch(input.Status, taskStatusFields{
		Favorite:     input.Favorite,
		Done:         input.Done,
		Assignees:    validatedAssignees,
		AssigneesImg: validatedAssigneesImg,
		Reviewers:    validatedReviewers,
		Links:        validatedLinks,
		Style:        validatedStyle,
		Override:     input.Assignees != nil || input.AssigneesImg != nil || input.Reviewers != nil || input.Links != nil || input.Style != nil || input.Favorite != nil || input.Done != nil,
	})
	if err != nil {
		return nil, err
	}

	update := &domain.TaskUpdate{
		ID:              input.ID,
		BoardID:         input.BoardID,
		ProjectID:       input.ProjectID,
		UserID:          input.UserID,
		SubProjectID:    input.SubProjectID,
		SubProjectSet:   input.SubProjectSet,
		StartDate:       input.StartDate,
		EndDate:         input.EndDate,
		StartDateSet:    input.StartDateSet,
		EndDateSet:      input.EndDateSet,
		Title:           title,
		Description:     validatedDescription,
		Comment:         validatedComment,
		Status:          statusPatch,
		VisibleForRoles: validatedRoles,
		ParentTaskIDs:   parentIDs,
		Priority:        validatedPriority,
		Sprint:          validatedSprint,
		Difficulty:      validatedDifficulty,
		ColorIndication: validatedColor,
	}

	if err := uc.repo.UpdateTask(ctx, update); err != nil {
		return nil, fmt.Errorf("persist task update: %w", err)
	}

	task, err := uc.repo.GetTaskByID(ctx, input.ID, input.BoardID, input.ProjectID, input.UserID)
	if err != nil {
		return nil, fmt.Errorf("reload task after update: %w", err)
	}
	hydrateTaskDerivedFields(task)
	if err := uc.applyTaskAutoDone(ctx, task, input.ProjectID, input.UserID, newCompletionCache()); err != nil {
		return nil, fmt.Errorf("apply auto-done after task update: %w", err)
	}
	alerts, err := uc.findSprintConflicts(ctx, input.ProjectID, input.UserID, task.StartDate, task.EndDate, task.Sprint)
	if err != nil {
		return nil, fmt.Errorf("find sprint conflicts after task update: %w", err)
	}
	task.Alerts = alerts
	syncProjectFeatures(ctx, uc.featureStore, input.ProjectID)
	return task, nil
}

func (uc *TaskUseCase) DeleteTask(ctx context.Context, id uuid.UUID, boardID uuid.UUID, projectID uuid.UUID, userID uuid.UUID) error {
	if id == uuid.Nil || boardID == uuid.Nil || projectID == uuid.Nil || userID == uuid.Nil {
		return domain.ErrInvalidInput
	}
	if err := uc.repo.DeleteTask(ctx, id, boardID, projectID, userID); err != nil {
		return err
	}
	syncProjectFeatures(ctx, uc.featureStore, projectID)
	return nil
}

func (uc *TaskUseCase) GetTask(ctx context.Context, id uuid.UUID, boardID uuid.UUID, projectID uuid.UUID, userID uuid.UUID) (*domain.Task, error) {
	if id == uuid.Nil || boardID == uuid.Nil || projectID == uuid.Nil || userID == uuid.Nil {
		return nil, domain.ErrInvalidInput
	}
	task, err := uc.repo.GetTaskByID(ctx, id, boardID, projectID, userID)
	if err != nil {
		return nil, err
	}
	files, err := uc.repo.ListTaskFiles(ctx, id, userID)
	if err != nil {
		return nil, err
	}
	task.Files = files
	hydrateTaskDerivedFields(task)
	if err := uc.applyTaskAutoDone(ctx, task, projectID, userID, newCompletionCache()); err != nil {
		return nil, err
	}
	return task, nil
}

func (uc *TaskUseCase) SearchTasks(ctx context.Context, input SearchTasksInput) ([]*domain.Task, int, error) {
	if input.ProjectID == uuid.Nil || input.BoardID == uuid.Nil || input.UserID == uuid.Nil {
		return nil, 0, domain.ErrInvalidInput
	}
	if input.Limit != nil && *input.Limit < 0 {
		return nil, 0, domain.ErrInvalidInput
	}
	if input.Offset != nil && *input.Offset < 0 {
		return nil, 0, domain.ErrInvalidInput
	}
	mode, err := normalizeSearchMode(input.Mode)
	if err != nil {
		return nil, 0, err
	}
	input.Mode = mode
	if mode == SearchModeDeep {
		return uc.searchTasksDeep(ctx, input)
	}
	tasks, err := uc.repo.ListTasksByBoard(ctx, input.BoardID, input.ProjectID, input.UserID)
	if err != nil {
		return nil, 0, err
	}
	query := ""
	if input.Query != nil {
		query = strings.TrimSpace(*input.Query)
	}
	filtered := make([]scoredTask, 0, len(tasks))
	cache := newCompletionCache()
	for _, task := range tasks {
		hydrateTaskDerivedFields(task)
		if err := uc.applyTaskAutoDone(ctx, task, input.ProjectID, input.UserID, cache); err != nil {
			return nil, 0, err
		}
		if !taskMatchesBaseFilters(task, input) {
			continue
		}
		score := 0
		if query != "" {
			score = taskSearchScore(task, query)
			if score == 0 {
				continue
			}
		}
		filtered = append(filtered, scoredTask{task: task, score: score})
	}
	if query != "" {
		sortTasksByRelevance(filtered)
	}
	items := collectScoredTasks(filtered)
	total := len(items)
	items = applyOffsetLimit(items, input.Offset, input.Limit)
	return items, total, nil
}

func (uc *TaskUseCase) MoveTask(ctx context.Context, input MoveTaskInput) error {
	if input.ProjectID == uuid.Nil || input.BoardID == uuid.Nil || input.TaskID == uuid.Nil || input.UserID == uuid.Nil || input.ToColumnID == uuid.Nil {
		return domain.ErrInvalidInput
	}
	if input.Position != nil && *input.Position < 0 {
		return domain.ErrInvalidInput
	}
	if len(input.OrderedIDs) > 0 {
		seen := make(map[uuid.UUID]struct{}, len(input.OrderedIDs))
		for _, id := range input.OrderedIDs {
			if id == uuid.Nil {
				return domain.ErrInvalidInput
			}
			if _, ok := seen[id]; ok {
				return domain.ErrInvalidInput
			}
			seen[id] = struct{}{}
		}
	}
	if err := uc.repo.MoveTask(ctx, input.TaskID, input.BoardID, input.ProjectID, input.UserID, input.ToColumnID, input.OrderedIDs, input.Position); err != nil {
		return err
	}
	syncProjectFeatures(ctx, uc.featureStore, input.ProjectID)
	return nil
}

func (uc *TaskUseCase) UploadTaskFile(ctx context.Context, input TaskFileUploadInput) (*domain.TaskFile, error) {
	if input.TaskID == uuid.Nil || input.ProjectID == uuid.Nil || input.BoardID == uuid.Nil || input.UserID == uuid.Nil || input.TempPath == "" || input.Size <= 0 {
		return nil, domain.ErrInvalidInput
	}
	if uc.storage == nil {
		return nil, domain.ErrInternal
	}

	if _, err := uc.repo.GetTaskByID(ctx, input.TaskID, input.BoardID, input.ProjectID, input.UserID); err != nil {
		return nil, err
	}

	count, err := uc.repo.CountTaskFiles(ctx, input.TaskID, input.UserID)
	if err != nil {
		return nil, err
	}
	if count >= MaxFilesPerTask {
		return nil, domain.ErrLimitExceeded
	}

	fileType, err := validateFileUpload(input.TempPath, input.FileName, input.Size, input.Sniff)
	if err != nil {
		return nil, err
	}
	moderationHash, err := computeImageModerationHash(input.TempPath, fileType)
	if err != nil {
		return nil, err
	}

	fileID := uuid.New()
	fileReader, err := os.Open(input.TempPath)
	if err != nil {
		return nil, err
	}
	defer fileReader.Close()

	fileURL, err := uc.storage.SaveCompressed(ctx, input.TaskID, fileID, fileReader)
	if err != nil {
		return nil, err
	}

	record := &domain.TaskFile{
		ID:                fileID,
		TaskID:            input.TaskID,
		FileURL:           fileURL,
		FileType:          fileType,
		NeedsBlur:         false,
		ModerationPending: moderationHash != nil,
		ModerationHash:    moderationHash,
		UploadedAt:        time.Now().UTC(),
	}

	if err := uc.repo.AddTaskFile(ctx, record, input.ProjectID, input.UserID); err != nil {
		_ = uc.storage.Delete(ctx, fileURL)
		return nil, err
	}
	return record, nil
}

func (uc *TaskUseCase) ListTaskFiles(ctx context.Context, taskID uuid.UUID, userID uuid.UUID) ([]*domain.TaskFile, error) {
	if taskID == uuid.Nil || userID == uuid.Nil {
		return nil, domain.ErrInvalidInput
	}
	return uc.repo.ListTaskFiles(ctx, taskID, userID)
}

func (uc *TaskUseCase) OpenTaskFile(ctx context.Context, fileID uuid.UUID, userID uuid.UUID) (*domain.TaskFile, io.ReadCloser, error) {
	if fileID == uuid.Nil || userID == uuid.Nil {
		return nil, nil, domain.ErrInvalidInput
	}
	if uc.storage == nil {
		return nil, nil, domain.ErrInternal
	}

	file, err := uc.repo.GetTaskFileByID(ctx, fileID, userID)
	if err != nil {
		return nil, nil, err
	}

	compressed, err := uc.storage.OpenCompressed(ctx, file.FileURL)
	if err != nil {
		return nil, nil, err
	}

	reader, err := gzip.NewReader(compressed)
	if err != nil {
		compressed.Close()
		return nil, nil, err
	}

	return file, &combinedReadCloser{reader: reader, closer: compressed}, nil
}

func (uc *TaskUseCase) DeleteTaskFile(ctx context.Context, fileID uuid.UUID, userID uuid.UUID) error {
	if fileID == uuid.Nil || userID == uuid.Nil {
		return domain.ErrInvalidInput
	}
	if uc.storage == nil {
		return domain.ErrInternal
	}

	file, err := uc.repo.GetTaskFileByID(ctx, fileID, userID)
	if err != nil {
		return err
	}
	if err := uc.repo.DeleteTaskFile(ctx, fileID, userID); err != nil {
		return err
	}
	if err := uc.storage.Delete(ctx, file.FileURL); err != nil {
		return err
	}
	return nil
}

// taskStatusFields описывает только те прикладные поля, которые исторически
// живут внутри JSONB `status`, но на уровне usecase уже воспринимаются как отдельные свойства задачи.
type taskStatusFields struct {
	// Favorite зеркалится в `status.favorite`.
	Favorite *bool
	// Done зеркалится в `status.done`.
	Done *bool
	// Assignees зеркалится в `status.assignees`.
	Assignees []string
	// AssigneesImg зеркалится в `status.assignees_img`.
	AssigneesImg []string
	// Reviewers зеркалится в `status.reviewers`.
	Reviewers []string
	// Links зеркалится в `status.links`.
	Links []string
	// Style зеркалится в `status.style`.
	Style map[string]interface{}
	// Override включает merge этих полей в итоговый JSONB patch.
	Override bool
}

// mergeTaskStatus встраивает известные прикладные поля обратно в JSONB status без полной перезаписи map.
func mergeTaskStatus(status map[string]interface{}, fields taskStatusFields) map[string]interface{} {
	if status == nil {
		status = make(map[string]interface{})
	}
	// status — это исторический JSONB-контейнер для "плавающих" UI-полей задачи.
	// Здесь обновляем только известные ключи, не вычищая остальные данные из уже сохранённого JSON.
	if fields.Favorite != nil {
		status["favorite"] = *fields.Favorite
	}
	if fields.Done != nil {
		status["done"] = *fields.Done
	}
	if fields.Assignees != nil {
		status["assignees"] = fields.Assignees
	}
	if fields.AssigneesImg != nil {
		status["assignees_img"] = fields.AssigneesImg
	}
	if fields.Reviewers != nil {
		status["reviewers"] = fields.Reviewers
	}
	if fields.Links != nil {
		status["links"] = fields.Links
	}
	if fields.Style != nil {
		status["style"] = fields.Style
	}
	return status
}

// buildStatusPatch подготавливает безопасный JSONB patch для SQL update после нормализации и повторной валидации.
func buildStatusPatch(base *map[string]interface{}, fields taskStatusFields) (*map[string]interface{}, error) {
	var status map[string]interface{}
	if base != nil {
		status = *base
	}
	if status != nil {
		// Сначала нормализуем входной JSON, чтобы не тащить дальше битые типы из старых записей.
		validated, err := validateTaskStatus(status)
		if err != nil {
			return nil, err
		}
		status = validated
	}
	if fields.Override {
		// Merge делаем в usecase до SQL:
		// так доменная логика явно решает, какие JSONB-поля меняются, а какие должны сохраниться как есть.
		status = mergeTaskStatus(status, fields)
	}
	if status != nil {
		// После merge валидируем второй раз, потому что новые поля могли прийти уже из HTTP payload текущего запроса.
		validated, err := validateTaskStatus(status)
		if err != nil {
			return nil, err
		}
		status = validated
	}
	if status == nil {
		return nil, nil
	}
	return &status, nil
}

// hydrateTaskDerivedFields раскладывает известные JSONB-поля обратно в явные поля domain.Task после чтения из БД.
func hydrateTaskDerivedFields(task *domain.Task) {
	if task == nil {
		return
	}
	status := task.Status
	if status == nil {
		return
	}
	// Здесь распаковываем "прикладные" поля обратно из JSONB status в явные доменные поля,
	// чтобы выше по стеку код работал не с сырой map, а с нормальными свойствами Task.
	if raw, ok := status["favorite"].(bool); ok {
		task.Favorite = &raw
	}
	if raw, ok := status["done"].(bool); ok {
		task.Done = &raw
	}
	if raw, ok := status["links"].([]interface{}); ok {
		task.Links = coerceStringList(raw)
	}
	if raw, ok := status["assignees"].([]interface{}); ok {
		task.Assignees = coerceStringList(raw)
	}
	if raw, ok := status["assignees_img"].([]interface{}); ok {
		task.AssigneesImg = coerceStringList(raw)
	}
	if raw, ok := status["reviewers"].([]interface{}); ok {
		task.Reviewers = coerceStringList(raw)
	}
	if raw, ok := status["style"].(map[string]interface{}); ok {
		task.Style = raw
	}
}

func coerceStringList(raw []interface{}) []string {
	result := make([]string, 0, len(raw))
	for _, item := range raw {
		if str, ok := item.(string); ok {
			result = append(result, str)
		}
	}
	return result
}

func taskMatchesFilters(task *domain.Task, input SearchTasksInput) bool {
	if !taskMatchesBaseFilters(task, input) {
		return false
	}
	if input.Query == nil || strings.TrimSpace(*input.Query) == "" {
		return true
	}
	return taskSearchScore(task, *input.Query) > 0
}

func taskMatchesBaseFilters(task *domain.Task, input SearchTasksInput) bool {
	if task == nil {
		return false
	}
	if input.ColumnID != nil {
		if task.ColumnID == nil || *task.ColumnID != *input.ColumnID {
			return false
		}
	}
	if len(input.ColumnIDs) > 0 {
		found := false
		for _, col := range input.ColumnIDs {
			if task.ColumnID != nil && *task.ColumnID == col {
				found = true
				break
			}
		}
		if !found {
			return false
		}
	}
	if input.Priority != nil {
		if task.Priority == nil || strings.TrimSpace(strings.ToLower(*task.Priority)) != strings.TrimSpace(strings.ToLower(*input.Priority)) {
			return false
		}
	}
	if input.SprintID != nil {
		if !matchesSprint(task.Sprint, *input.SprintID) {
			return false
		}
	}
	if input.AssigneeID != nil {
		if !containsString(task.Assignees, input.AssigneeID.String()) {
			return false
		}
	}
	if input.ReviewerID != nil {
		if !containsString(task.Reviewers, input.ReviewerID.String()) {
			return false
		}
	}
	if input.Favorite != nil {
		val := false
		if task.Favorite != nil {
			val = *task.Favorite
		}
		if val != *input.Favorite {
			return false
		}
	}
	if input.Done != nil {
		val := false
		if task.Done != nil {
			val = *task.Done
		}
		if val != *input.Done {
			return false
		}
	}
	return true
}

func matchesSprint(sprint map[string]interface{}, sprintID string) bool {
	if sprint == nil {
		return false
	}
	for _, key := range []string{"id", "sprint_id", "key", "code"} {
		if raw, ok := sprint[key]; ok {
			if str, ok := raw.(string); ok && str == sprintID {
				return true
			}
		}
	}
	return false
}

func containsString(values []string, target string) bool {
	for _, v := range values {
		if v == target {
			return true
		}
	}
	return false
}

func applyOffsetLimit(tasks []*domain.Task, offset *int, limit *int) []*domain.Task {
	start := 0
	if offset != nil && *offset > 0 {
		start = *offset
		if start > len(tasks) {
			return []*domain.Task{}
		}
	}
	end := len(tasks)
	if limit != nil && *limit >= 0 {
		if start+*limit < end {
			end = start + *limit
		}
	}
	return tasks[start:end]
}

type scoredTask struct {
	task  *domain.Task
	score int
}

func sortTasksByRelevance(tasks []scoredTask) {
	sort.SliceStable(tasks, func(i, j int) bool {
		return tasks[i].score > tasks[j].score
	})
}

func collectScoredTasks(tasks []scoredTask) []*domain.Task {
	if len(tasks) == 0 {
		return nil
	}
	result := make([]*domain.Task, 0, len(tasks))
	for _, item := range tasks {
		result = append(result, item.task)
	}
	return result
}

func derefStringList(value *[]string) []string {
	if value == nil {
		return nil
	}
	return *value
}

type completionCache struct {
	completed map[uuid.UUID]bool
	visiting  map[uuid.UUID]struct{}
}

func newCompletionCache() *completionCache {
	return &completionCache{
		completed: make(map[uuid.UUID]bool),
		visiting:  make(map[uuid.UUID]struct{}),
	}
}

func normalizeUUIDList(values []uuid.UUID) ([]uuid.UUID, error) {
	if len(values) == 0 {
		return nil, nil
	}
	result := make([]uuid.UUID, 0, len(values))
	seen := make(map[uuid.UUID]struct{}, len(values))
	for _, id := range values {
		if id == uuid.Nil {
			return nil, domain.ErrInvalidInput
		}
		if _, ok := seen[id]; ok {
			continue
		}
		seen[id] = struct{}{}
		result = append(result, id)
	}
	return result, nil
}

func containsUUID(values []uuid.UUID, target uuid.UUID) bool {
	for _, id := range values {
		if id == target {
			return true
		}
	}
	return false
}

func statusBool(status map[string]interface{}, key string) bool {
	if status == nil {
		return false
	}
	raw, ok := status[key]
	if !ok {
		return false
	}
	val, ok := raw.(bool)
	return ok && val
}

func resolveDoneInput(done *bool, status *map[string]interface{}) *bool {
	if done != nil {
		return done
	}
	if status == nil {
		return nil
	}
	raw, ok := (*status)["done"]
	if !ok {
		return nil
	}
	val, ok := raw.(bool)
	if !ok {
		return nil
	}
	return &val
}

func isTaskDone(task *domain.Task) bool {
	return task != nil && task.Done != nil && *task.Done
}

func normalizeSearchMode(raw string) (string, error) {
	trimmed := strings.TrimSpace(raw)
	if trimmed == "" {
		return SearchModeLevel, nil
	}
	switch strings.ToLower(trimmed) {
	case SearchModeLevel, "shallow", "flat":
		return SearchModeLevel, nil
	case SearchModeDeep, "tree", "recursive":
		return SearchModeDeep, nil
	default:
		return "", domain.ErrInvalidInput
	}
}

func (uc *TaskUseCase) ensureDependencies(ctx context.Context, boardID uuid.UUID, projectID uuid.UUID, userID uuid.UUID, deps []uuid.UUID, requireDone bool, cache *completionCache) error {
	if len(deps) == 0 {
		return nil
	}
	if cache == nil {
		cache = newCompletionCache()
	}
	tasks, err := uc.repo.GetTasksByIDs(ctx, boardID, projectID, userID, deps)
	if err != nil {
		return err
	}
	if len(tasks) != len(deps) {
		return domain.ErrNotFound
	}
	if !requireDone {
		return nil
	}
	for _, task := range tasks {
		hydrateTaskDerivedFields(task)
		if err := uc.applyTaskAutoDone(ctx, task, projectID, userID, cache); err != nil {
			return err
		}
		if !isTaskDone(task) {
			return domain.ErrInvalidInput
		}
	}
	return nil
}

func (uc *TaskUseCase) dependenciesDone(ctx context.Context, boardID uuid.UUID, projectID uuid.UUID, userID uuid.UUID, deps []uuid.UUID, cache *completionCache) (bool, error) {
	if len(deps) == 0 {
		return true, nil
	}
	if cache == nil {
		cache = newCompletionCache()
	}
	tasks, err := uc.repo.GetTasksByIDs(ctx, boardID, projectID, userID, deps)
	if err != nil {
		return false, err
	}
	if len(tasks) != len(deps) {
		return false, domain.ErrNotFound
	}
	for _, task := range tasks {
		hydrateTaskDerivedFields(task)
		if err := uc.applyTaskAutoDone(ctx, task, projectID, userID, cache); err != nil {
			return false, err
		}
		if !isTaskDone(task) {
			return false, nil
		}
	}
	return true, nil
}

func (uc *TaskUseCase) applyTaskAutoDone(ctx context.Context, task *domain.Task, projectID uuid.UUID, userID uuid.UUID, cache *completionCache) error {
	if task == nil || task.SubProjectID == nil {
		return nil
	}
	if uc.boardRepo == nil || uc.projectRepo == nil {
		return domain.ErrInternal
	}
	if cache == nil {
		cache = newCompletionCache()
	}
	completed, err := uc.isProjectCompleted(ctx, *task.SubProjectID, userID, cache)
	if err != nil {
		return fmt.Errorf("resolve sub-project completion for task %s: %w", task.ID, err)
	}
	if !completed {
		return nil
	}
	if len(task.ParentTaskIDs) > 0 {
		done, err := uc.dependenciesDone(ctx, task.BoardID, projectID, userID, task.ParentTaskIDs, cache)
		if err != nil {
			return fmt.Errorf("resolve parent dependencies for auto-done task %s: %w", task.ID, err)
		}
		if !done {
			return nil
		}
	}
	val := true
	task.Done = &val
	if task.Status == nil {
		task.Status = make(map[string]interface{})
	}
	task.Status["done"] = true
	return nil
}

func (uc *TaskUseCase) isProjectCompleted(ctx context.Context, projectID uuid.UUID, userID uuid.UUID, cache *completionCache) (bool, error) {
	if cache == nil {
		cache = newCompletionCache()
	}
	if val, ok := cache.completed[projectID]; ok {
		return val, nil
	}
	if _, ok := cache.visiting[projectID]; ok {
		return false, nil
	}
	cache.visiting[projectID] = struct{}{}
	if uc.boardRepo == nil {
		return false, domain.ErrInternal
	}
	boards, err := uc.boardRepo.ListBoardsByProject(ctx, projectID, userID)
	if err != nil {
		if isInaccessibleProjectScopeError(err) {
			cache.completed[projectID] = false
			delete(cache.visiting, projectID)
			return false, nil
		}
		return false, err
	}
	hasTasks := false
	for _, board := range boards {
		tasks, err := uc.repo.ListTasksByBoard(ctx, board.ID, projectID, userID)
		if err != nil {
			if isInaccessibleProjectScopeError(err) {
				continue
			}
			return false, err
		}
		for _, task := range tasks {
			hydrateTaskDerivedFields(task)
			if err := uc.applyTaskAutoDone(ctx, task, projectID, userID, cache); err != nil {
				return false, err
			}
			if !isTaskDone(task) {
				cache.completed[projectID] = false
				delete(cache.visiting, projectID)
				return false, nil
			}
			hasTasks = true
		}
	}
	if !hasTasks {
		cache.completed[projectID] = false
	} else {
		cache.completed[projectID] = true
	}
	delete(cache.visiting, projectID)
	return cache.completed[projectID], nil
}

func clonePath(path []domain.TaskPathNode) []domain.TaskPathNode {
	if len(path) == 0 {
		return nil
	}
	clone := make([]domain.TaskPathNode, len(path))
	copy(clone, path)
	return clone
}

func (uc *TaskUseCase) searchTasksDeep(ctx context.Context, input SearchTasksInput) ([]*domain.Task, int, error) {
	if uc.boardRepo == nil || uc.projectRepo == nil {
		return nil, 0, domain.ErrInternal
	}
	project, err := loadProjectByID(ctx, uc.projectRepo, uc.projectCache, input.ProjectID, input.UserID)
	if err != nil {
		return nil, 0, err
	}
	board, err := uc.boardRepo.GetBoardByID(ctx, input.BoardID, input.ProjectID, input.UserID)
	if err != nil {
		return nil, 0, err
	}
	rootPath := []domain.TaskPathNode{
		{Kind: "project", ID: project.ID, Title: project.Title},
		{Kind: "board", ID: board.ID, Title: board.Title},
	}

	type searchNode struct {
		projectID uuid.UUID
		boardID   uuid.UUID
		path      []domain.TaskPathNode
	}
	queue := []searchNode{{projectID: project.ID, boardID: board.ID, path: rootPath}}
	visitedBoards := make(map[uuid.UUID]struct{})
	visitedProjects := map[uuid.UUID]struct{}{project.ID: {}}
	cache := newCompletionCache()
	query := ""
	if input.Query != nil {
		query = strings.TrimSpace(*input.Query)
	}

	var results []scoredTask
	for len(queue) > 0 {
		node := queue[0]
		queue = queue[1:]
		if _, ok := visitedBoards[node.boardID]; ok {
			continue
		}
		visitedBoards[node.boardID] = struct{}{}

		tasks, err := uc.repo.ListTasksByBoard(ctx, node.boardID, node.projectID, input.UserID)
		if err != nil {
			return nil, 0, err
		}
		subprojectTask := make(map[uuid.UUID]*domain.Task)
		subprojectIDs := make([]uuid.UUID, 0)
		for _, task := range tasks {
			hydrateTaskDerivedFields(task)
			if err := uc.applyTaskAutoDone(ctx, task, node.projectID, input.UserID, cache); err != nil {
				return nil, 0, err
			}
			task.Path = clonePath(node.path)
			if taskMatchesBaseFilters(task, input) {
				score := 0
				if query != "" {
					score = taskSearchScore(task, query)
				}
				if query == "" || score > 0 {
					results = append(results, scoredTask{task: task, score: score})
				}
			}
			if task.SubProjectID == nil {
				continue
			}
			subID := *task.SubProjectID
			if _, ok := visitedProjects[subID]; ok {
				continue
			}
			if _, ok := subprojectTask[subID]; ok {
				continue
			}
			subprojectTask[subID] = task
			subprojectIDs = append(subprojectIDs, subID)
		}

		if len(subprojectIDs) == 0 {
			continue
		}
		subprojects, err := loadProjectsByIDs(ctx, uc.projectRepo, uc.projectCache, subprojectIDs, input.UserID)
		if err != nil {
			return nil, 0, err
		}
		for _, subID := range subprojectIDs {
			subProject, ok := subprojects[subID]
			if !ok || subProject == nil {
				visitedProjects[subID] = struct{}{}
				continue
			}
			subBoards, err := uc.boardRepo.ListBoardsByProject(ctx, subID, input.UserID)
			if err != nil {
				if isInaccessibleProjectScopeError(err) {
					visitedProjects[subID] = struct{}{}
					continue
				}
				return nil, 0, err
			}
			visitedProjects[subID] = struct{}{}
			parentTask := subprojectTask[subID]
			for _, subBoard := range subBoards {
				path := clonePath(node.path)
				path = append(path, domain.TaskPathNode{Kind: "task", ID: parentTask.ID, Title: parentTask.Title})
				path = append(path, domain.TaskPathNode{Kind: "project", ID: subProject.ID, Title: subProject.Title})
				path = append(path, domain.TaskPathNode{Kind: "board", ID: subBoard.ID, Title: subBoard.Title})
				queue = append(queue, searchNode{projectID: subID, boardID: subBoard.ID, path: path})
			}
		}
	}

	if query != "" {
		sortTasksByRelevance(results)
	}
	items := collectScoredTasks(results)
	total := len(items)
	items = applyOffsetLimit(items, input.Offset, input.Limit)
	return items, total, nil
}

func (uc *TaskUseCase) findSprintConflicts(ctx context.Context, projectID uuid.UUID, userID uuid.UUID, startDate *time.Time, endDate *time.Time, childSprint map[string]interface{}) ([]domain.TaskAlert, error) {
	childStart := startDate
	childEnd := endDate
	if sprintStart, sprintEnd := extractSprintRange(childSprint); sprintStart != nil || sprintEnd != nil {
		childStart = sprintStart
		childEnd = sprintEnd
	}
	if childStart == nil && childEnd == nil {
		return nil, nil
	}
	parents, err := uc.repo.ListTasksBySubProjectID(ctx, projectID, userID)
	if err != nil {
		return nil, err
	}
	var alerts []domain.TaskAlert
	for _, parent := range parents {
		if parent == nil || parent.Sprint == nil {
			continue
		}
		parentStart, parentEnd := extractSprintRange(parent.Sprint)
		if parentStart == nil && parentEnd == nil {
			continue
		}
		if sprintRangeContains(parentStart, parentEnd, childStart, childEnd) {
			continue
		}
		parentID := parent.ID
		alerts = append(alerts, domain.TaskAlert{
			Type:            "sprint_outside_parent",
			Message:         "Сроки задачи выходят за пределы спринта родительской задачи.",
			ParentTaskID:    &parentID,
			SuggestedSprint: buildSuggestedSprint(parentStart, parentEnd, childStart, childEnd),
		})
	}
	if len(alerts) == 0 {
		return nil, nil
	}
	return alerts, nil
}

func sprintRangeContains(parentStart *time.Time, parentEnd *time.Time, childStart *time.Time, childEnd *time.Time) bool {
	if childStart != nil {
		if parentStart != nil && childStart.Before(*parentStart) {
			return false
		}
		if parentEnd != nil && childStart.After(*parentEnd) {
			return false
		}
	}
	if childEnd != nil {
		if parentStart != nil && childEnd.Before(*parentStart) {
			return false
		}
		if parentEnd != nil && childEnd.After(*parentEnd) {
			return false
		}
	}
	return true
}

func extractSprintRange(sprint map[string]interface{}) (*time.Time, *time.Time) {
	start := parseSprintTime(sprint, []string{"start", "start_date", "from", "begin"})
	end := parseSprintTime(sprint, []string{"end", "end_date", "to", "finish"})
	return start, end
}

func parseSprintTime(sprint map[string]interface{}, keys []string) *time.Time {
	if sprint == nil {
		return nil
	}
	for _, key := range keys {
		raw, ok := sprint[key]
		if !ok {
			continue
		}
		if parsed := parseTimeValue(raw); parsed != nil {
			return parsed
		}
	}
	return nil
}

func parseTimeValue(raw interface{}) *time.Time {
	switch v := raw.(type) {
	case time.Time:
		return &v
	case *time.Time:
		return v
	case string:
		trimmed := strings.TrimSpace(v)
		if trimmed == "" {
			return nil
		}
		if parsed, err := time.Parse(time.RFC3339, trimmed); err == nil {
			return &parsed
		}
		if num, err := strconv.ParseInt(trimmed, 10, 64); err == nil {
			return unixToTime(num)
		}
	case float64:
		return unixToTime(int64(v))
	case int64:
		return unixToTime(v)
	case int:
		return unixToTime(int64(v))
	case json.Number:
		if num, err := v.Int64(); err == nil {
			return unixToTime(num)
		}
	}
	return nil
}

func unixToTime(value int64) *time.Time {
	if value == 0 {
		return nil
	}
	sec := value
	if value > 1_000_000_000_000 {
		sec = value / 1000
	}
	t := time.Unix(sec, 0).UTC()
	return &t
}

func buildSuggestedSprint(parentStart *time.Time, parentEnd *time.Time, childStart *time.Time, childEnd *time.Time) map[string]interface{} {
	start := earliestTime(parentStart, childStart)
	end := latestTime(parentEnd, childEnd)
	if start == nil && end == nil {
		return nil
	}
	payload := make(map[string]interface{})
	if start != nil {
		payload["start_date"] = start.UTC().Format(time.RFC3339)
	}
	if end != nil {
		payload["end_date"] = end.UTC().Format(time.RFC3339)
	}
	return payload
}

func earliestTime(a *time.Time, b *time.Time) *time.Time {
	if a == nil {
		return b
	}
	if b == nil {
		return a
	}
	if b.Before(*a) {
		return b
	}
	return a
}

func latestTime(a *time.Time, b *time.Time) *time.Time {
	if a == nil {
		return b
	}
	if b == nil {
		return a
	}
	if b.After(*a) {
		return b
	}
	return a
}
