package domain

import "time"

// UserProfile stores current user-facing profile data synced from user-service.
type UserProfile struct {
	UserID      string
	DisplayName string
	AvatarURL   string
	Email       string
	SafeMode    bool
	UpdatedAt   time.Time
}
