package app

import (
	"context"
	"testing"

	"github.com/google/uuid"
	"project-service-main/internal/domain"
)

type boardTemplateRecommendationRepoMock struct {
	board           *domain.Board
	templates       []*domain.BoardTemplate
	createdTemplate *domain.BoardTemplate
}

func (m *boardTemplateRecommendationRepoMock) CreateBoard(context.Context, *domain.Board) error {
	return nil
}

func (m *boardTemplateRecommendationRepoMock) UpdateBoard(context.Context, *domain.BoardUpdate) error {
	return nil
}

func (m *boardTemplateRecommendationRepoMock) DeleteBoard(context.Context, uuid.UUID, uuid.UUID, uuid.UUID) error {
	return nil
}

func (m *boardTemplateRecommendationRepoMock) GetBoardByID(context.Context, uuid.UUID, uuid.UUID, uuid.UUID) (*domain.Board, error) {
	return m.board, nil
}

func (m *boardTemplateRecommendationRepoMock) ListBoardsByProject(context.Context, uuid.UUID, uuid.UUID) ([]*domain.Board, error) {
	return nil, nil
}

func (m *boardTemplateRecommendationRepoMock) ReorderBoards(context.Context, uuid.UUID, uuid.UUID, []uuid.UUID) error {
	return nil
}

func (m *boardTemplateRecommendationRepoMock) AddBoardFile(context.Context, *domain.BoardFile, uuid.UUID) error {
	return nil
}

func (m *boardTemplateRecommendationRepoMock) GetBoardFileByID(context.Context, uuid.UUID, uuid.UUID) (*domain.BoardFile, error) {
	return nil, nil
}

func (m *boardTemplateRecommendationRepoMock) ListBoardFiles(context.Context, uuid.UUID, uuid.UUID) ([]*domain.BoardFile, error) {
	return nil, nil
}

func (m *boardTemplateRecommendationRepoMock) CountBoardFiles(context.Context, uuid.UUID, uuid.UUID) (int, error) {
	return 0, nil
}

func (m *boardTemplateRecommendationRepoMock) DeleteBoardFile(context.Context, uuid.UUID, uuid.UUID) error {
	return nil
}

func (m *boardTemplateRecommendationRepoMock) CreateTemplate(_ context.Context, template *domain.BoardTemplate) error {
	m.createdTemplate = template
	return nil
}

func (m *boardTemplateRecommendationRepoMock) GetTemplateByID(context.Context, uuid.UUID, uuid.UUID) (*domain.BoardTemplate, error) {
	return nil, nil
}

func (m *boardTemplateRecommendationRepoMock) ListTemplates(context.Context, uuid.UUID) ([]*domain.BoardTemplate, error) {
	return m.templates, nil
}

func (m *boardTemplateRecommendationRepoMock) DeleteTemplate(context.Context, uuid.UUID, uuid.UUID) error {
	return nil
}

type columnTemplateRecommendationRepoMock struct {
	column          *domain.Column
	templates       []*domain.ColumnTemplate
	createdTemplate *domain.ColumnTemplate
}

func (m *columnTemplateRecommendationRepoMock) CreateColumn(context.Context, *domain.Column, uuid.UUID, uuid.UUID, string) error {
	return nil
}

func (m *columnTemplateRecommendationRepoMock) UpdateColumn(context.Context, *domain.ColumnUpdate) error {
	return nil
}

func (m *columnTemplateRecommendationRepoMock) DeleteColumn(context.Context, uuid.UUID, uuid.UUID, uuid.UUID, uuid.UUID) error {
	return nil
}

func (m *columnTemplateRecommendationRepoMock) GetColumnByID(context.Context, uuid.UUID, uuid.UUID, uuid.UUID, uuid.UUID) (*domain.Column, error) {
	return m.column, nil
}

func (m *columnTemplateRecommendationRepoMock) ListColumnsByBoard(context.Context, uuid.UUID, uuid.UUID, uuid.UUID, string) ([]*domain.Column, error) {
	return nil, nil
}

func (m *columnTemplateRecommendationRepoMock) ReorderColumns(context.Context, uuid.UUID, uuid.UUID, uuid.UUID, string, []uuid.UUID) error {
	return nil
}

func (m *columnTemplateRecommendationRepoMock) CreateColumnTemplate(_ context.Context, template *domain.ColumnTemplate) error {
	m.createdTemplate = template
	return nil
}

func (m *columnTemplateRecommendationRepoMock) GetColumnTemplateByID(context.Context, uuid.UUID, uuid.UUID) (*domain.ColumnTemplate, error) {
	return nil, nil
}

func (m *columnTemplateRecommendationRepoMock) ListColumnTemplates(context.Context, uuid.UUID) ([]*domain.ColumnTemplate, error) {
	return m.templates, nil
}

func (m *columnTemplateRecommendationRepoMock) DeleteColumnTemplate(context.Context, uuid.UUID, uuid.UUID) error {
	return nil
}

func TestBoardUseCaseCreateTemplateFromBoardIncludesProjectSignals(t *testing.T) {
	t.Parallel()

	projectID := uuid.New()
	userID := uuid.New()
	repo := &boardTemplateRecommendationRepoMock{
		board: &domain.Board{
			ID:        uuid.New(),
			ProjectID: projectID,
			UserID:    userID,
			Title:     "Warehouse board",
			Status:    map[string]interface{}{"type": "kanban"},
		},
	}
	featureStore := &projectFeatureStoreMock{
		features: map[string]interface{}{
			domain.ProjectFeatureArchitectureLayers: []string{"dwh", "analytics"},
		},
	}
	uc := NewBoardUseCase(repo, nil)
	uc.SetFeatureStore(featureStore)

	template, err := uc.CreateTemplateFromBoard(context.Background(), CreateBoardTemplateInput{
		BoardID:   repo.board.ID,
		ProjectID: projectID,
		UserID:    userID,
		Name:      "Board template",
	})
	if err != nil {
		t.Fatalf("expected.error=nil actual.error=%v", err)
	}
	if template == nil || repo.createdTemplate == nil {
		t.Fatalf("expected.createdTemplate to be captured")
	}

	layers := extractStringListSignal(repo.createdTemplate.Structure[templateProjectArchitectureLayersKey])
	if len(layers) != 2 || layers[0] != "analytics" || layers[1] != "dwh" {
		t.Fatalf("expected.projectLayers=[analytics dwh] actual=%v", layers)
	}
}

func TestBoardUseCaseListRecommendedTemplatesRanksByBoardAndProjectContext(t *testing.T) {
	t.Parallel()

	projectID := uuid.New()
	userID := uuid.New()
	repo := &boardTemplateRecommendationRepoMock{
		board: &domain.Board{
			ID:            uuid.New(),
			ProjectID:     projectID,
			UserID:        userID,
			Title:         "Warehouse board",
			Comment:       ptrString("ETL tasks"),
			Status:        map[string]interface{}{"type": "kanban", "workflow": "scrum"},
			BoardStyle:    map[string]interface{}{"density": "compact"},
			PersonalStyle: map[string]interface{}{"highlight": "owner"},
		},
		templates: []*domain.BoardTemplate{
			{
				ID:   uuid.New(),
				Name: "DWH board template",
				Structure: map[string]interface{}{
					"board_type":                         "kanban",
					"status":                             map[string]interface{}{"workflow": "scrum"},
					"board_style":                        map[string]interface{}{"density": "wide"},
					"personal_style":                     map[string]interface{}{"highlight": "team"},
					templateProjectArchitectureLayersKey: []string{"dwh"},
				},
			},
			{
				ID:   uuid.New(),
				Name: "Roadmap template",
				Structure: map[string]interface{}{
					"board_type": "timeline",
					"status":     map[string]interface{}{"roadmap": true},
				},
			},
		},
	}
	featureStore := &projectFeatureStoreMock{
		features: map[string]interface{}{
			domain.ProjectFeatureArchitectureLayers: []string{"dwh", "analytics"},
		},
	}
	uc := NewBoardUseCase(repo, nil)
	uc.SetFeatureStore(featureStore)

	recommended, err := uc.ListRecommendedTemplates(context.Background(), projectID, repo.board.ID, userID, 0)
	if err != nil {
		t.Fatalf("expected.error=nil actual.error=%v", err)
	}
	if len(recommended) != 2 {
		t.Fatalf("expected.count=2 actual=%d", len(recommended))
	}
	if recommended[0].Template == nil || recommended[0].Template.Name != "DWH board template" {
		t.Fatalf("expected.first=DWH board template actual=%+v", recommended[0].Template)
	}
	if recommended[0].Score <= recommended[1].Score {
		t.Fatalf("expected.first.score>%d actual.first=%d", recommended[1].Score, recommended[0].Score)
	}
	if len(recommended[0].MatchedProjectSignals) == 0 || recommended[0].MatchedProjectSignals[0] != "dwh" {
		t.Fatalf("expected.matchedProjectSignals to contain dwh actual=%v", recommended[0].MatchedProjectSignals)
	}
}

func TestBoardUseCaseListRecommendedTemplatesFromDraftDoesNotRequireExistingBoard(t *testing.T) {
	t.Parallel()

	projectID := uuid.New()
	userID := uuid.New()
	title := "Warehouse board"
	comment := "ETL tasks"
	boardType := "kanban"
	repo := &boardTemplateRecommendationRepoMock{
		templates: []*domain.BoardTemplate{
			{
				ID:   uuid.New(),
				Name: "DWH board template",
				Structure: map[string]interface{}{
					"board_type":                         "kanban",
					"status":                             map[string]interface{}{"workflow": "scrum"},
					"board_style":                        map[string]interface{}{"density": "wide"},
					"personal_style":                     map[string]interface{}{"highlight": "team"},
					templateProjectArchitectureLayersKey: []string{"dwh"},
				},
			},
			{
				ID:   uuid.New(),
				Name: "Roadmap template",
				Structure: map[string]interface{}{
					"board_type": "timeline",
					"status":     map[string]interface{}{"roadmap": true},
				},
			},
		},
	}
	featureStore := &projectFeatureStoreMock{
		features: map[string]interface{}{
			domain.ProjectFeatureArchitectureLayers: []string{"dwh", "analytics"},
		},
	}
	uc := NewBoardUseCase(repo, nil)
	uc.SetFeatureStore(featureStore)

	recommended, err := uc.ListRecommendedTemplatesFromDraft(context.Background(), RecommendBoardTemplatesInput{
		ProjectID:     projectID,
		UserID:        userID,
		Title:         &title,
		Comment:       &comment,
		Status:        map[string]interface{}{"workflow": "scrum"},
		BoardStyle:    map[string]interface{}{"density": "compact"},
		PersonalStyle: map[string]interface{}{"highlight": "owner"},
		BoardType:     &boardType,
	})
	if err != nil {
		t.Fatalf("expected.error=nil actual.error=%v", err)
	}
	if len(recommended) != 2 {
		t.Fatalf("expected.count=2 actual=%d", len(recommended))
	}
	if recommended[0].Template == nil || recommended[0].Template.Name != "DWH board template" {
		t.Fatalf("expected.first=DWH board template actual=%+v", recommended[0].Template)
	}
	if recommended[0].Score <= recommended[1].Score {
		t.Fatalf("expected.first.score>%d actual.first=%d", recommended[1].Score, recommended[0].Score)
	}
}

func TestColumnUseCaseCreateTemplateFromColumnIncludesBoardTypeAndProjectSignals(t *testing.T) {
	t.Parallel()

	projectID := uuid.New()
	boardID := uuid.New()
	userID := uuid.New()
	columnRepo := &columnTemplateRecommendationRepoMock{
		column: &domain.Column{
			ID:              uuid.New(),
			BoardID:         boardID,
			Title:           "In progress",
			Color:           map[string]interface{}{"background": "#fff"},
			Status:          map[string]interface{}{"stage": "wip"},
			VisibleForRoles: []string{"dev"},
		},
	}
	boardRepo := &boardTemplateRecommendationRepoMock{
		board: &domain.Board{
			ID:        boardID,
			ProjectID: projectID,
			UserID:    userID,
			Title:     "Warehouse board",
			Status:    map[string]interface{}{"type": "kanban"},
		},
	}
	featureStore := &projectFeatureStoreMock{
		features: map[string]interface{}{
			domain.ProjectFeatureArchitectureLayers: []string{"dwh"},
		},
	}
	uc := NewColumnUseCase(columnRepo)
	uc.SetBoardRepository(boardRepo)
	uc.SetFeatureStore(featureStore)

	template, err := uc.CreateTemplateFromColumn(context.Background(), CreateColumnTemplateInput{
		ColumnID:  columnRepo.column.ID,
		BoardID:   boardID,
		ProjectID: projectID,
		UserID:    userID,
		Name:      "Column template",
	})
	if err != nil {
		t.Fatalf("expected.error=nil actual.error=%v", err)
	}
	if template == nil || columnRepo.createdTemplate == nil {
		t.Fatalf("expected.createdTemplate to be captured")
	}
	if boardType, ok := columnRepo.createdTemplate.Structure[templateBoardTypeKey].(string); !ok || boardType != "kanban" {
		t.Fatalf("expected.boardType=kanban actual=%v", columnRepo.createdTemplate.Structure[templateBoardTypeKey])
	}
	layers := extractStringListSignal(columnRepo.createdTemplate.Structure[templateProjectArchitectureLayersKey])
	if len(layers) != 1 || layers[0] != "dwh" {
		t.Fatalf("expected.projectLayers=[dwh] actual=%v", layers)
	}
}

func TestColumnUseCaseListRecommendedTemplatesRanksByColumnAndBoardContext(t *testing.T) {
	t.Parallel()

	projectID := uuid.New()
	boardID := uuid.New()
	userID := uuid.New()
	columnRepo := &columnTemplateRecommendationRepoMock{
		column: &domain.Column{
			ID:              uuid.New(),
			BoardID:         boardID,
			Title:           "In progress",
			Comment:         ptrString("ETL in execution"),
			Color:           map[string]interface{}{"background": "#fff", "badge": "info"},
			Status:          map[string]interface{}{"stage": "wip", "limit": 5},
			VisibleForRoles: []string{"dev", "qa"},
		},
		templates: []*domain.ColumnTemplate{
			{
				ID:   uuid.New(),
				Name: "DWH execution column",
				Structure: map[string]interface{}{
					templateBoardTypeKey:                 "kanban",
					"status":                             map[string]interface{}{"stage": "wip"},
					"color":                              map[string]interface{}{"background": "#eee"},
					"visible_for_roles":                  []string{"dev"},
					templateProjectArchitectureLayersKey: []string{"dwh"},
				},
			},
			{
				ID:   uuid.New(),
				Name: "Marketing review column",
				Structure: map[string]interface{}{
					templateBoardTypeKey: "timeline",
					"status":             map[string]interface{}{"approval": true},
					"visible_for_roles":  []string{"marketing"},
				},
			},
		},
	}
	boardRepo := &boardTemplateRecommendationRepoMock{
		board: &domain.Board{
			ID:        boardID,
			ProjectID: projectID,
			UserID:    userID,
			Title:     "Warehouse board",
			Status:    map[string]interface{}{"type": "kanban"},
		},
	}
	featureStore := &projectFeatureStoreMock{
		features: map[string]interface{}{
			domain.ProjectFeatureArchitectureLayers: []string{"dwh", "analytics"},
		},
	}
	uc := NewColumnUseCase(columnRepo)
	uc.SetBoardRepository(boardRepo)
	uc.SetFeatureStore(featureStore)

	recommended, err := uc.ListRecommendedTemplates(context.Background(), projectID, boardID, columnRepo.column.ID, userID, 0)
	if err != nil {
		t.Fatalf("expected.error=nil actual.error=%v", err)
	}
	if len(recommended) != 2 {
		t.Fatalf("expected.count=2 actual=%d", len(recommended))
	}
	if recommended[0].Template == nil || recommended[0].Template.Name != "DWH execution column" {
		t.Fatalf("expected.first=DWH execution column actual=%+v", recommended[0].Template)
	}
	if recommended[0].Score <= recommended[1].Score {
		t.Fatalf("expected.first.score>%d actual.first=%d", recommended[1].Score, recommended[0].Score)
	}
	if len(recommended[0].MatchedBoardTypes) == 0 || recommended[0].MatchedBoardTypes[0] != "kanban" {
		t.Fatalf("expected.matchedBoardTypes to contain kanban actual=%v", recommended[0].MatchedBoardTypes)
	}

}
func TestColumnUseCaseListRecommendedTemplatesFromDraftDoesNotRequireExistingColumn(t *testing.T) {
	t.Parallel()

	projectID := uuid.New()
	boardID := uuid.New()
	userID := uuid.New()
	title := "In progress"
	comment := "ETL in execution"
	columnRepo := &columnTemplateRecommendationRepoMock{
		templates: []*domain.ColumnTemplate{
			{
				ID:   uuid.New(),
				Name: "DWH execution column",
				Structure: map[string]interface{}{
					templateBoardTypeKey:                 "kanban",
					"status":                             map[string]interface{}{"stage": "wip"},
					"color":                              map[string]interface{}{"background": "#eee"},
					"visible_for_roles":                  []string{"dev"},
					templateProjectArchitectureLayersKey: []string{"dwh"},
				},
			},
			{
				ID:   uuid.New(),
				Name: "Marketing review column",
				Structure: map[string]interface{}{
					templateBoardTypeKey: "timeline",
					"status":             map[string]interface{}{"approval": true},
					"visible_for_roles":  []string{"marketing"},
				},
			},
		},
	}
	boardRepo := &boardTemplateRecommendationRepoMock{
		board: &domain.Board{
			ID:        boardID,
			ProjectID: projectID,
			UserID:    userID,
			Title:     "Warehouse board",
			Status:    map[string]interface{}{"type": "kanban"},
		},
	}
	featureStore := &projectFeatureStoreMock{
		features: map[string]interface{}{
			domain.ProjectFeatureArchitectureLayers: []string{"dwh", "analytics"},
		},
	}
	uc := NewColumnUseCase(columnRepo)
	uc.SetBoardRepository(boardRepo)
	uc.SetFeatureStore(featureStore)

	recommended, err := uc.ListRecommendedTemplatesFromDraft(context.Background(), RecommendColumnTemplatesInput{
		ProjectID:       projectID,
		BoardID:         boardID,
		UserID:          userID,
		Title:           &title,
		Comment:         &comment,
		Color:           map[string]interface{}{"background": "#fff", "badge": "info"},
		Status:          map[string]interface{}{"stage": "wip", "limit": 5},
		VisibleForRoles: []string{"dev", "qa"},
	})
	if err != nil {
		t.Fatalf("expected.error=nil actual.error=%v", err)
	}
	if len(recommended) != 2 {
		t.Fatalf("expected.count=2 actual=%d", len(recommended))
	}
	if recommended[0].Template == nil || recommended[0].Template.Name != "DWH execution column" {
		t.Fatalf("expected.first=DWH execution column actual=%+v", recommended[0].Template)
	}
	if recommended[0].Score <= recommended[1].Score {
		t.Fatalf("expected.first.score>%d actual.first=%d", recommended[1].Score, recommended[0].Score)
	}

}
