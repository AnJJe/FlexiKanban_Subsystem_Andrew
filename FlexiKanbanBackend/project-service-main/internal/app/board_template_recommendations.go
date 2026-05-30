package app

import (
	"context"
	"sort"
	"strings"

	"github.com/google/uuid"
	"project-service-main/internal/domain"
)

const maxRecommendedBoardTemplates = 100

type RecommendedBoardTemplate struct {
	Template                 *domain.BoardTemplate `json:"template"`
	Score                    int                   `json:"score"`
	MatchedBoardTypes        []string              `json:"matched_board_types,omitempty"`
	MatchedStatusKeys        []string              `json:"matched_status_keys,omitempty"`
	MatchedBoardStyleKeys    []string              `json:"matched_board_style_keys,omitempty"`
	MatchedPersonalStyleKeys []string              `json:"matched_personal_style_keys,omitempty"`
	MatchedProjectSignals    []string              `json:"matched_project_signals,omitempty"`
}

type boardTemplateSignals struct {
	BoardTypes        []string
	StatusKeys        []string
	BoardStyleKeys    []string
	PersonalStyleKeys []string
	ProjectSignals    []string
	TextSignals       []string
}

func (uc *BoardUseCase) ListRecommendedTemplates(ctx context.Context, projectID uuid.UUID, boardID uuid.UUID, userID uuid.UUID, limit int) ([]*RecommendedBoardTemplate, error) {
	if projectID == uuid.Nil || boardID == uuid.Nil || userID == uuid.Nil {
		return nil, domain.ErrInvalidInput
	}
	if limit < 0 || limit > maxRecommendedBoardTemplates {
		return nil, domain.ErrInvalidInput
	}

	board, err := uc.repo.GetBoardByID(ctx, boardID, projectID, userID)
	if err != nil {
		return nil, err
	}

	projectSignals, err := loadProjectTemplateFeatureSignals(ctx, uc.featureStore, projectID)
	if err != nil {
		return nil, err
	}
	currentSignals := collectBoardSignals(buildTemplateStructure(board), board.Title, board.Comment, projectSignals)

	return uc.rankRecommendedTemplates(ctx, userID, currentSignals, limit)
}

func (uc *BoardUseCase) ListRecommendedTemplatesFromDraft(ctx context.Context, input RecommendBoardTemplatesInput) ([]*RecommendedBoardTemplate, error) {
	if input.ProjectID == uuid.Nil || input.UserID == uuid.Nil {
		return nil, domain.ErrInvalidInput
	}
	if input.Limit < 0 || input.Limit > maxRecommendedBoardTemplates {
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
	boardStyle, err := validateBoardStyle(input.BoardStyle)
	if err != nil {
		return nil, err
	}
	personalStyle, err := validateBoardStyle(input.PersonalStyle)
	if err != nil {
		return nil, err
	}
	status, err := validateStatus(copyStatusWithoutOrder(input.Status))
	if err != nil {
		return nil, err
	}

	boardType := defaultBoardType
	if input.BoardType != nil {
		boardType, err = validateBoardType(*input.BoardType)
		if err != nil {
			return nil, err
		}
	}
	status = ensureStatusKey(status, "type", boardType)

	projectSignals, err := loadProjectTemplateFeatureSignals(ctx, uc.featureStore, input.ProjectID)
	if err != nil {
		return nil, err
	}

	titleText := ""
	if title != nil {
		titleText = *title
	}
	currentSignals := collectBoardSignals(buildTemplateStructure(&domain.Board{
		Title:         titleText,
		Comment:       comment,
		Status:        status,
		BoardStyle:    boardStyle,
		PersonalStyle: personalStyle,
	}), titleText, comment, projectSignals)

	return uc.rankRecommendedTemplates(ctx, input.UserID, currentSignals, input.Limit)
}

func (uc *BoardUseCase) rankRecommendedTemplates(ctx context.Context, userID uuid.UUID, currentSignals boardTemplateSignals, limit int) ([]*RecommendedBoardTemplate, error) {
	templates, err := uc.repo.ListTemplates(ctx, userID)
	if err != nil {
		return nil, err
	}

	recommended := make([]*RecommendedBoardTemplate, 0, len(templates))
	for _, template := range templates {
		templateSignals := collectBoardTemplateSignals(template)
		score, matchedBoardTypes, matchedStatusKeys, matchedBoardStyleKeys, matchedPersonalStyleKeys, matchedProjectSignals := calculateBoardTemplateScore(currentSignals, templateSignals)
		recommended = append(recommended, &RecommendedBoardTemplate{
			Template:                 template,
			Score:                    score,
			MatchedBoardTypes:        matchedBoardTypes,
			MatchedStatusKeys:        matchedStatusKeys,
			MatchedBoardStyleKeys:    matchedBoardStyleKeys,
			MatchedPersonalStyleKeys: matchedPersonalStyleKeys,
			MatchedProjectSignals:    matchedProjectSignals,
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

func (uc *BoardUseCase) enrichTemplateStructureWithProjectSignals(ctx context.Context, projectID uuid.UUID, structure map[string]interface{}) (map[string]interface{}, error) {
	signals, err := loadProjectTemplateFeatureSignals(ctx, uc.featureStore, projectID)
	if err != nil {
		return nil, err
	}
	if len(signals.Layers) == 0 && len(signals.SourceTypes) == 0 {
		return structure, nil
	}
	if structure == nil {
		structure = make(map[string]interface{})
	}
	if len(signals.Layers) > 0 {
		structure[templateProjectArchitectureLayersKey] = append([]string(nil), signals.Layers...)
	}
	if len(signals.SourceTypes) > 0 {
		structure[templateProjectArchitectureSourceTypesKey] = append([]string(nil), signals.SourceTypes...)
	}
	return structure, nil
}

func collectBoardTemplateSignals(template *domain.BoardTemplate) boardTemplateSignals {
	if template == nil {
		return boardTemplateSignals{}
	}
	return collectBoardSignals(template.Structure, template.Name, template.Description, architectureTemplateSignals{})
}

func collectBoardSignals(structure map[string]interface{}, primaryText string, secondaryText *string, projectSignals architectureTemplateSignals) boardTemplateSignals {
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

	boardTypeSet := make(map[string]struct{})
	if boardType := extractNormalizedString(structure[templateBoardTypeKey]); boardType != "" {
		boardTypeSet[boardType] = struct{}{}
	}
	if statusMap, ok := structure["status"].(map[string]interface{}); ok {
		if boardType := extractNormalizedString(statusMap["type"]); boardType != "" {
			boardTypeSet[boardType] = struct{}{}
		}
	}

	projectLayers := mergeSignalLists(
		projectSignals.Layers,
		extractStringListSignal(structure[templateProjectArchitectureLayersKey]),
	)

	return boardTemplateSignals{
		BoardTypes:        sortedSignalList(boardTypeSet),
		StatusKeys:        extractNormalizedMapKeys(structure["status"]),
		BoardStyleKeys:    extractNormalizedMapKeys(structure["board_style"]),
		PersonalStyleKeys: extractNormalizedMapKeys(structure["personal_style"]),
		ProjectSignals:    projectLayers,
		TextSignals: buildTextSignalList(
			title,
			comment,
			extractNormalizedString(structure[templateBoardTypeKey]),
		),
	}
}

func calculateBoardTemplateScore(current boardTemplateSignals, template boardTemplateSignals) (int, []string, []string, []string, []string, []string) {
	matchedBoardTypes := intersectSignals(current.BoardTypes, template.BoardTypes)
	matchedStatusKeys := intersectSignals(current.StatusKeys, template.StatusKeys)
	matchedBoardStyleKeys := intersectSignals(current.BoardStyleKeys, template.BoardStyleKeys)
	matchedPersonalStyleKeys := intersectSignals(current.PersonalStyleKeys, template.PersonalStyleKeys)
	matchedProjectSignals := intersectSignals(current.ProjectSignals, template.ProjectSignals)

	score := 0
	if len(matchedBoardTypes) > 0 {
		score += 28
	}
	score += weightedSignalScore(current.StatusKeys, template.StatusKeys, 24)
	score += weightedSignalScore(current.BoardStyleKeys, template.BoardStyleKeys, 14)
	score += weightedSignalScore(current.PersonalStyleKeys, template.PersonalStyleKeys, 10)
	score += weightedSignalScore(current.ProjectSignals, template.ProjectSignals, 14)
	score += weightedSignalScore(current.TextSignals, template.TextSignals, 10)
	if score > 100 {
		score = 100
	}

	return score, matchedBoardTypes, matchedStatusKeys, matchedBoardStyleKeys, matchedPersonalStyleKeys, matchedProjectSignals
}
