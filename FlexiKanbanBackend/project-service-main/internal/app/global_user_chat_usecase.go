package app

import (
	"context"
	"errors"
	"fmt"
	"sort"
	"strings"
	"time"

	"github.com/google/uuid"
	"project-service-main/internal/domain"
	"project-service-main/internal/ports"
)

// GlobalUserChatUseCase manages site-wide direct user chats.
type GlobalUserChatUseCase struct {
	users       ports.UserDirectoryRepository
	chatLinks   ports.GlobalUserChatRepository
	provisioner ports.ChatProvisioner
}

// NewGlobalUserChatUseCase constructs a site-wide direct user chat usecase.
func NewGlobalUserChatUseCase(
	users ports.UserDirectoryRepository,
	chatLinks ports.GlobalUserChatRepository,
	provisioner ports.ChatProvisioner,
) *GlobalUserChatUseCase {
	if users == nil || chatLinks == nil || provisioner == nil {
		return nil
	}
	return &GlobalUserChatUseCase{
		users:       users,
		chatLinks:   chatLinks,
		provisioner: provisioner,
	}
}

// SearchUsers lists users across the whole site for starting direct chats.
func (uc *GlobalUserChatUseCase) SearchUsers(ctx context.Context, viewerID uuid.UUID, query string, limit int) ([]domain.UserChatParticipant, error) {
	if uc == nil {
		return nil, domain.ErrInternal
	}
	if viewerID == uuid.Nil {
		return nil, domain.ErrInvalidInput
	}
	if limit <= 0 {
		limit = 20
	}
	if limit > 100 {
		limit = 100
	}

	items, err := uc.users.SearchUsers(ctx, query, limit+1)
	if err != nil {
		return nil, err
	}

	out := make([]domain.UserChatParticipant, 0, limit)
	for _, entry := range items {
		participant := globalUserChatParticipantFromEntry(viewerID, entry)
		if participant.UserID == uuid.Nil || participant.UserID == viewerID {
			continue
		}
		out = append(out, participant)
		if len(out) == limit {
			break
		}
	}
	for i := range out {
		if err := attachSharedProjects(ctx, uc.users, viewerID, &out[i]); err != nil {
			return nil, err
		}
	}
	return out, nil
}

// GetParticipant returns a normalized user profile in site-wide chat context.
func (uc *GlobalUserChatUseCase) GetParticipant(ctx context.Context, viewerID, participantID uuid.UUID) (*domain.UserChatParticipant, error) {
	if uc == nil {
		return nil, domain.ErrInternal
	}
	if viewerID == uuid.Nil || participantID == uuid.Nil {
		return nil, domain.ErrInvalidInput
	}

	entry, err := uc.users.GetByID(ctx, participantID)
	if err != nil {
		return nil, err
	}
	participant := globalUserChatParticipantFromEntry(viewerID, *entry)
	if err := attachSharedProjects(ctx, uc.users, viewerID, &participant); err != nil {
		return nil, err
	}
	return &participant, nil
}

// ListRecentChats returns site-wide direct-chat counterparts ordered by recent activity.
func (uc *GlobalUserChatUseCase) ListRecentChats(ctx context.Context, viewerID uuid.UUID) ([]domain.RecentGlobalUserChat, error) {
	if uc == nil {
		return nil, domain.ErrInternal
	}
	if viewerID == uuid.Nil {
		return nil, domain.ErrInvalidInput
	}

	items, err := uc.chatLinks.ListRecentByUser(ctx, viewerID)
	if err != nil {
		return nil, err
	}

	out := make([]domain.RecentGlobalUserChat, 0, len(items))
	seen := make(map[uuid.UUID]struct{}, len(items))
	for _, item := range items {
		item.ChatID = strings.TrimSpace(item.ChatID)
		item.DisplayName = strings.TrimSpace(item.DisplayName)
		item.AvatarURL = strings.TrimSpace(item.AvatarURL)
		item.Email = strings.TrimSpace(item.Email)

		if item.UserID == uuid.Nil || item.UserID == viewerID || item.ChatID == "" {
			continue
		}
		if _, exists := seen[item.UserID]; exists {
			continue
		}
		if item.DisplayName == "" {
			switch {
			case item.Email != "":
				item.DisplayName = item.Email
			default:
				item.DisplayName = item.UserID.String()
			}
		}

		seen[item.UserID] = struct{}{}
		out = append(out, item)
	}
	return out, nil
}

// GetChatLinkForUser returns an existing site-wide direct-chat link for the user.
func (uc *GlobalUserChatUseCase) GetChatLinkForUser(ctx context.Context, chatID string, viewerID uuid.UUID) (*domain.GlobalUserChatLink, error) {
	if uc == nil {
		return nil, domain.ErrInternal
	}
	if viewerID == uuid.Nil {
		return nil, domain.ErrInvalidInput
	}
	return uc.chatLinks.GetByChatIDForUser(ctx, chatID, viewerID)
}

// EnsureDirectChat provisions or reuses a site-wide direct user chat.
func (uc *GlobalUserChatUseCase) EnsureDirectChat(ctx context.Context, viewerID, peerUserID uuid.UUID) (*domain.GlobalDirectUserChat, error) {
	if uc == nil {
		return nil, domain.ErrInternal
	}
	if viewerID == uuid.Nil || peerUserID == uuid.Nil {
		return nil, domain.ErrInvalidInput
	}
	if viewerID == peerUserID {
		return nil, domain.ErrInvalidInput
	}

	viewer, err := uc.users.GetByID(ctx, viewerID)
	if err != nil {
		return nil, err
	}
	peer, err := uc.users.GetByID(ctx, peerUserID)
	if err != nil {
		return nil, err
	}

	chatID := globalDirectUserChatID(viewerID, peerUserID).String()
	participant := globalUserChatParticipantFromEntry(viewerID, *peer)

	if existing, err := uc.chatLinks.GetByChatIDForUser(ctx, chatID, viewerID); err == nil {
		return globalDirectUserChatFromLink(existing, participant), nil
	} else if !errors.Is(err, domain.ErrNotFound) {
		return nil, err
	}

	var link *domain.GlobalUserChatLink
	err = uc.chatLinks.WithScopeLock(ctx, buildGlobalDirectUserChatScopeKey(viewerID, peerUserID), func(ctx context.Context) error {
		existing, err := uc.chatLinks.GetByChatIDForUser(ctx, chatID, viewerID)
		if err == nil {
			link = existing
			return nil
		}
		if !errors.Is(err, domain.ErrNotFound) {
			return err
		}

		if err := uc.provisioner.CreateChat(ctx, ports.CreateChatInput{
			ChatID:           chatID,
			ChatType:         domain.ChatTypeUser,
			ExternalParentID: "",
			Title:            directUserChatTitle(*viewer, *peer),
			Members:          directUserChatMembers(*viewer, *peer),
			Extra: map[string]string{
				"scope":           "global",
				"chat_kind":       "direct_user_global",
				"participant_one": viewerID.String(),
				"participant_two": peerUserID.String(),
			},
		}); err != nil && !errors.Is(err, domain.ErrAlreadyExists) {
			return err
		}

		orderedLeftUserID, orderedRightUserID := orderedUserPair(viewerID, peerUserID)
		created := &domain.GlobalUserChatLink{
			ID:            uuid.New(),
			ChatID:        chatID,
			ChatType:      domain.ChatTypeUser,
			MemberAUserID: orderedLeftUserID,
			MemberBUserID: orderedRightUserID,
			CreatedBy:     viewerID,
			CreatedAt:     time.Now().UTC(),
		}
		if err := uc.chatLinks.Create(ctx, created); err != nil {
			if !errors.Is(err, domain.ErrAlreadyExists) {
				return err
			}
			existing, getErr := uc.chatLinks.GetByChatIDForUser(ctx, chatID, viewerID)
			if getErr != nil {
				return getErr
			}
			link = existing
			return nil
		}

		link = created
		return nil
	})
	if err != nil {
		return nil, err
	}
	return globalDirectUserChatFromLink(link, participant), nil
}

func globalDirectUserChatFromLink(link *domain.GlobalUserChatLink, participant domain.UserChatParticipant) *domain.GlobalDirectUserChat {
	if link == nil {
		return nil
	}
	return &domain.GlobalDirectUserChat{
		ChatID:      strings.TrimSpace(link.ChatID),
		ChatType:    link.ChatType,
		Participant: participant,
	}
}

func globalUserChatParticipantFromEntry(viewerID uuid.UUID, entry domain.UserDirectoryEntry) domain.UserChatParticipant {
	displayName := strings.TrimSpace(entry.DisplayName)
	email := strings.TrimSpace(entry.Email)
	if displayName == "" {
		switch {
		case email != "":
			displayName = email
		case entry.ID != uuid.Nil:
			displayName = entry.ID.String()
		}
	}

	participant := domain.UserChatParticipant{
		UserID:      entry.ID,
		DisplayName: displayName,
		AvatarURL:   strings.TrimSpace(entry.AvatarURL),
		Email:       email,
	}
	if viewerID != uuid.Nil && entry.ID != uuid.Nil && viewerID != entry.ID {
		participant.ChatID = globalDirectUserChatID(viewerID, entry.ID).String()
	}
	return participant
}

func globalDirectUserChatID(leftUserID, rightUserID uuid.UUID) uuid.UUID {
	ids := []string{leftUserID.String(), rightUserID.String()}
	sort.Strings(ids)
	return uuid.NewSHA1(uuid.NameSpaceURL, []byte(fmt.Sprintf("global-user-chat:%s:%s", ids[0], ids[1])))
}

func buildGlobalDirectUserChatScopeKey(leftUserID, rightUserID uuid.UUID) string {
	ids := []string{leftUserID.String(), rightUserID.String()}
	sort.Strings(ids)
	return fmt.Sprintf("global-direct-user:%s:%s", ids[0], ids[1])
}

func orderedUserPair(leftUserID, rightUserID uuid.UUID) (uuid.UUID, uuid.UUID) {
	ids := []uuid.UUID{leftUserID, rightUserID}
	sort.SliceStable(ids, func(i, j int) bool {
		return ids[i].String() < ids[j].String()
	})
	return ids[0], ids[1]
}
