package app

import (
	"compress/gzip"
	"context"
	"io"
	"os"
	"strings"
	"time"

	"github.com/google/uuid"
	"project-service-main/internal/domain"
	"project-service-main/internal/ports"
)

const defaultBoardType = "kanban"

type BoardUseCase struct {
	repo         ports.BoardRepository
	columnRepo   ports.ColumnRepository
	taskRepo     ports.TaskRepository
	storage      ports.FileStorage
	featureStore ports.ProjectFeatureStore
}

type CreateBoardInput struct {
	ProjectID     uuid.UUID
	UserID        uuid.UUID
	Title         string
	Comment       *string
	Status        map[string]interface{}
	ParentID      *uuid.UUID
	BoardStyle    map[string]interface{}
	PersonalStyle map[string]interface{}
	TemplateID    *uuid.UUID
	BoardType     *string
}

type UpdateBoardInput struct {
	ID            uuid.UUID
	ProjectID     uuid.UUID
	UserID        uuid.UUID
	Title         *string
	Comment       *string
	Status        *map[string]interface{}
	ParentID      *uuid.UUID
	BoardStyle    *map[string]interface{}
	PersonalStyle *map[string]interface{}
	BoardType     *string
}

type ReorderBoardsInput struct {
	ProjectID uuid.UUID
	UserID    uuid.UUID
	BoardIDs  []uuid.UUID
}

type CreateBoardTemplateInput struct {
	BoardID     uuid.UUID
	ProjectID   uuid.UUID
	UserID      uuid.UUID
	Name        string
	Description *string
	Comment     *string
	WhoCanUse   []uuid.UUID
}

type RecommendBoardTemplatesInput struct {
	ProjectID     uuid.UUID
	UserID        uuid.UUID
	Title         *string
	Comment       *string
	Status        map[string]interface{}
	BoardStyle    map[string]interface{}
	PersonalStyle map[string]interface{}
	BoardType     *string
	Limit         int
}

type CreateBoardFromTemplateInput struct {
	ProjectID     uuid.UUID
	UserID        uuid.UUID
	TemplateID    uuid.UUID
	Title         *string
	Comment       *string
	Status        *map[string]interface{}
	ParentID      *uuid.UUID
	BoardStyle    *map[string]interface{}
	PersonalStyle *map[string]interface{}
	BoardType     *string
}

type BoardFileUploadInput struct {
	BoardID   uuid.UUID
	ProjectID uuid.UUID
	UserID    uuid.UUID
	TempPath  string
	FileName  string
	Size      int64
	Sniff     []byte
}

func NewBoardUseCase(repo ports.BoardRepository, storage ports.FileStorage) *BoardUseCase {
	return &BoardUseCase{repo: repo, storage: storage}
}

func (uc *BoardUseCase) SetFeatureStore(store ports.ProjectFeatureStore) {
	if uc == nil {
		return
	}
	uc.featureStore = store
}

func (uc *BoardUseCase) SetColumnRepository(repo ports.ColumnRepository) {
	if uc == nil {
		return
	}
	uc.columnRepo = repo
}

func (uc *BoardUseCase) SetTaskRepository(repo ports.TaskRepository) {
	if uc == nil {
		return
	}
	uc.taskRepo = repo
}

func (uc *BoardUseCase) CreateBoard(ctx context.Context, input CreateBoardInput) (*domain.Board, error) {
	if input.ProjectID == uuid.Nil || input.UserID == uuid.Nil {
		return nil, domain.ErrInvalidInput
	}

	var (
		template          *domain.BoardTemplate
		nestedColumnSpecs []templateColumnSpec
	)
	if input.TemplateID != nil {
		var err error
		template, err = uc.repo.GetTemplateByID(ctx, *input.TemplateID, input.UserID)
		if err != nil {
			return nil, err
		}
		nestedColumnSpecs, err = parseTemplateColumnSpecs(template.Structure[templateColumnsKey])
		if err != nil {
			return nil, err
		}
	}

	title := strings.TrimSpace(input.Title)
	if title == "" && template != nil {
		if val, ok := template.Structure["title"].(string); ok {
			title = val
		}
	}
	validTitle, err := validateRequiredText(title, maxTitleLen)
	if err != nil {
		return nil, err
	}

	comment := input.Comment
	if comment == nil && template != nil {
		if val, ok := template.Structure["comment"].(string); ok {
			comment = &val
		}
	}
	validComment, err := validateOptionalText(comment, maxCommentLen)
	if err != nil {
		return nil, err
	}

	boardStyle := input.BoardStyle
	if boardStyle == nil && template != nil {
		if val, ok := template.Structure["board_style"].(map[string]interface{}); ok {
			boardStyle = val
		}
	}
	validBoardStyle, err := validateBoardStyle(boardStyle)
	if err != nil {
		return nil, err
	}

	personalStyle := input.PersonalStyle
	if personalStyle == nil && template != nil {
		if val, ok := template.Structure["personal_style"].(map[string]interface{}); ok {
			personalStyle = val
		}
	}
	validPersonalStyle, err := validateBoardStyle(personalStyle)
	if err != nil {
		return nil, err
	}

	status := input.Status
	if status == nil && template != nil {
		if val, ok := template.Structure["status"].(map[string]interface{}); ok {
			status = val
		}
	}
	if status != nil {
		status = copyStatusWithoutOrder(status)
	}
	status, err = validateStatus(status)
	if err != nil {
		return nil, err
	}

	boardType := defaultBoardType
	if input.BoardType != nil {
		boardType, err = validateBoardType(*input.BoardType)
		if err != nil {
			return nil, err
		}
	} else if template != nil {
		if val, ok := template.Structure["board_type"].(string); ok && strings.TrimSpace(val) != "" {
			boardType = strings.TrimSpace(val)
		}
	}
	status = ensureStatusKey(status, "type", boardType)

	var parentID *uuid.UUID
	if input.ParentID != nil {
		parentID = input.ParentID
	} else if template != nil {
		if val, ok := template.Structure["parent_id"].(string); ok {
			if parsed, err := uuid.Parse(val); err == nil {
				parentID = &parsed
			}
		}
	}

	board := &domain.Board{
		ID:            uuid.New(),
		ProjectID:     input.ProjectID,
		UserID:        input.UserID,
		TemplateID:    input.TemplateID,
		Title:         validTitle,
		Comment:       validComment,
		Status:        status,
		ParentID:      parentID,
		BoardStyle:    validBoardStyle,
		PersonalStyle: validPersonalStyle,
		IsDeleted:     false,
	}

	if err := uc.repo.CreateBoard(ctx, board); err != nil {
		return nil, err
	}
	if _, err := createTemplateColumns(ctx, uc.columnRepo, uc.taskRepo, input.ProjectID, board.ID, input.UserID, nestedColumnSpecs); err != nil {
		return nil, err
	}
	syncProjectFeatures(ctx, uc.featureStore, input.ProjectID)

	return board, nil
}

func (uc *BoardUseCase) CreateBoardFromTemplate(ctx context.Context, input CreateBoardFromTemplateInput) (*domain.Board, error) {
	if input.TemplateID == uuid.Nil {
		return nil, domain.ErrInvalidInput
	}
	return uc.CreateBoard(ctx, CreateBoardInput{
		ProjectID:     input.ProjectID,
		UserID:        input.UserID,
		Title:         optionalString(input.Title),
		Comment:       input.Comment,
		Status:        derefStatus(input.Status),
		ParentID:      input.ParentID,
		BoardStyle:    derefStyle(input.BoardStyle),
		PersonalStyle: derefStyle(input.PersonalStyle),
		TemplateID:    &input.TemplateID,
		BoardType:     input.BoardType,
	})
}

func (uc *BoardUseCase) UpdateBoard(ctx context.Context, input UpdateBoardInput) (*domain.Board, error) {
	if input.ID == uuid.Nil || input.ProjectID == uuid.Nil || input.UserID == uuid.Nil {
		return nil, domain.ErrInvalidInput
	}
	if input.Title == nil && input.Comment == nil && input.Status == nil && input.ParentID == nil &&
		input.BoardStyle == nil && input.PersonalStyle == nil && input.BoardType == nil {
		return nil, domain.ErrInvalidInput
	}

	var title *string
	if input.Title != nil {
		validTitle, err := validateRequiredText(*input.Title, maxTitleLen)
		if err != nil {
			return nil, err
		}
		title = &validTitle
	}

	comment, err := validateOptionalText(input.Comment, maxCommentLen)
	if err != nil {
		return nil, err
	}

	var boardStyle *map[string]interface{}
	if input.BoardStyle != nil {
		valid, err := validateBoardStyle(*input.BoardStyle)
		if err != nil {
			return nil, err
		}
		boardStyle = &valid
	}

	var personalStyle *map[string]interface{}
	if input.PersonalStyle != nil {
		valid, err := validateBoardStyle(*input.PersonalStyle)
		if err != nil {
			return nil, err
		}
		personalStyle = &valid
	}

	var status *map[string]interface{}
	if input.Status != nil {
		valid, err := validateStatus(*input.Status)
		if err != nil {
			return nil, err
		}
		status = &valid
	}
	if input.BoardType != nil {
		boardType, err := validateBoardType(*input.BoardType)
		if err != nil {
			return nil, err
		}
		if status == nil {
			status = &map[string]interface{}{}
		}
		(*status)["type"] = boardType
	}

	update := &domain.BoardUpdate{
		ID:            input.ID,
		ProjectID:     input.ProjectID,
		UserID:        input.UserID,
		Title:         title,
		Comment:       comment,
		Status:        status,
		ParentID:      input.ParentID,
		BoardStyle:    boardStyle,
		PersonalStyle: personalStyle,
	}

	if err := uc.repo.UpdateBoard(ctx, update); err != nil {
		return nil, err
	}
	syncProjectFeatures(ctx, uc.featureStore, input.ProjectID)

	return uc.GetBoard(ctx, input.ID, input.ProjectID, input.UserID)
}

func (uc *BoardUseCase) DeleteBoard(ctx context.Context, id uuid.UUID, projectID uuid.UUID, userID uuid.UUID) error {
	if id == uuid.Nil || projectID == uuid.Nil || userID == uuid.Nil {
		return domain.ErrInvalidInput
	}
	if err := uc.repo.DeleteBoard(ctx, id, projectID, userID); err != nil {
		return err
	}
	syncProjectFeatures(ctx, uc.featureStore, projectID)
	return nil
}

func (uc *BoardUseCase) GetBoard(ctx context.Context, id uuid.UUID, projectID uuid.UUID, userID uuid.UUID) (*domain.Board, error) {
	if id == uuid.Nil || projectID == uuid.Nil || userID == uuid.Nil {
		return nil, domain.ErrInvalidInput
	}
	board, err := uc.repo.GetBoardByID(ctx, id, projectID, userID)
	if err != nil {
		return nil, err
	}
	files, err := uc.repo.ListBoardFiles(ctx, id, userID)
	if err != nil {
		return nil, err
	}
	board.Files = files
	return board, nil
}

func (uc *BoardUseCase) ListBoards(ctx context.Context, projectID uuid.UUID, userID uuid.UUID) ([]*domain.Board, error) {
	if projectID == uuid.Nil || userID == uuid.Nil {
		return nil, domain.ErrInvalidInput
	}
	return uc.repo.ListBoardsByProject(ctx, projectID, userID)
}

func (uc *BoardUseCase) ReorderBoards(ctx context.Context, input ReorderBoardsInput) error {
	if input.ProjectID == uuid.Nil || input.UserID == uuid.Nil {
		return domain.ErrInvalidInput
	}
	if len(input.BoardIDs) == 0 {
		return domain.ErrInvalidInput
	}
	seen := make(map[uuid.UUID]struct{}, len(input.BoardIDs))
	for _, id := range input.BoardIDs {
		if id == uuid.Nil {
			return domain.ErrInvalidInput
		}
		if _, exists := seen[id]; exists {
			return domain.ErrInvalidInput
		}
		seen[id] = struct{}{}
	}
	return uc.repo.ReorderBoards(ctx, input.ProjectID, input.UserID, input.BoardIDs)
}

func (uc *BoardUseCase) CreateTemplateFromBoard(ctx context.Context, input CreateBoardTemplateInput) (*domain.BoardTemplate, error) {
	if input.BoardID == uuid.Nil || input.ProjectID == uuid.Nil || input.UserID == uuid.Nil {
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

	board, err := uc.repo.GetBoardByID(ctx, input.BoardID, input.ProjectID, input.UserID)
	if err != nil {
		return nil, err
	}

	structure := buildTemplateStructure(board)
	if uc.columnRepo != nil {
		columns, tasksByColumn, err := collectBoardTemplateChildren(ctx, uc.columnRepo, uc.taskRepo, input.ProjectID, input.BoardID, input.UserID)
		if err != nil {
			return nil, err
		}
		structure = buildBoardTemplateStructureWithColumns(board, columns, tasksByColumn)
	}
	if structure, err = uc.enrichTemplateStructureWithProjectSignals(ctx, input.ProjectID, structure); err != nil {
		return nil, err
	}
	template := &domain.BoardTemplate{
		ID:          uuid.New(),
		AuthorID:    input.UserID,
		Name:        name,
		WhoCanUse:   input.WhoCanUse,
		Description: description,
		Comment:     comment,
		Structure:   structure,
	}

	if err := uc.repo.CreateTemplate(ctx, template); err != nil {
		return nil, err
	}
	return template, nil
}

func (uc *BoardUseCase) ListTemplates(ctx context.Context, userID uuid.UUID) ([]*domain.BoardTemplate, error) {
	if userID == uuid.Nil {
		return nil, domain.ErrInvalidInput
	}
	return uc.repo.ListTemplates(ctx, userID)
}

func (uc *BoardUseCase) GetTemplate(ctx context.Context, id uuid.UUID, userID uuid.UUID) (*domain.BoardTemplate, error) {
	if id == uuid.Nil || userID == uuid.Nil {
		return nil, domain.ErrInvalidInput
	}
	return uc.repo.GetTemplateByID(ctx, id, userID)
}

func (uc *BoardUseCase) DeleteTemplate(ctx context.Context, id uuid.UUID, userID uuid.UUID) error {
	if id == uuid.Nil || userID == uuid.Nil {
		return domain.ErrInvalidInput
	}
	return uc.repo.DeleteTemplate(ctx, id, userID)
}

func (uc *BoardUseCase) UploadBoardFile(ctx context.Context, input BoardFileUploadInput) (*domain.BoardFile, error) {
	if input.BoardID == uuid.Nil || input.ProjectID == uuid.Nil || input.UserID == uuid.Nil || input.TempPath == "" || input.Size <= 0 {
		return nil, domain.ErrInvalidInput
	}
	if uc.storage == nil {
		return nil, domain.ErrInternal
	}

	if _, err := uc.repo.GetBoardByID(ctx, input.BoardID, input.ProjectID, input.UserID); err != nil {
		return nil, err
	}

	count, err := uc.repo.CountBoardFiles(ctx, input.BoardID, input.UserID)
	if err != nil {
		return nil, err
	}
	if count >= MaxFilesPerBoard {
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

	fileURL, err := uc.storage.SaveCompressed(ctx, input.BoardID, fileID, fileReader)
	if err != nil {
		return nil, err
	}

	record := &domain.BoardFile{
		ID:                fileID,
		BoardID:           input.BoardID,
		FileURL:           fileURL,
		FileType:          fileType,
		NeedsBlur:         false,
		ModerationPending: moderationHash != nil,
		ModerationHash:    moderationHash,
		UploadedAt:        time.Now().UTC(),
	}

	if err := uc.repo.AddBoardFile(ctx, record, input.UserID); err != nil {
		_ = uc.storage.Delete(ctx, fileURL)
		return nil, err
	}
	return record, nil
}

func (uc *BoardUseCase) ListBoardFiles(ctx context.Context, boardID uuid.UUID, userID uuid.UUID) ([]*domain.BoardFile, error) {
	if boardID == uuid.Nil || userID == uuid.Nil {
		return nil, domain.ErrInvalidInput
	}
	return uc.repo.ListBoardFiles(ctx, boardID, userID)
}

func (uc *BoardUseCase) OpenBoardFile(ctx context.Context, fileID uuid.UUID, userID uuid.UUID) (*domain.BoardFile, io.ReadCloser, error) {
	if fileID == uuid.Nil || userID == uuid.Nil {
		return nil, nil, domain.ErrInvalidInput
	}
	if uc.storage == nil {
		return nil, nil, domain.ErrInternal
	}

	file, err := uc.repo.GetBoardFileByID(ctx, fileID, userID)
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

func (uc *BoardUseCase) DeleteBoardFile(ctx context.Context, fileID uuid.UUID, userID uuid.UUID) error {
	if fileID == uuid.Nil || userID == uuid.Nil {
		return domain.ErrInvalidInput
	}
	if uc.storage == nil {
		return domain.ErrInternal
	}

	file, err := uc.repo.GetBoardFileByID(ctx, fileID, userID)
	if err != nil {
		return err
	}
	if err := uc.repo.DeleteBoardFile(ctx, fileID, userID); err != nil {
		return err
	}
	if err := uc.storage.Delete(ctx, file.FileURL); err != nil {
		return err
	}
	return nil
}

func buildTemplateStructure(board *domain.Board) map[string]interface{} {
	if board == nil {
		return nil
	}
	status := copyStatusWithoutOrder(board.Status)
	structure := map[string]interface{}{
		"title":          board.Title,
		"board_style":    board.BoardStyle,
		"personal_style": board.PersonalStyle,
		"status":         status,
	}
	if board.Comment != nil {
		structure["comment"] = *board.Comment
	}
	if board.ParentID != nil {
		structure["parent_id"] = board.ParentID.String()
	}
	if t, ok := status["type"].(string); ok {
		structure["board_type"] = t
	}
	return structure
}

func copyStatusWithoutOrder(status map[string]interface{}) map[string]interface{} {
	if status == nil {
		return nil
	}
	copied := make(map[string]interface{}, len(status))
	for k, v := range status {
		if k == "order" {
			continue
		}
		copied[k] = v
	}
	return copied
}

func ensureStatusKey(status map[string]interface{}, key string, value string) map[string]interface{} {
	if status == nil {
		status = make(map[string]interface{})
	}
	status[key] = value
	return status
}

func optionalString(value *string) string {
	if value == nil {
		return ""
	}
	return *value
}

func derefStatus(value *map[string]interface{}) map[string]interface{} {
	if value == nil {
		return nil
	}
	return *value
}

func derefStyle(value *map[string]interface{}) map[string]interface{} {
	if value == nil {
		return nil
	}
	return *value
}
