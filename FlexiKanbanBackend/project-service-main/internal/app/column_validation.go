package app

import (
	"encoding/json"
	"math"
	"strings"

	"project-service-main/internal/domain"
)

const (
	defaultColumnGroupKey = "default"
	maxColumnGroupKeyLen  = 64
	maxColumnColorBytes   = 2048
	maxColumnStatusBytes  = 8192
)

func normalizeColumnGroupKey(value *string) (string, error) {
	if value == nil {
		return defaultColumnGroupKey, nil
	}
	trimmed := strings.TrimSpace(*value)
	if trimmed == "" {
		return defaultColumnGroupKey, nil
	}
	if len(trimmed) > maxColumnGroupKeyLen {
		return "", domain.ErrInvalidInput
	}
	if containsInvalidControl(trimmed) || htmlTagPattern.MatchString(trimmed) {
		return "", domain.ErrInvalidInput
	}
	return trimmed, nil
}

func validateColumnColor(color map[string]interface{}) (map[string]interface{}, error) {
	if color == nil {
		return nil, domain.ErrInvalidInput
	}
	payload, err := json.Marshal(color)
	if err != nil {
		return nil, domain.ErrInvalidInput
	}
	if len(payload) > maxColumnColorBytes {
		return nil, domain.ErrInvalidInput
	}
	return color, nil
}

func validateColumnStatus(status map[string]interface{}) (map[string]interface{}, error) {
	if status == nil {
		return nil, nil
	}
	payload, err := json.Marshal(status)
	if err != nil {
		return nil, domain.ErrInvalidInput
	}
	if len(payload) > maxColumnStatusBytes {
		return nil, domain.ErrInvalidInput
	}
	if err := validateColumnStatusLimits(status); err != nil {
		return nil, err
	}
	if err := validateColumnFlags(status); err != nil {
		return nil, err
	}
	return status, nil
}

func validateColumnStatusLimits(status map[string]interface{}) error {
	for _, key := range []string{"wip_limit", "soft_limit", "hard_limit"} {
		if raw, ok := status[key]; ok {
			if _, ok := parseNonNegativeInt(raw); !ok {
				return domain.ErrInvalidInput
			}
		}
	}
	return nil
}

func validateColumnFlags(status map[string]interface{}) error {
	for _, key := range []string{"is_done", "is_backlog", "collapsed", "locked", "auto_archive"} {
		if raw, ok := status[key]; ok {
			if _, ok := raw.(bool); !ok {
				return domain.ErrInvalidInput
			}
		}
	}
	return nil
}

func parseNonNegativeInt(value interface{}) (int, bool) {
	switch v := value.(type) {
	case int:
		if v < 0 {
			return 0, false
		}
		return v, true
	case int64:
		if v < 0 {
			return 0, false
		}
		return int(v), true
	case float64:
		if v < 0 || math.Trunc(v) != v {
			return 0, false
		}
		return int(v), true
	case json.Number:
		parsed, err := v.Int64()
		if err != nil || parsed < 0 {
			return 0, false
		}
		return int(parsed), true
	default:
		return 0, false
	}
}
