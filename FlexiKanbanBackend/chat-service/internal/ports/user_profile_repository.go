package ports

import (
	"context"

	"github.com/flexi-kanban/chat-service/internal/domain"
)

// UserProfileRepository stores current user profile snapshots for sender hydration.
type UserProfileRepository interface {
	UpsertUserProfile(ctx context.Context, profile domain.UserProfile) error
	GetUserProfile(ctx context.Context, userID string) (*domain.UserProfile, error)
	GetUserProfiles(ctx context.Context, userIDs []string) (map[string]domain.UserProfile, error)
}
