package usersync

import (
	"context"
	"errors"
	"fmt"
	"log"
	"strings"
	"time"

	"github.com/flexi-kanban/chat-service/internal/domain"
	"github.com/flexi-kanban/chat-service/internal/ports"
	syncpb "github.com/flexi-kanban/chat-service/internal/usersync/pb"
	"github.com/google/uuid"
	"google.golang.org/protobuf/proto"
)

// AckProducer defines minimal interface for Kafka acknowledgements.
type AckProducer interface {
	ProduceAsync(ctx context.Context, key []byte, msg proto.Message, onResult func(error)) error
}

// ProfileSyncCallback is invoked after a user profile was persisted and changed for chat clients.
type ProfileSyncCallback func(previous *domain.UserProfile, current domain.UserProfile)

// Handler copies user data from sync events into local storage.
type Handler struct {
	repo        ports.UserProfileRepository
	ackProducer AckProducer
	onSynced    ProfileSyncCallback
}

// NewHandler constructs a user sync handler.
func NewHandler(repo ports.UserProfileRepository, ackProducer AckProducer, callbacks ...ProfileSyncCallback) *Handler {
	var onSynced ProfileSyncCallback
	if len(callbacks) > 0 {
		onSynced = callbacks[0]
	}
	return &Handler{repo: repo, ackProducer: ackProducer, onSynced: onSynced}
}

// HandleMessage stores a synced user profile and acknowledges the event.
func (h *Handler) HandleMessage(ctx context.Context, key []byte, user *syncpb.User) error {
	eventID := strings.TrimSpace(string(key))
	status := syncpb.AckStatus_ACK_STATUS_SUCCESS
	var err error

	if h == nil || h.repo == nil {
		err = fmt.Errorf("user profile repository is not configured")
		status = syncpb.AckStatus_ACK_STATUS_FAILED
	} else if user == nil {
		err = fmt.Errorf("empty user payload")
		status = syncpb.AckStatus_ACK_STATUS_FAILED
	} else {
		var profile domain.UserProfile
		var previous *domain.UserProfile
		profile, err = convertUser(user)
		if err != nil {
			status = syncpb.AckStatus_ACK_STATUS_FAILED
		} else {
			previous, err = h.loadPreviousProfile(ctx, profile.UserID)
			if err != nil {
				status = syncpb.AckStatus_ACK_STATUS_FAILED
			} else if upsertErr := h.repo.UpsertUserProfile(ctx, profile); upsertErr != nil {
				err = upsertErr
				status = syncpb.AckStatus_ACK_STATUS_FAILED
			} else if h.onSynced != nil && profileChangedForClients(previous, profile) {
				h.onSynced(previous, profile)
			}
		}
	}

	if eventID != "" && h != nil && h.ackProducer != nil {
		ack := &syncpb.Ack{EventId: eventID, Status: status}
		if ackErr := h.ackProducer.ProduceAsync(ctx, []byte(eventID), ack, func(asyncErr error) {
			if asyncErr != nil {
				log.Printf("user-sync ack error for event %s: %v", eventID, asyncErr)
			}
		}); ackErr != nil {
			log.Printf("user-sync ack enqueue error for event %s: %v", eventID, ackErr)
		}
	}

	if err != nil {
		return fmt.Errorf("handle user sync: %w", err)
	}
	return nil
}

func (h *Handler) loadPreviousProfile(ctx context.Context, userID string) (*domain.UserProfile, error) {
	if h == nil || h.repo == nil {
		return nil, nil
	}
	profile, err := h.repo.GetUserProfile(ctx, userID)
	if err == nil {
		return profile, nil
	}
	if errors.Is(err, domain.ErrNotFound) {
		return nil, nil
	}
	return nil, err
}

func profileChangedForClients(previous *domain.UserProfile, current domain.UserProfile) bool {
	currentDisplayName := strings.TrimSpace(current.DisplayName)
	currentAvatarURL := strings.TrimSpace(current.AvatarURL)
	if previous == nil {
		return currentDisplayName != "" || currentAvatarURL != ""
	}
	return strings.TrimSpace(previous.DisplayName) != currentDisplayName ||
		strings.TrimSpace(previous.AvatarURL) != currentAvatarURL
}

func convertUser(user *syncpb.User) (domain.UserProfile, error) {
	if user == nil {
		return domain.UserProfile{}, fmt.Errorf("user is nil")
	}
	userID := strings.TrimSpace(user.GetId())
	if userID == "" {
		return domain.UserProfile{}, fmt.Errorf("user id is empty")
	}
	if _, err := uuid.Parse(userID); err != nil {
		return domain.UserProfile{}, fmt.Errorf("invalid user id: %w", err)
	}

	email := strings.TrimSpace(user.GetEmail())
	if email == "" {
		return domain.UserProfile{}, fmt.Errorf("user %s email is empty", userID)
	}

	return domain.UserProfile{
		UserID:      userID,
		DisplayName: strings.TrimSpace(user.GetName()),
		AvatarURL:   strings.TrimSpace(user.GetAvatarUrl()),
		Email:       email,
		SafeMode:    user.GetSafeMode(),
		UpdatedAt:   time.Now().UTC(),
	}, nil
}
