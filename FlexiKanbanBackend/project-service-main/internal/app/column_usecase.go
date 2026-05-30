package app

import (
	"context"
	"fmt"
	"strings"

	"github.com/google/uuid"
	"project-service-main/internal/domain"
	"project-service-main/internal/ports"
)

type ColumnUseCase struct {
	repo         ports.ColumnRepository
	boardRepo    ports.BoardRepository
	taskRepo     ports.TaskRepository
	featureStore ports.ProjectFeatureStore
}

type CreateColumnInput struct {
	ProjectID       uuid.UUID
	BoardID         uuid.UUID
	UserID          uuid.UUID
	Title           *string
	Comment         *string
	Color           map[string]interface{}
	Status          map[string]interface{}
	VisibleForRoles *[]string
	TemplateID      *uuid.UUID
	GroupKey        *string
}

type UpdateColumnInput struct {
	ID              uuid.UUID
	ProjectID       uuid.UUID
	BoardID         uuid.UUID
	UserID          uuid.UUID
	Title           *string
	Comment         *string
	Color           *map[string]interface{}
	Status          *map[string]interface{}
	VisibleForRoles *[]string
}

type ReorderColumnsInput struct {
	ProjectID uuid.UUID
	BoardID   uuid.UUID
	UserID    uuid.UUID
	GroupKey  *string
	ColumnIDs []uuid.UUID
}

type CreateColumnTemplateInput struct {
	ColumnID    uuid.UUID
	BoardID     uuid.UUID
	ProjectID   uuid.UUID
	UserID      uuid.UUID
	Name        string
	Description *string
	Comment     *string
	WhoCanUse   []uuid.UUID
}

type RecommendColumnTemplatesInput struct {
	ProjectID       uuid.UUID
	BoardID         uuid.UUID
	UserID          uuid.UUID
	Title           *string
	Comment         *string
	Color           map[string]interface{}
	Status          map[string]interface{}
	VisibleForRoles []string
	Limit           int
}

type CreateColumnFromTemplateInput struct {
	ProjectID       uuid.UUID
	BoardID         uuid.UUID
	UserID          uuid.UUID
	TemplateID      uuid.UUID
	Title           *string
	Comment         *string
	Color           map[string]interface{}
	Status          map[string]interface{}
	VisibleForRoles *[]string
	GroupKey        *string
}

type DuplicateColumnInput struct {
	ProjectID uuid.UUID
	BoardID   uuid.UUID
	UserID    uuid.UUID
	ColumnID  uuid.UUID
	Title     *string
	GroupKey  *string
}

func NewColumnUseCase(repo ports.ColumnRepository) *ColumnUseCase {
	return &ColumnUseCase{repo: repo}
}

func (uc *ColumnUseCase) SetBoardRepository(repo ports.BoardRepository) {
	if uc == nil {
		return
	}
	uc.boardRepo = repo
}

func (uc *ColumnUseCase) SetFeatureStore(store ports.ProjectFeatureStore) {
	if uc == nil {
		return
	}
	uc.featureStore = store
}

func (uc *ColumnUseCase) SetTaskRepository(repo ports.TaskRepository) {
	if uc == nil {
		return
	}
	uc.taskRepo = repo
}

func (uc *ColumnUseCase) CreateColumn(ctx context.Context, input CreateColumnInput) (*domain.Column, error) {
	if input.ProjectID == uuid.Nil || input.BoardID == uuid.Nil || input.UserID == uuid.Nil {
		return nil, domain.ErrInvalidInput
	}

	var (
		template        *domain.ColumnTemplate
		nestedTaskSpecs []templateTaskSpec
		groupKeyInput   = input.GroupKey
		err             error
	)
	if input.TemplateID != nil {
		template, err = uc.repo.GetColumnTemplateByID(ctx, *input.TemplateID, input.UserID)
		if err != nil {
			return nil, err
		}
		nestedTaskSpecs, err = parseTemplateTaskSpecs(template.Structure[templateTasksKey])
		if err != nil {
			return nil, err
		}
		if groupKeyInput == nil {
			if val, ok := template.Structure[templateGroupKey].(string); ok {
				groupKeyInput = &val
			}
		}
	}

	groupKey, err := normalizeColumnGroupKey(groupKeyInput)
	if err != nil {
		return nil, err
	}

	title := ""
	if input.Title != nil {
		title = *input.Title
	} else if template != nil {
		if val, ok := template.Structure["title"].(string); ok {
			title = val
		}
	}
	validatedTitle, err := validateRequiredText(title, maxTitleLen)
	if err != nil {
		return nil, err
	}

	comment := input.Comment
	if comment == nil && template != nil {
		if val, ok := template.Structure["comment"].(string); ok {
			comment = &val
		}
	}
	validatedComment, err := validateOptionalText(comment, maxCommentLen)
	if err != nil {
		return nil, err
	}

	color := input.Color
	if color == nil && template != nil {
		if val, ok := template.Structure["color"].(map[string]interface{}); ok {
			color = val
		}
	}
	validatedColor, err := validateColumnColor(color)
	if err != nil {
		return nil, err
	}

	status := input.Status
	if status == nil && template != nil {
		if val, ok := template.Structure["status"].(map[string]interface{}); ok {
			status = val
		}
	}
	validatedStatus, err := validateColumnStatus(status)
	if err != nil {
		return nil, err
	}

	var roles []string
	if input.VisibleForRoles != nil {
		roles = *input.VisibleForRoles
	} else if template != nil {
		if raw, ok := template.Structure["visible_for_roles"].([]interface{}); ok {
			roles = coerceRoleList(raw)
		}
		if raw, ok := template.Structure["visible_for_roles"].([]string); ok {
			roles = raw
		}
	}
	validatedRoles, err := validateRoleList(roles)
	if err != nil {
		return nil, err
	}

	column := &domain.Column{
		ID:              uuid.New(),
		BoardID:         input.BoardID,
		Title:           validatedTitle,
		Comment:         validatedComment,
		Color:           validatedColor,
		Status:          validatedStatus,
		VisibleForRoles: validatedRoles,
		IsDeleted:       false,
	}

	if err := uc.repo.CreateColumn(ctx, column, input.ProjectID, input.UserID, groupKey); err != nil {
		return nil, err
	}
	if _, err := createTemplateTasks(ctx, uc.taskRepo, input.ProjectID, input.BoardID, column.ID, input.UserID, nestedTaskSpecs); err != nil {
		return nil, err
	}
	if len(nestedTaskSpecs) > 0 {
		syncProjectFeatures(ctx, uc.featureStore, input.ProjectID)
	}
	return column, nil
}

func (uc *ColumnUseCase) CreateColumnFromTemplate(ctx context.Context, input CreateColumnFromTemplateInput) (*domain.Column, error) {
	if input.TemplateID == uuid.Nil {
		return nil, domain.ErrInvalidInput
	}
	return uc.CreateColumn(ctx, CreateColumnInput{
		ProjectID:       input.ProjectID,
		BoardID:         input.BoardID,
		UserID:          input.UserID,
		Title:           input.Title,
		Comment:         input.Comment,
		Color:           input.Color,
		Status:          input.Status,
		VisibleForRoles: input.VisibleForRoles,
		TemplateID:      &input.TemplateID,
		GroupKey:        input.GroupKey,
	})
}

func (uc *ColumnUseCase) UpdateColumn(ctx context.Context, input UpdateColumnInput) (*domain.Column, error) {
	if input.ID == uuid.Nil || input.ProjectID == uuid.Nil || input.BoardID == uuid.Nil || input.UserID == uuid.Nil {
		return nil, domain.ErrInvalidInput
	}
	if input.Title == nil && input.Comment == nil && input.Color == nil && input.Status == nil && input.VisibleForRoles == nil {
		return nil, domain.ErrInvalidInput
	}

	var title *string
	if input.Title != nil {
		validatedTitle, err := validateRequiredText(*input.Title, maxTitleLen)
		if err != nil {
			return nil, err
		}
		title = &validatedTitle
	}

	comment, err := validateOptionalText(input.Comment, maxCommentLen)
	if err != nil {
		return nil, err
	}

	var color *map[string]interface{}
	if input.Color != nil {
		validatedColor, err := validateColumnColor(*input.Color)
		if err != nil {
			return nil, err
		}
		color = &validatedColor
	}

	var status *map[string]interface{}
	if input.Status != nil {
		validatedStatus, err := validateColumnStatus(*input.Status)
		if err != nil {
			return nil, err
		}
		status = &validatedStatus
	}

	var roles *[]string
	if input.VisibleForRoles != nil {
		validatedRoles, err := validateRoleList(*input.VisibleForRoles)
		if err != nil {
			return nil, err
		}
		roles = &validatedRoles
	}

	update := &domain.ColumnUpdate{
		ID:              input.ID,
		BoardID:         input.BoardID,
		ProjectID:       input.ProjectID,
		UserID:          input.UserID,
		Title:           title,
		Comment:         comment,
		Color:           color,
		Status:          status,
		VisibleForRoles: roles,
	}

	if err := uc.repo.UpdateColumn(ctx, update); err != nil {
		return nil, err
	}
	return uc.GetColumn(ctx, input.ID, input.BoardID, input.ProjectID, input.UserID)
}

func (uc *ColumnUseCase) DeleteColumn(ctx context.Context, id uuid.UUID, boardID uuid.UUID, projectID uuid.UUID, userID uuid.UUID) error {
	if id == uuid.Nil || boardID == uuid.Nil || projectID == uuid.Nil || userID == uuid.Nil {
		return domain.ErrInvalidInput
	}
	return uc.repo.DeleteColumn(ctx, id, boardID, projectID, userID)
}

func (uc *ColumnUseCase) GetColumn(ctx context.Context, id uuid.UUID, boardID uuid.UUID, projectID uuid.UUID, userID uuid.UUID) (*domain.Column, error) {
	if id == uuid.Nil || boardID == uuid.Nil || projectID == uuid.Nil || userID == uuid.Nil {
		return nil, domain.ErrInvalidInput
	}
	return uc.repo.GetColumnByID(ctx, id, boardID, projectID, userID)
}

func (uc *ColumnUseCase) ListColumns(ctx context.Context, boardID uuid.UUID, projectID uuid.UUID, userID uuid.UUID, groupKey *string) ([]*domain.Column, error) {
	if boardID == uuid.Nil || projectID == uuid.Nil || userID == uuid.Nil {
		return nil, domain.ErrInvalidInput
	}
	key, err := normalizeColumnGroupKey(groupKey)
	if err != nil {
		return nil, err
	}
	return uc.repo.ListColumnsByBoard(ctx, boardID, projectID, userID, key)
}

func (uc *ColumnUseCase) ReorderColumns(ctx context.Context, input ReorderColumnsInput) error {
	if input.ProjectID == uuid.Nil || input.BoardID == uuid.Nil || input.UserID == uuid.Nil {
		return domain.ErrInvalidInput
	}
	if len(input.ColumnIDs) == 0 {
		return domain.ErrInvalidInput
	}
	key, err := normalizeColumnGroupKey(input.GroupKey)
	if err != nil {
		return err
	}
	seen := make(map[uuid.UUID]struct{}, len(input.ColumnIDs))
	for _, id := range input.ColumnIDs {
		if id == uuid.Nil {
			return domain.ErrInvalidInput
		}
		if _, exists := seen[id]; exists {
			return domain.ErrInvalidInput
		}
		seen[id] = struct{}{}
	}
	return uc.repo.ReorderColumns(ctx, input.BoardID, input.ProjectID, input.UserID, key, input.ColumnIDs)
}

func (uc *ColumnUseCase) CreateTemplateFromColumn(ctx context.Context, input CreateColumnTemplateInput) (*domain.ColumnTemplate, error) {
	if input.ColumnID == uuid.Nil || input.BoardID == uuid.Nil || input.ProjectID == uuid.Nil || input.UserID == uuid.Nil {
		return nil, domain.ErrInvalidInput
	}
	name, err := validateTemplateName(input.Name)
	if err != nil {
		return nil, err
	}
	description, err := validateTemplateOptionalText(input.Description, maxTemplateDescLen)
	if err != nil {
		return nil, err
	}
	comment, err := validateTemplateOptionalText(input.Comment, maxTemplateCommentLen)
	if err != nil {
		return nil, err
	}

	column, err := uc.repo.GetColumnByID(ctx, input.ColumnID, input.BoardID, input.ProjectID, input.UserID)
	if err != nil {
		return nil, err
	}

	structure := buildColumnTemplateStructure(column)
	if uc.taskRepo != nil {
		tasks, err := uc.taskRepo.ListTasksByBoard(ctx, input.BoardID, input.ProjectID, input.UserID)
		if err != nil {
			return nil, err
		}
		columnTasks := make([]*domain.Task, 0)
		for _, task := range tasks {
			if task == nil || task.ColumnID == nil || *task.ColumnID != column.ID {
				continue
			}
			columnTasks = append(columnTasks, task)
		}
		structure = buildColumnTemplateStructureWithTasks(column, columnTasks)
	}
	if structure, err = uc.enrichColumnTemplateStructure(ctx, input.ProjectID, input.BoardID, input.UserID, structure); err != nil {
		return nil, err
	}
	template := &domain.ColumnTemplate{
		ID:          uuid.New(),
		AuthorID:    input.UserID,
		Name:        name,
		WhoCanUse:   input.WhoCanUse,
		Description: description,
		Comment:     comment,
		Structure:   structure,
	}

	if err := uc.repo.CreateColumnTemplate(ctx, template); err != nil {
		return nil, err
	}
	return template, nil
}

func (uc *ColumnUseCase) ListTemplates(ctx context.Context, userID uuid.UUID) ([]*domain.ColumnTemplate, error) {
	if userID == uuid.Nil {
		return nil, domain.ErrInvalidInput
	}
	return uc.repo.ListColumnTemplates(ctx, userID)
}

func (uc *ColumnUseCase) GetTemplate(ctx context.Context, id uuid.UUID, userID uuid.UUID) (*domain.ColumnTemplate, error) {
	if id == uuid.Nil || userID == uuid.Nil {
		return nil, domain.ErrInvalidInput
	}
	return uc.repo.GetColumnTemplateByID(ctx, id, userID)
}

func (uc *ColumnUseCase) DeleteTemplate(ctx context.Context, id uuid.UUID, userID uuid.UUID) error {
	if id == uuid.Nil || userID == uuid.Nil {
		return domain.ErrInvalidInput
	}
	return uc.repo.DeleteColumnTemplate(ctx, id, userID)
}

func (uc *ColumnUseCase) DuplicateColumn(ctx context.Context, input DuplicateColumnInput) (*domain.Column, error) {
	if input.ColumnID == uuid.Nil || input.ProjectID == uuid.Nil || input.BoardID == uuid.Nil || input.UserID == uuid.Nil {
		return nil, domain.ErrInvalidInput
	}
	column, err := uc.repo.GetColumnByID(ctx, input.ColumnID, input.BoardID, input.ProjectID, input.UserID)
	if err != nil {
		return nil, err
	}

	copyTitle := buildColumnCopyTitle(column.Title, input.Title)
	return uc.CreateColumn(ctx, CreateColumnInput{
		ProjectID:       input.ProjectID,
		BoardID:         input.BoardID,
		UserID:          input.UserID,
		Title:           &copyTitle,
		Comment:         column.Comment,
		Color:           column.Color,
		Status:          column.Status,
		VisibleForRoles: &column.VisibleForRoles,
		GroupKey:        input.GroupKey,
	})
}

func buildColumnTemplateStructure(column *domain.Column) map[string]interface{} {
	if column == nil {
		return nil
	}
	structure := map[string]interface{}{
		"title": column.Title,
		"color": column.Color,
	}
	if column.Comment != nil {
		structure["comment"] = *column.Comment
	}
	if column.Status != nil {
		structure["status"] = column.Status
	}
	if len(column.VisibleForRoles) > 0 {
		structure["visible_for_roles"] = column.VisibleForRoles
	}
	structure[templateGroupKey] = extractTemplateColumnGroupKey(column)
	return structure
}

func buildColumnCopyTitle(original string, override *string) string {
	if override != nil && strings.TrimSpace(*override) != "" {
		return *override
	}
	trimmed := strings.TrimSpace(original)
	if trimmed == "" {
		return "Copy"
	}
	if maxTitleLen > 8 {
		runes := []rune(trimmed)
		if len(runes) > maxTitleLen-8 {
			trimmed = string(runes[:maxTitleLen-8])
		}
	}
	return fmt.Sprintf("%s (copy)", trimmed)
}

func coerceRoleList(raw []interface{}) []string {
	roles := make([]string, 0, len(raw))
	for _, item := range raw {
		if str, ok := item.(string); ok {
			roles = append(roles, str)
		}
	}
	return roles
}
