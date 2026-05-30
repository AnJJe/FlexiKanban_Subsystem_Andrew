package domain

import "time"

const (
	ModerationEntityChatMessage = "chat_message"
	ModerationFieldContent      = "content"
	ModerationFieldAttachment   = "attachment"
	ModerationStatusReady       = "ready"
	ModerationStatusPending     = "pending"
	ModerationPayloadText       = "text"
	ModerationPayloadImage      = "image"
)

type ModerationJob struct {
	EventID       string            `json:"event_id"`
	SourceService string            `json:"source_service"`
	EntityType    string            `json:"entity_type"`
	EntityID      string            `json:"entity_id"`
	FieldName     string            `json:"field_name"`
	PayloadType   string            `json:"payload_type,omitempty"`
	Text          string            `json:"text,omitempty"`
	ImageHash     string            `json:"image_hash,omitempty"`
	Cause         string            `json:"cause,omitempty"`
	Metadata      map[string]string `json:"metadata,omitempty"`
	RequestedAt   time.Time         `json:"requested_at"`
}

type ModerationResult struct {
	EventID       string            `json:"event_id"`
	SourceService string            `json:"source_service"`
	EntityType    string            `json:"entity_type"`
	EntityID      string            `json:"entity_id"`
	FieldName     string            `json:"field_name"`
	PayloadType   string            `json:"payload_type,omitempty"`
	OriginalText  string            `json:"original_text,omitempty"`
	ModeratedText string            `json:"moderated_text,omitempty"`
	ImageHash     string            `json:"image_hash,omitempty"`
	ImageStatus   string            `json:"image_status,omitempty"`
	NeedsBlur     bool              `json:"needs_blur,omitempty"`
	Status        string            `json:"status"`
	Error         string            `json:"error,omitempty"`
	Cause         string            `json:"cause,omitempty"`
	Metadata      map[string]string `json:"metadata,omitempty"`
	ModeratedAt   time.Time         `json:"moderated_at"`
}
