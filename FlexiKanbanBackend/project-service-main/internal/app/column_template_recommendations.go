package app

import (
	"context"
	"sort"
	"strings"

	"github.com/google/uuid"
	"project-service-main/internal/domain"
)

const maxRecommendedColumnTemplates = 100

type RecommendedColumnTemplate struct {
	Template              *domain.ColumnTemplate `json:"template"`
	Score                 int                    `json:"score"`
	MatchedBoardTypes     []string               `json:"matched_board_types,omitempty"`
	MatchedStatusKeys     []string               `json:"matched_status_keys,omitempty"`
	MatchedColorKeys      []string               `json:"matched_color_keys,omitempty"`
	MatchedVisibleRoles   []string               `json:"matched_visible_roles,omitempty"`
	MatchedProjectSignals []string               `json:"matched_project_signals,omitempty"`
}

type columnTemplateSignals struct {
	BoardTypes     []string
	StatusKeys     []string
	ColorKeys      []string
	VisibleRoles   []string
	ProjectSignals []string
	TextSignals    []string
}

func (uc *ColumnUseCase) ListRecommendedTemplates(ctx context.Context, projectID uuid.UUID, boardID uuid.UUID, columnID uuid.UUID, userID uuid.UUID, limit int) ([]*RecommendedColumnTemplate, error) {
	if projectID == uuid.Nil || boardID == uuid.Nil || columnID == uuid.Nil || userID == uuid.Nil {
		return nil, domain.ErrInvalidInput
	}
	if limit < 0 || limit > maxRecommendedColumnTemplates {
		return nil, domain.ErrInvalidInput
	}

	column, err := uc.repo.GetColumnByID(ctx, columnID, boardID, projectID, userID)
	if err != nil {
		return nil, err
	}

	projectSignals, err := loadProjectTemplateFeatureSignals(ctx, uc.featureStore, projectID)
	if err != nil {
		return nil, err
	}
	currentStructure, err := uc.enrichColumnTemplateStructure(ctx, projectID, boardID, userID, buildColumnTemplateStructure(column))
	if err != nil {
		return nil, err
	}
	currentSignals := collectColumnSignals(currentStructure, column.Title, column.Comment, projectSignals)

	return uc.rankRecommendedTemplates(ctx, userID, currentSignals, limit)
}

func (uc *ColumnUseCase) ListRecommendedTemplatesFromDraft(ctx context.Context, input RecommendColumnTemplatesInput) ([]*RecommendedColumnTemplate, error) {
	if input.ProjectID == uuid.Nil || input.BoardID == uuid.Nil || input.UserID == uuid.Nil {
		return nil, domain.ErrInvalidInput
	}
	if input.Limit < 0 || input.Limit > maxRecommendedColumnTemplates {
		return nil, domain.ErrInvalidInput
	}

	title, err := validateOptionalText(input.Title, maxTitleLen)
	if err != nil {
		return nil, err
	}
	comment, err := validateOptionalText(input.Comment, maxCommentLen)
	if err != nil {
		return nil, err
	}

	var color map[string]interface{}
	if input.Color != nil {
		color, err = validateColumnColor(input.Color)
		if err != nil {
			return nil, err
		}
	}

	status, err := validateColumnStatus(input.Status)
	if err != nil {
		return nil, err
	}
	visibleRoles, err := validateRoleList(input.VisibleForRoles)
	if err != nil {
		return nil, err
	}

	projectSignals, err := loadProjectTemplateFeatureSignals(ctx, uc.featureStore, input.ProjectID)
	if err != nil {
		return nil, err
	}

	titleText := ""
	if title != nil {
		titleText = *title
	}
	currentStructure, err := uc.enrichColumnTemplateStructure(ctx, input.ProjectID, input.BoardID, input.UserID, buildColumnTemplateStructure(&domain.Column{
		BoardID:         input.BoardID,
		Title:           titleText,
		Comment:         comment,
		Color:           color,
		Status:          status,
		VisibleForRoles: visibleRoles,
	}))
	if err != nil {
		return nil, err
	}
	currentSignals := collectColumnSignals(currentStructure, titleText, comment, projectSignals)

	return uc.rankRecommendedTemplates(ctx, input.UserID, currentSignals, input.Limit)
}

func (uc *ColumnUseCase) rankRecommendedTemplates(ctx context.Context, userID uuid.UUID, currentSignals columnTemplateSignals, limit int) ([]*RecommendedColumnTemplate, error) {
	templates, err := uc.repo.ListColumnTemplates(ctx, userID)
	if err != nil {
		return nil, err
	}

	recommended := make([]*RecommendedColumnTemplate, 0, len(templates))
	for _, template := range templates {
		templateSignals := collectColumnTemplateSignals(template)
		score, matchedBoardTypes, matchedStatusKeys, matchedColorKeys, matchedVisibleRoles, matchedProjectSignals := calculateColumnTemplateScore(currentSignals, templateSignals)
		recommended = append(recommended, &RecommendedColumnTemplate{
			Template:              template,
			Score:                 score,
			MatchedBoardTypes:     matchedBoardTypes,
			MatchedStatusKeys:     matchedStatusKeys,
			MatchedColorKeys:      matchedColorKeys,
			MatchedVisibleRoles:   matchedVisibleRoles,
			MatchedProjectSignals: matchedProjectSignals,
		})
	}

	sort.SliceStable(recommended, func(i, j int) bool {
		if recommended[i].Score != recommended[j].Score {
			return recommended[i].Score > recommended[j].Score
		}
		if recommended[i].Template == nil || recommended[j].Template == nil {
			return recommended[j].Template == nil
		}
		return strings.ToLower(recommended[i].Template.Name) < strings.ToLower(recommended[j].Template.Name)
	})

	if limit > 0 && len(recommended) > limit {
		recommended = recommended[:limit]
	}
	return recommended, nil
}

func (uc *ColumnUseCase) enrichColumnTemplateStructure(ctx context.Context, projectID uuid.UUID, boardID uuid.UUID, userID uuid.UUID, structure map[string]interface{}) (map[string]interface{}, error) {
	if structure == nil {
		structure = make(map[string]interface{})
	}
	if uc.boardRepo != nil {
		board, err := uc.boardRepo.GetBoardByID(ctx, boardID, projectID, userID)
		if err != nil {
			return nil, err
		}
		if board != nil && board.Status != nil {
			if boardType, ok := board.Status["type"].(string); ok && strings.TrimSpace(boardType) != "" {
				structure[templateBoardTypeKey] = strings.TrimSpace(boardType)
			}
		}
	}

	projectSignals, err := loadProjectTemplateFeatureSignals(ctx, uc.featureStore, projectID)
	if err != nil {
		return nil, err
	}
	if len(projectSignals.Layers) > 0 {
		structure[templateProjectArchitectureLayersKey] = append([]string(nil), projectSignals.Layers...)
	}
	if len(projectSignals.SourceTypes) > 0 {
		structure[templateProjectArchitectureSourceTypesKey] = append([]string(nil), projectSignals.SourceTypes...)
	}
	return structure, nil
}

func collectColumnTemplateSignals(template *domain.ColumnTemplate) columnTemplateSignals {
	if template == nil {
		return columnTemplateSignals{}
	}
	return collectColumnSignals(template.Structure, template.Name, template.Description, architectureTemplateSignals{})
}

func collectColumnSignals(structure map[string]interface{}, primaryText string, secondaryText *string, projectSignals architectureTemplateSignals) columnTemplateSignals {
	if structure == nil {
		structure = make(map[string]interface{})
	}
	comment := ""
	if secondaryText != nil {
		comment = *secondaryText
	} else if rawComment, ok := structure["comment"].(string); ok {
		comment = rawComment
	}
	title := primaryText
	if title == "" {
		if rawTitle, ok := structure["title"].(string); ok {
			title = rawTitle
		}
	}

	boardTypes := nilIfEmpty(extractStringListSignal([]string{extractNormalizedString(structure[templateBoardTypeKey])}))
	projectLayers := mergeSignalLists(
		projectSignals.Layers,
		extractStringListSignal(structure[templateProjectArchitectureLayersKey]),
	)

	return columnTemplateSignals{
		BoardTypes:     boardTypes,
		StatusKeys:     extractNormalizedMapKeys(structure["status"]),
		ColorKeys:      extractNormalizedMapKeys(structure["color"]),
		VisibleRoles:   extractStringListSignal(structure["visible_for_roles"]),
		ProjectSignals: projectLayers,
		TextSignals:    buildTextSignalList(title, comment, extractNormalizedString(structure[templateBoardTypeKey])),
	}
}

func calculateColumnTemplateScore(current columnTemplateSignals, template columnTemplateSignals) (int, []string, []string, []string, []string, []string) {
	matchedBoardTypes := intersectSignals(current.BoardTypes, template.BoardTypes)
	matchedStatusKeys := intersectSignals(current.StatusKeys, template.StatusKeys)
	matchedColorKeys := intersectSignals(current.ColorKeys, template.ColorKeys)
	matchedVisibleRoles := intersectSignals(current.VisibleRoles, template.VisibleRoles)
	matchedProjectSignals := intersectSignals(current.ProjectSignals, template.ProjectSignals)

	score := 0
	if len(matchedBoardTypes) > 0 {
		score += 22
	}
	score += weightedSignalScore(current.StatusKeys, template.StatusKeys, 24)
	score += weightedSignalScore(current.ColorKeys, template.ColorKeys, 18)
	score += weightedSignalScore(current.VisibleRoles, template.VisibleRoles, 18)
	score += weightedSignalScore(current.ProjectSignals, template.ProjectSignals, 10)
	score += weightedSignalScore(current.TextSignals, template.TextSignals, 8)
	if score > 100 {
		score = 100
	}

	return score, matchedBoardTypes, matchedStatusKeys, matchedColorKeys, matchedVisibleRoles, matchedProjectSignals
}

func nilIfEmpty(values []string) []string {
	if len(values) == 0 {
		return nil
	}
	return values
}
