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

// UserChatUseCase manages project-scoped direct user chats.
type UserChatUseCase struct {
	access      *AccessUseCase
	users       ports.UserDirectoryRepository
	chatLinks   ports.ChatLinkRepository
	provisioner ports.ChatProvisioner
}

// NewUserChatUseCase constructs a direct user chat usecase.
func NewUserChatUseCase(
	access *AccessUseCase,
	users ports.UserDirectoryRepository,
	chatLinks ports.ChatLinkRepository,
	provisioner ports.ChatProvisioner,
) *UserChatUseCase {
	if access == nil || users == nil || chatLinks == nil || provisioner == nil {
		return nil
	}
	return &UserChatUseCase{
		access:      access,
		users:       users,
		chatLinks:   chatLinks,
		provisioner: provisioner,
	}
}

// SearchProjectParticipants lists project participants available for direct chats.
func (uc *UserChatUseCase) SearchProjectParticipants(ctx context.Context, projectID, viewerID uuid.UUID, query string, limit int) ([]domain.UserChatParticipant, error) {
	return uc.listProjectUsers(ctx, projectID, viewerID, query, limit, true)
}

// ListProjectUsers lists project users and preserves chat metadata for user-directory screens.
func (uc *UserChatUseCase) ListProjectUsers(ctx context.Context, projectID, viewerID uuid.UUID, query string, limit int) ([]domain.UserChatParticipant, error) {
	return uc.listProjectUsers(ctx, projectID, viewerID, query, limit, false)
}

func (uc *UserChatUseCase) listProjectUsers(
	ctx context.Context,
	projectID, viewerID uuid.UUID,
	query string,
	limit int,
	excludeViewer bool,
) ([]domain.UserChatParticipant, error) {
	if uc == nil {
		return nil, domain.ErrInternal
	}
	if projectID == uuid.Nil || viewerID == uuid.Nil {
		return nil, domain.ErrInvalidInput
	}
	if err := uc.access.EnsureProjectAccess(ctx, projectID, viewerID); err != nil {
		return nil, err
	}
	if limit <= 0 {
		limit = 20
	}
	if limit > 100 {
		limit = 100
	}

	items, err := uc.users.ListProjectParticipants(ctx, projectID)
	if err != nil {
		return nil, err
	}

	normalizedQuery := strings.ToLower(strings.TrimSpace(query))
	type rankedParticipant struct {
		item domain.UserChatParticipant
		rank int
	}
	ranked := make([]rankedParticipant, 0, len(items))
	for _, entry := range items {
		participant := userChatParticipantFromEntry(projectID, viewerID, entry)
		if participant.UserID == uuid.Nil {
			continue
		}
		if excludeViewer && participant.UserID == viewerID {
			continue
		}

		rank := 0
		if normalizedQuery != "" {
			name := strings.ToLower(strings.TrimSpace(participant.DisplayName))
			email := strings.ToLower(strings.TrimSpace(participant.Email))
			userID := strings.ToLower(strings.TrimSpace(participant.UserID.String()))
			switch {
			case strings.HasPrefix(name, normalizedQuery):
				rank = 0
			case strings.Contains(name, normalizedQuery):
				rank = 1
			case strings.HasPrefix(email, normalizedQuery):
				rank = 2
			case strings.Contains(email, normalizedQuery):
				rank = 3
			case strings.HasPrefix(userID, normalizedQuery):
				rank = 4
			case strings.Contains(userID, normalizedQuery):
				rank = 5
			default:
				continue
			}
		}
		ranked = append(ranked, rankedParticipant{item: participant, rank: rank})
	}

	sort.SliceStable(ranked, func(i, j int) bool {
		if ranked[i].rank != ranked[j].rank {
			return ranked[i].rank < ranked[j].rank
		}
		leftName := strings.ToLower(strings.TrimSpace(ranked[i].item.DisplayName))
		rightName := strings.ToLower(strings.TrimSpace(ranked[j].item.DisplayName))
		if leftName != rightName {
			return leftName < rightName
		}
		leftEmail := strings.ToLower(strings.TrimSpace(ranked[i].item.Email))
		rightEmail := strings.ToLower(strings.TrimSpace(ranked[j].item.Email))
		if leftEmail != rightEmail {
			return leftEmail < rightEmail
		}
		return ranked[i].item.UserID.String() < ranked[j].item.UserID.String()
	})

	if len(ranked) > limit {
		ranked = ranked[:limit]
	}

	out := make([]domain.UserChatParticipant, 0, len(ranked))
	for _, item := range ranked {
		participant := item.item
		if err := attachSharedProjects(ctx, uc.users, viewerID, &participant); err != nil {
			return nil, err
		}
		out = append(out, participant)
	}
	return out, nil
}

// GetProjectParticipant returns a normalized participant profile in project chat context.
func (uc *UserChatUseCase) GetProjectParticipant(ctx context.Context, projectID, viewerID, participantID uuid.UUID) (*domain.UserChatParticipant, error) {
	if uc == nil {
		return nil, domain.ErrInternal
	}
	if projectID == uuid.Nil || viewerID == uuid.Nil || participantID == uuid.Nil {
		return nil, domain.ErrInvalidInput
	}
	if err := uc.access.EnsureProjectAccess(ctx, projectID, viewerID); err != nil {
		return nil, err
	}
	entry, err := uc.users.GetProjectParticipant(ctx, projectID, participantID)
	if err != nil {
		return nil, err
	}
	participant := userChatParticipantFromEntry(projectID, viewerID, *entry)
	if err := attachSharedProjects(ctx, uc.users, viewerID, &participant); err != nil {
		return nil, err
	}
	return &participant, nil
}

// EnsureDirectChat provisions or reuses a direct project user chat and stores its link.
func (uc *UserChatUseCase) EnsureDirectChat(ctx context.Context, projectID, viewerID, peerUserID uuid.UUID) (*domain.DirectUserChat, error) {
	if uc == nil {
		return nil, domain.ErrInternal
	}
	if projectID == uuid.Nil || viewerID == uuid.Nil || peerUserID == uuid.Nil {
		return nil, domain.ErrInvalidInput
	}
	if viewerID == peerUserID {
		return nil, domain.ErrInvalidInput
	}
	if err := uc.access.EnsureProjectAccess(ctx, projectID, viewerID); err != nil {
		return nil, err
	}

	viewer, err := uc.users.GetByID(ctx, viewerID)
	if err != nil {
		return nil, err
	}
	peer, err := uc.users.GetProjectParticipant(ctx, projectID, peerUserID)
	if err != nil {
		return nil, err
	}

	chatUUID := directUserChatID(projectID, viewerID, peerUserID)
	chatID := chatUUID.String()
	participant := userChatParticipantFromEntry(projectID, viewerID, *peer)

	if existing, err := uc.chatLinks.GetByChatIDForUser(ctx, chatID, viewerID); err == nil {
		return directUserChatFromLink(existing, participant), nil
	} else if !errors.Is(err, domain.ErrNotFound) {
		return nil, err
	}

	var link *domain.ChatLink
	err = uc.chatLinks.WithScopeLock(ctx, buildDirectUserChatScopeKey(projectID, viewerID, peerUserID), func(ctx context.Context) error {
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
			ExternalParentID: projectID.String(),
			Title:            directUserChatTitle(*viewer, *peer),
			Members:          directUserChatMembers(*viewer, *peer),
			Extra: map[string]string{
				"project_id":      projectID.String(),
				"chat_kind":       "direct_user",
				"participant_one": viewerID.String(),
				"participant_two": peerUserID.String(),
			},
		}); err != nil && !errors.Is(err, domain.ErrAlreadyExists) {
			return err
		}

		created := &domain.ChatLink{
			ID:        uuid.New(),
			ChatID:    chatID,
			ChatType:  domain.ChatTypeUser,
			ProjectID: projectID,
			CreatedBy: viewerID,
			CreatedAt: time.Now().UTC(),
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
	return directUserChatFromLink(link, participant), nil
}

func directUserChatFromLink(link *domain.ChatLink, participant domain.UserChatParticipant) *domain.DirectUserChat {
	if link == nil {
		return nil
	}
	return &domain.DirectUserChat{
		ChatID:      strings.TrimSpace(link.ChatID),
		ChatType:    link.ChatType,
		ProjectID:   link.ProjectID,
		Participant: participant,
	}
}

func userChatParticipantFromEntry(projectID, viewerID uuid.UUID, entry domain.UserDirectoryEntry) domain.UserChatParticipant {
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
	if projectID != uuid.Nil && viewerID != uuid.Nil && entry.ID != uuid.Nil && viewerID != entry.ID {
		participant.ChatID = directUserChatID(projectID, viewerID, entry.ID).String()
	}
	return participant
}

func directUserChatMembers(left, right domain.UserDirectoryEntry) []ports.ChatMemberInput {
	members := []ports.ChatMemberInput{
		userChatMemberFromEntry(left),
		userChatMemberFromEntry(right),
	}
	sort.SliceStable(members, func(i, j int) bool {
		return members[i].UserID < members[j].UserID
	})
	return members
}

func userChatMemberFromEntry(entry domain.UserDirectoryEntry) ports.ChatMemberInput {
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
	return ports.ChatMemberInput{
		UserID:      entry.ID.String(),
		Role:        "member",
		DisplayName: displayName,
		AvatarURL:   strings.TrimSpace(entry.AvatarURL),
	}
}

func directUserChatTitle(left, right domain.UserDirectoryEntry) string {
	members := directUserChatMembers(left, right)
	names := make([]string, 0, len(members))
	for _, member := range members {
		name := strings.TrimSpace(member.DisplayName)
		if name == "" {
			name = strings.TrimSpace(member.UserID)
		}
		if name != "" {
			names = append(names, name)
		}
	}
	return strings.Join(names, " / ")
}

func directUserChatID(projectID, leftUserID, rightUserID uuid.UUID) uuid.UUID {
	ids := []string{leftUserID.String(), rightUserID.String()}
	sort.Strings(ids)
	return uuid.NewSHA1(uuid.NameSpaceURL, []byte(fmt.Sprintf("project-user-chat:%s:%s:%s", projectID, ids[0], ids[1])))
}

func buildDirectUserChatScopeKey(projectID, leftUserID, rightUserID uuid.UUID) string {
	ids := []string{leftUserID.String(), rightUserID.String()}
	sort.Strings(ids)
	return fmt.Sprintf("direct-user:%s:%s:%s", projectID, ids[0], ids[1])
}
