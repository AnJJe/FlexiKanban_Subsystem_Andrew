package app

import (
	"encoding/json"
	"strings"

	"github.com/google/uuid"
	"project-service-main/internal/domain"
)

const (
	MaxFilesPerTask    = 50
	maxPriorityLen     = 64
	maxDifficultyLen   = 64
	maxColorLen        = 64
	maxTaskStatusBytes = 8192
	maxSprintBytes     = 8192
	maxTaskLinks       = 50
)

func validateTaskStatus(status map[string]interface{}) (map[string]interface{}, error) {
	if status == nil {
		return nil, nil
	}
	payload, err := json.Marshal(status)
	if err != nil {
		return nil, domain.ErrInvalidInput
	}
	if len(payload) > maxTaskStatusBytes {
		return nil, domain.ErrInvalidInput
	}
	return status, nil
}

func validateTaskSprint(sprint map[string]interface{}) (map[string]interface{}, error) {
	if sprint == nil {
		return nil, nil
	}
	payload, err := json.Marshal(sprint)
	if err != nil {
		return nil, domain.ErrInvalidInput
	}
	if len(payload) > maxSprintBytes {
		return nil, domain.ErrInvalidInput
	}
	return sprint, nil
}

func validateTaskPriority(priority *string) (*string, error) {
	return validateOptionalText(priority, maxPriorityLen)
}

func validateTaskDifficulty(value *string) (*string, error) {
	return validateOptionalText(value, maxDifficultyLen)
}

func validateTaskColor(value *string) (*string, error) {
	return validateOptionalText(value, maxColorLen)
}

func validateUUIDStringList(values []string, max int) ([]string, error) {
	if values == nil {
		return nil, nil
	}
	if len(values) == 0 {
		return []string{}, nil
	}
	result := make([]string, 0, len(values))
	seen := make(map[string]struct{}, len(values))
	for _, raw := range values {
		trimmed := strings.TrimSpace(raw)
		if trimmed == "" {
			return nil, domain.ErrInvalidInput
		}
		if _, err := uuid.Parse(trimmed); err != nil {
			return nil, domain.ErrInvalidInput
		}
		if _, ok := seen[trimmed]; ok {
			continue
		}
		seen[trimmed] = struct{}{}
		result = append(result, trimmed)
	}
	if max > 0 && len(result) > max {
		return nil, domain.ErrInvalidInput
	}
	return result, nil
}

func validateLinkList(values []string) ([]string, error) {
	if values == nil {
		return nil, nil
	}
	if len(values) == 0 {
		return []string{}, nil
	}
	result := make([]string, 0, len(values))
	seen := make(map[string]struct{}, len(values))
	for _, raw := range values {
		validated, err := validateURL(raw, maxFileURLLen)
		if err != nil {
			return nil, err
		}
		if _, ok := seen[validated]; ok {
			continue
		}
		seen[validated] = struct{}{}
		result = append(result, validated)
	}
	if len(result) > maxTaskLinks {
		return nil, domain.ErrInvalidInput
	}
	return result, nil
}
