package app

import (
	"encoding/json"
	"strings"

	"github.com/flexi-kanban/chat-service/internal/domain"
)

const attachmentsProtoAttributeKey = "chat.attachments.v1"

func cloneAttributes(input map[string]string) map[string]string {
	if len(input) == 0 {
		return map[string]string{}
	}
	out := make(map[string]string, len(input))
	for key, value := range input {
		out[key] = value
	}
	return out
}

func encodeAttachmentsToAttributes(attributes map[string]string, attachments []domain.MessageAttachment) map[string]string {
	out := cloneAttributes(attributes)
	delete(out, attachmentsProtoAttributeKey)
	if len(attachments) == 0 {
		return out
	}
	sanitized := make([]domain.MessageAttachment, 0, len(attachments))
	for _, item := range attachments {
		copy := item
		copy.ModerationHash = ""
		sanitized = append(sanitized, copy)
	}
	payload, err := json.Marshal(sanitized)
	if err != nil {
		return out
	}
	out[attachmentsProtoAttributeKey] = string(payload)
	return out
}

func decodeAttachmentsFromAttributes(attributes map[string]string) ([]domain.MessageAttachment, map[string]string) {
	if len(attributes) == 0 {
		return nil, map[string]string{}
	}
	out := cloneAttributes(attributes)
	raw := strings.TrimSpace(out[attachmentsProtoAttributeKey])
	delete(out, attachmentsProtoAttributeKey)
	if raw == "" {
		return nil, out
	}
	var attachments []domain.MessageAttachment
	if err := json.Unmarshal([]byte(raw), &attachments); err != nil {
		return nil, out
	}
	return attachments, out
}
