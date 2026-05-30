package db

import (
	"context"
	"database/sql"
	"encoding/json"
	"sort"
	"strings"
	"time"

	"github.com/google/uuid"
	"project-service-main/internal/domain"
	"project-service-main/internal/ports"
)

type PostgresProjectFeatureStore struct {
	conn *sql.DB
}

type projectFeatureSummary struct {
	projectTitle            string
	projectComment          string
	projectStatus           map[string]interface{}
	projectState            string
	projectStatusKeys       []string
	boardCount              int
	boardTypes              []string
	taskCount               int
	doneTaskCount           int
	openTaskCount           int
	memberCount             int
	architectureLayers      []string
	architectureSourceTypes []string
	derivedSignals          []string
}

type persistedFeature struct {
	name  string
	value interface{}
}

type signalRule struct {
	signal  string
	aliases []string
}

var projectSignalRules = []signalRule{
	{
		signal: "dwh",
		aliases: []string{
			"dwh",
			"data warehouse",
			"data-warehouse",
			"data mart",
			"datamart",
			"etl",
			"elt",
			"olap",
			"хранилище данных",
			"витрина данных",
			"аналитическое хранилище",
		},
	},
	{
		signal: "analytics",
		aliases: []string{
			"analytics",
			"analytic",
			"bi",
			"reporting",
			"dashboard",
			"дашборд",
			"аналитика",
			"отчет",
			"отчёт",
			"метрик",
		},
	},
	{
		signal: "backend",
		aliases: []string{
			"backend",
			"api",
			"service",
			"microservice",
			"микросервис",
			"бэкенд",
			"бекенд",
		},
	},
	{
		signal: "frontend",
		aliases: []string{
			"frontend",
			"ui",
			"ux",
			"spa",
			"web app",
			"mobile app",
			"фронтенд",
			"интерфейс",
		},
	},
	{
		signal: "security",
		aliases: []string{
			"security",
			"auth",
			"oauth",
			"jwt",
			"rbac",
			"шифр",
			"безопас",
			"acl",
		},
	},
	{
		signal: "integration",
		aliases: []string{
			"integration",
			"webhook",
			"kafka",
			"rabbitmq",
			"event",
			"sync",
			"cdc",
			"интеграц",
			"синхрон",
			"шина",
		},
	},
	{
		signal: "storage",
		aliases: []string{
			"storage",
			"object storage",
			"blob",
			"file storage",
			"s3",
			"minio",
			"cdn",
			"хранилище",
		},
	},
}

func NewPostgresProjectFeatureStore(conn *sql.DB) ports.ProjectFeatureStore {
	if conn == nil {
		return nil
	}
	return &PostgresProjectFeatureStore{conn: conn}
}

func (r *PostgresProjectFeatureStore) RefreshProjectFeatures(ctx context.Context, projectID uuid.UUID) error {
	if r == nil || r.conn == nil || projectID == uuid.Nil {
		return domain.ErrInvalidInput
	}

	tx, err := r.conn.BeginTx(ctx, nil)
	if err != nil {
		return err
	}
	defer func() {
		_ = tx.Rollback()
	}()

	var exists bool
	if err := tx.QueryRowContext(ctx, `
		SELECT EXISTS (
			SELECT 1
			FROM project
			WHERE id = $1
			  AND is_deleted = false
		)
	`, projectID).Scan(&exists); err != nil {
		return err
	}
	if !exists {
		if err := deleteProjectFeatures(ctx, tx, projectID); err != nil {
			return err
		}
		return tx.Commit()
	}

	summary, err := r.loadProjectFeatureSummary(ctx, tx, projectID)
	if err != nil {
		return err
	}
	features := buildProjectFeatures(summary)

	if err := deleteProjectFeatures(ctx, tx, projectID); err != nil {
		return err
	}
	now := time.Now().UTC()
	for _, feature := range features {
		payload, err := json.Marshal(feature.value)
		if err != nil {
			return err
		}
		if _, err := tx.ExecContext(ctx, `
			INSERT INTO feature_store (id, entity_type, entity_id, feature_name, feature_value, timestamp)
			VALUES ($1, $2, $3, $4, $5, $6)
		`, uuid.New(), domain.FeatureStoreEntityProject, projectID, feature.name, payload, now); err != nil {
			return err
		}
	}

	return tx.Commit()
}

func (r *PostgresProjectFeatureStore) ListProjectFeatures(ctx context.Context, projectID uuid.UUID) (map[string]interface{}, error) {
	if r == nil || r.conn == nil || projectID == uuid.Nil {
		return nil, domain.ErrInvalidInput
	}

	rows, err := r.conn.QueryContext(ctx, `
		SELECT feature_name, feature_value
		FROM feature_store
		WHERE entity_type = $1
		  AND entity_id = $2
		ORDER BY feature_name
	`, domain.FeatureStoreEntityProject, projectID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	features := make(map[string]interface{})
	for rows.Next() {
		var (
			name    string
			payload []byte
			value   interface{}
		)
		if err := rows.Scan(&name, &payload); err != nil {
			return nil, err
		}
		if len(payload) == 0 {
			continue
		}
		if err := json.Unmarshal(payload, &value); err != nil {
			return nil, err
		}
		features[name] = value
	}
	if err := rows.Err(); err != nil {
		return nil, err
	}
	return features, nil
}

func deleteProjectFeatures(ctx context.Context, tx *sql.Tx, projectID uuid.UUID) error {
	_, err := tx.ExecContext(ctx, `
		DELETE FROM feature_store
		WHERE entity_type = $1
		  AND entity_id = $2
	`, domain.FeatureStoreEntityProject, projectID)
	return err
}

func (r *PostgresProjectFeatureStore) loadProjectFeatureSummary(ctx context.Context, tx *sql.Tx, projectID uuid.UUID) (projectFeatureSummary, error) {
	summary := projectFeatureSummary{}

	var (
		projectComment sql.NullString
		projectStatus  []byte
	)
	if err := tx.QueryRowContext(ctx, `
		SELECT p.title, p.comment, ps.status
		FROM project p
		LEFT JOIN project_status ps ON ps.id = p.id
		WHERE p.id = $1
		  AND p.is_deleted = false
	`, projectID).Scan(&summary.projectTitle, &projectComment, &projectStatus); err != nil {
		return summary, err
	}
	if projectComment.Valid {
		summary.projectComment = strings.TrimSpace(projectComment.String)
	}
	projectStatusMap, err := unmarshalJSONMap(projectStatus)
	if err != nil {
		return summary, err
	}
	summary.projectStatus = projectStatusMap
	summary.projectStatusKeys = sortedMapKeys(projectStatusMap)
	summary.projectState = extractStringStatusValue(projectStatusMap, "state")

	boardTypeSet := make(map[string]struct{})
	texts := []string{summary.projectTitle, summary.projectComment}
	texts = append(texts, flattenJSONText(projectStatusMap)...)

	boardRows, err := tx.QueryContext(ctx, `
		SELECT title, comment, status
		FROM kanban
		WHERE project_id = $1
		  AND is_deleted = false
	`, projectID)
	if err != nil {
		return summary, err
	}
	defer boardRows.Close()
	for boardRows.Next() {
		var (
			title   string
			comment sql.NullString
			status  []byte
		)
		if err := boardRows.Scan(&title, &comment, &status); err != nil {
			return summary, err
		}
		summary.boardCount++
		texts = append(texts, title)
		if comment.Valid {
			texts = append(texts, comment.String)
		}
		statusMap, err := unmarshalJSONMap(status)
		if err != nil {
			return summary, err
		}
		if boardType := normalizeSignal(strings.TrimSpace(extractStringStatusValue(statusMap, "type"))); boardType != "" {
			boardTypeSet[boardType] = struct{}{}
		}
		texts = append(texts, flattenJSONText(statusMap)...)
	}
	if err := boardRows.Err(); err != nil {
		return summary, err
	}
	summary.boardTypes = sortedSet(boardTypeSet)

	taskRows, err := tx.QueryContext(ctx, `
		SELECT t.title, t.description, t.comment, t.status
		FROM kanban_task t
		JOIN kanban k ON k.id = t.kanban_id
		WHERE k.project_id = $1
		  AND k.is_deleted = false
		  AND t.is_deleted = false
	`, projectID)
	if err != nil {
		return summary, err
	}
	defer taskRows.Close()
	for taskRows.Next() {
		var (
			title       string
			description sql.NullString
			comment     sql.NullString
			status      []byte
		)
		if err := taskRows.Scan(&title, &description, &comment, &status); err != nil {
			return summary, err
		}
		summary.taskCount++
		texts = append(texts, title)
		if description.Valid {
			texts = append(texts, description.String)
		}
		if comment.Valid {
			texts = append(texts, comment.String)
		}
		statusMap, err := unmarshalJSONMap(status)
		if err != nil {
			return summary, err
		}
		if lowerBoolStatus(statusMap, "done") {
			summary.doneTaskCount++
		} else {
			summary.openTaskCount++
		}
		texts = append(texts, flattenJSONText(statusMap)...)
	}
	if err := taskRows.Err(); err != nil {
		return summary, err
	}

	layerSet := make(map[string]struct{})
	sourceTypeSet := make(map[string]struct{})
	architectureRows, err := tx.QueryContext(ctx, `
		SELECT al.title, ae.source_type, ae.excerpt, ae.comment
		FROM architecture_entry ae
		JOIN architecture_layer al ON al.id = ae.layer_id
		JOIN kanban_task t ON t.id = ae.source_id
		JOIN kanban k ON k.id = t.kanban_id
		WHERE k.project_id = $1
		  AND k.is_deleted = false
		  AND t.is_deleted = false
	`, projectID)
	if err != nil {
		return summary, err
	}
	defer architectureRows.Close()
	for architectureRows.Next() {
		var (
			layerTitle string
			sourceType string
			excerpt    string
			comment    sql.NullString
		)
		if err := architectureRows.Scan(&layerTitle, &sourceType, &excerpt, &comment); err != nil {
			return summary, err
		}
		if normalizedLayer := normalizeSignal(layerTitle); normalizedLayer != "" {
			layerSet[normalizedLayer] = struct{}{}
		}
		if normalizedSourceType := normalizeSignal(sourceType); normalizedSourceType != "" {
			sourceTypeSet[normalizedSourceType] = struct{}{}
		}
		texts = append(texts, layerTitle, excerpt)
		if comment.Valid {
			texts = append(texts, comment.String)
		}
	}
	if err := architectureRows.Err(); err != nil {
		return summary, err
	}
	summary.architectureLayers = sortedSet(layerSet)
	summary.architectureSourceTypes = sortedSet(sourceTypeSet)

	if err := tx.QueryRowContext(ctx, `
		WITH participants AS (
			SELECT p.user_id AS user_id
			FROM project p
			WHERE p.id = $1
			  AND p.is_deleted = false
			UNION
			SELECT i.invitee_id AS user_id
			FROM invitation i
			JOIN project p ON p.id = i.project_id
			WHERE i.project_id = $1
			  AND i.is_active = true
			  AND p.is_deleted = false
		)
		SELECT COUNT(DISTINCT participants.user_id)
		FROM participants
		WHERE project_has_access($1, participants.user_id)
	`, projectID).Scan(&summary.memberCount); err != nil {
		return summary, err
	}

	signalSet := make(map[string]struct{})
	for _, signal := range deriveSignalsFromTexts(texts) {
		signalSet[signal] = struct{}{}
		layerSet[signal] = struct{}{}
	}
	summary.derivedSignals = sortedSet(signalSet)
	summary.architectureLayers = sortedSet(layerSet)

	return summary, nil
}

func buildProjectFeatures(summary projectFeatureSummary) []persistedFeature {
	features := []persistedFeature{
		{name: domain.ProjectFeatureBoardCount, value: summary.boardCount},
		{name: domain.ProjectFeatureTaskCount, value: summary.taskCount},
		{name: domain.ProjectFeatureDoneTaskCount, value: summary.doneTaskCount},
		{name: domain.ProjectFeatureOpenTaskCount, value: summary.openTaskCount},
		{name: domain.ProjectFeatureMemberCount, value: summary.memberCount},
	}
	if len(summary.boardTypes) > 0 {
		features = append(features, persistedFeature{name: domain.ProjectFeatureBoardTypes, value: summary.boardTypes})
	}
	if summary.projectState != "" {
		features = append(features, persistedFeature{name: domain.ProjectFeatureProjectState, value: summary.projectState})
	}
	if len(summary.projectStatusKeys) > 0 {
		features = append(features, persistedFeature{name: domain.ProjectFeatureProjectStatusKeys, value: summary.projectStatusKeys})
	}
	if len(summary.architectureLayers) > 0 {
		features = append(features, persistedFeature{name: domain.ProjectFeatureArchitectureLayers, value: summary.architectureLayers})
	}
	if len(summary.architectureSourceTypes) > 0 {
		features = append(features, persistedFeature{name: domain.ProjectFeatureArchitectureSourceTypes, value: summary.architectureSourceTypes})
	}
	if len(summary.derivedSignals) > 0 {
		features = append(features, persistedFeature{name: domain.ProjectFeatureDerivedDomainSignals, value: summary.derivedSignals})
	}
	return features
}

func deriveSignalsFromTexts(texts []string) []string {
	if len(texts) == 0 {
		return nil
	}
	corpus := normalizeSignal(strings.Join(texts, " "))
	if corpus == "" {
		return nil
	}
	signals := make(map[string]struct{})
	for _, rule := range projectSignalRules {
		for _, alias := range rule.aliases {
			if strings.Contains(corpus, normalizeSignal(alias)) {
				signals[rule.signal] = struct{}{}
				break
			}
		}
	}
	return sortedSet(signals)
}

func flattenJSONText(value map[string]interface{}) []string {
	if len(value) == 0 {
		return nil
	}
	var out []string
	var walk func(any)
	walk = func(raw any) {
		switch v := raw.(type) {
		case string:
			if trimmed := strings.TrimSpace(v); trimmed != "" {
				out = append(out, trimmed)
			}
		case map[string]interface{}:
			for _, nested := range v {
				walk(nested)
			}
		case []interface{}:
			for _, nested := range v {
				walk(nested)
			}
		}
	}
	walk(value)
	return out
}

func sortedMapKeys(value map[string]interface{}) []string {
	if len(value) == 0 {
		return nil
	}
	keys := make([]string, 0, len(value))
	for key := range value {
		key = normalizeSignal(key)
		if key != "" {
			keys = append(keys, key)
		}
	}
	sort.Strings(keys)
	return keys
}

func extractStringStatusValue(value map[string]interface{}, key string) string {
	if len(value) == 0 {
		return ""
	}
	raw, ok := value[key]
	if !ok {
		return ""
	}
	text, ok := raw.(string)
	if !ok {
		return ""
	}
	return strings.TrimSpace(text)
}

func lowerBoolStatus(value map[string]interface{}, key string) bool {
	if len(value) == 0 {
		return false
	}
	raw, ok := value[key]
	if !ok {
		return false
	}
	flag, ok := raw.(bool)
	return ok && flag
}

func normalizeSignal(value string) string {
	if strings.TrimSpace(value) == "" {
		return ""
	}
	lowered := strings.ToLower(value)
	var b strings.Builder
	b.Grow(len(lowered))
	lastSpace := false
	for _, r := range lowered {
		if (r >= 'a' && r <= 'z') || (r >= '0' && r <= '9') || (r >= 'а' && r <= 'я') || r == 'ё' {
			b.WriteRune(r)
			lastSpace = false
			continue
		}
		if !lastSpace {
			b.WriteRune(' ')
			lastSpace = true
		}
	}
	return strings.TrimSpace(b.String())
}

func sortedSet(values map[string]struct{}) []string {
	if len(values) == 0 {
		return nil
	}
	items := make([]string, 0, len(values))
	for value := range values {
		if value != "" {
			items = append(items, value)
		}
	}
	sort.Strings(items)
	return items
}
