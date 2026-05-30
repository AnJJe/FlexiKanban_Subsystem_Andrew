package app

import (
	"encoding/json"
	"strings"

	"project-service-main/internal/domain"
)

const (
	MaxFilesPerBoard      = 50
	maxBoardTypeLen       = 64
	maxTemplateNameLen    = 120
	maxTemplateDescLen    = 2000
	maxTemplateCommentLen = 2000
	maxStatusBytes        = 8192
)

func validateBoardType(value string) (string, error) {
	trimmed := strings.TrimSpace(value)
	if trimmed == "" {
		return "", domain.ErrInvalidInput
	}
	if len(trimmed) > maxBoardTypeLen {
		return "", domain.ErrInvalidInput
	}
	if containsInvalidControl(trimmed) || htmlTagPattern.MatchString(trimmed) {
		return "", domain.ErrInvalidInput
	}
	return trimmed, nil
}

func validateStatus(status map[string]interface{}) (map[string]interface{}, error) {
	if status == nil {
		return nil, nil
	}
	payload, err := json.Marshal(status)
	if err != nil {
		return nil, domain.ErrInvalidInput
	}
	if len(payload) > maxStatusBytes {
		return nil, domain.ErrInvalidInput
	}
	return status, nil
}

func validateTemplateName(name string) (string, error) {
	return validateRequiredText(name, maxTemplateNameLen)
}

func validateTemplateOptionalText(value *string, maxLen int) (*string, error) {
	return validateOptionalText(value, maxLen)
}
