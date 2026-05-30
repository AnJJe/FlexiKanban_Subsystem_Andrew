package chatsync

import (
	"context"
	"fmt"
	"strings"
	"time"

	"github.com/google/uuid"
	"project-service-main/internal/domain"
	chateventv1 "project-service-main/proto/chat/event/v1"
	chatv1 "project-service-main/proto/chat/v1"
)

type repository interface {
	UpsertChatMetadata(ctx context.Context, meta ChatMetadata) error
	UpsertMapping(ctx context.Context, mapping ChatMapping) error
	GetMappingByChatID(ctx context.Context, chatID string) (*ChatMapping, error)
	GetChatLink(ctx context.Context, chatID string) (*ChatLinkRef, error)
	AppendRecentMessage(ctx context.Context, linkType LinkType, pgID uuid.UUID, msg MessageSnapshot, limit int) error
	ListGlobalUserChatMemberIDs(ctx context.Context, chatID string) ([]uuid.UUID, error)
}

type RecentGlobalUserChatNotifier interface {
	NotifyRecentGlobalUserChatUpdated(chatID string, actorUserID uuid.UUID, userIDs []uuid.UUID)
}

// Handler processes Kafka chat events and persists them into Postgres.
type Handler struct {
	repo     repository
	cfg      Config
	notifier RecentGlobalUserChatNotifier
}

func NewHandler(repo repository, cfg Config, notifiers ...RecentGlobalUserChatNotifier) *Handler {
	var notifier RecentGlobalUserChatNotifier
	if len(notifiers) > 0 {
		notifier = notifiers[0]
	}
	return &Handler{repo: repo, cfg: cfg, notifier: notifier}
}

func (h *Handler) HandleEvent(ctx context.Context, event *chateventv1.ChatEvent) error {
	if event == nil {
		return fmt.Errorf("empty chat event")
	}

	switch event.GetType() {
	case chateventv1.EventType_EVENT_TYPE_CHAT_CREATED:
		return h.handleChatCreated(ctx, event)
	case chateventv1.EventType_EVENT_TYPE_MESSAGE_SENT, chateventv1.EventType_EVENT_TYPE_MESSAGE_UPDATED:
		return h.handleMessageEvent(ctx, event)
	default:
		return nil
	}
}

func (h *Handler) handleChatCreated(ctx context.Context, event *chateventv1.ChatEvent) error {
	meta := event.GetMetadata()
	if meta == nil {
		return fmt.Errorf("chat created event missing metadata")
	}

	chatType, err := chatTypeFromProto(event.GetChatType())
	if err != nil {
		return err
	}
	pgID, linkType, err := h.resolvePGID(ctx, chatType, meta.GetExternalParentId(), event.GetChatId())
	if err != nil {
		return err
	}

	metadata := ChatMetadata{
		PGID:      pgID,
		ChatID:    strings.TrimSpace(event.GetChatId()),
		ChatType:  chatType,
		Title:     strings.TrimSpace(meta.GetTitle()),
		AvatarURL: strings.TrimSpace(meta.GetAvatarUrl()),
		Members:   membersFromProto(meta.GetMembers()),
	}

	if err := h.repo.UpsertChatMetadata(ctx, metadata); err != nil {
		return err
	}

	mapping := ChatMapping{
		PGID:           pgID,
		ExternalChatID: strings.TrimSpace(event.GetChatId()),
		ExternalDBType: h.cfg.ExternalDBType,
		ShardID:        h.cfg.ShardID,
		LinkType:       linkType,
		SyncStatus:     "synced",
		Meta: map[string]string{
			"chat_type": string(chatType),
		},
	}
	return h.repo.UpsertMapping(ctx, mapping)
}

func (h *Handler) handleMessageEvent(ctx context.Context, event *chateventv1.ChatEvent) error {
	msg := event.GetMessage()
	if msg == nil {
		return fmt.Errorf("message event missing payload")
	}
	chatType, err := chatTypeFromProto(event.GetChatType())
	if err != nil {
		return err
	}

	var pgID uuid.UUID
	var linkType LinkType
	mapping, err := h.repo.GetMappingByChatID(ctx, event.GetChatId())
	if err != nil {
		return err
	}
	if mapping != nil {
		pgID = mapping.PGID
		linkType = mapping.LinkType
	} else {
		pgID, linkType, err = h.resolvePGID(ctx, chatType, "", event.GetChatId())
		if err != nil {
			return err
		}
	}

	if err := h.repo.AppendRecentMessage(ctx, linkType, pgID, toMessageSnapshot(chatType, event, msg), h.cfg.RecentMessagesCap); err != nil {
		return err
	}
	h.notifyRecentGlobalUserChatUpdate(ctx, event.GetChatId(), msg)
	return nil
}

func (h *Handler) notifyRecentGlobalUserChatUpdate(ctx context.Context, chatID string, msg *chatv1.ChatMessage) {
	if h == nil || h.repo == nil || h.notifier == nil {
		return
	}
	trimmedChatID := strings.TrimSpace(chatID)
	if trimmedChatID == "" {
		return
	}

	memberIDs, err := h.repo.ListGlobalUserChatMemberIDs(ctx, trimmedChatID)
	if err != nil || len(memberIDs) == 0 {
		return
	}

	actorUserID := uuid.Nil
	if sender := msg.GetSender(); sender != nil {
		if parsed, parseErr := uuid.Parse(strings.TrimSpace(sender.GetUserId())); parseErr == nil {
			actorUserID = parsed
		}
	}

	h.notifier.NotifyRecentGlobalUserChatUpdated(trimmedChatID, actorUserID, memberIDs)
}

func (h *Handler) resolvePGID(ctx context.Context, chatType domain.ChatType, externalParentID, chatID string) (uuid.UUID, LinkType, error) {
	linkType, err := linkTypeFromChatType(chatType)
	if err != nil {
		return uuid.Nil, "", err
	}
	trimmedChatID := strings.TrimSpace(chatID)
	if chatType == domain.ChatTypeUser && trimmedChatID != "" {
		if parsed, err := uuid.Parse(trimmedChatID); err == nil {
			return parsed, linkType, nil
		}
	}

	trimmedParent := strings.TrimSpace(externalParentID)
	if trimmedParent != "" {
		if parsed, err := uuid.Parse(trimmedParent); err == nil {
			return parsed, linkType, nil
		}
	}

	if h.repo != nil {
		link, err := h.repo.GetChatLink(ctx, trimmedChatID)
		if err != nil {
			return uuid.Nil, "", err
		}
		if link != nil {
			switch chatType {
			case domain.ChatTypeProject:
				return link.ProjectID, linkType, nil
			case domain.ChatTypeKanban:
				if link.BoardID != nil {
					return *link.BoardID, linkType, nil
				}
			case domain.ChatTypeTask:
				if link.TaskID != nil {
					return *link.TaskID, linkType, nil
				}
			}
		}
	}

	if trimmedChatID != "" {
		switch chatType {
		case domain.ChatTypeProject, domain.ChatTypeKanban, domain.ChatTypeTask:
			if parsed, err := uuid.Parse(trimmedChatID); err == nil {
				return parsed, linkType, nil
			}
		}
	}

	return uuid.Nil, "", fmt.Errorf("unable to resolve chat %s (%s)", chatID, chatType)
}

func chatTypeFromProto(t chatv1.ChatType) (domain.ChatType, error) {
	switch t {
	case chatv1.ChatType_CHAT_TYPE_PROJECT:
		return domain.ChatTypeProject, nil
	case chatv1.ChatType_CHAT_TYPE_KANBAN:
		return domain.ChatTypeKanban, nil
	case chatv1.ChatType_CHAT_TYPE_TASK:
		return domain.ChatTypeTask, nil
	case chatv1.ChatType_CHAT_TYPE_USER:
		return domain.ChatTypeUser, nil
	default:
		return "", fmt.Errorf("unknown chat type: %v", t)
	}
}

func linkTypeFromChatType(t domain.ChatType) (LinkType, error) {
	switch t {
	case domain.ChatTypeProject:
		return LinkTypeProject, nil
	case domain.ChatTypeKanban:
		return LinkTypeKanban, nil
	case domain.ChatTypeTask:
		return LinkTypeTask, nil
	case domain.ChatTypeUser:
		return LinkTypeUser, nil
	default:
		return "", fmt.Errorf("unknown chat type: %s", t)
	}
}

func membersFromProto(members []*chatv1.ChatMember) []MemberSnapshot {
	if len(members) == 0 {
		return nil
	}
	out := make([]MemberSnapshot, 0, len(members))
	for _, m := range members {
		if m == nil {
			continue
		}
		out = append(out, MemberSnapshot{
			UserID:      strings.TrimSpace(m.GetUserId()),
			Role:        strings.TrimSpace(m.GetRole()),
			DisplayName: strings.TrimSpace(m.GetDisplayName()),
			AvatarURL:   strings.TrimSpace(m.GetAvatarUrl()),
		})
	}
	return out
}

func toMessageSnapshot(chatType domain.ChatType, event *chateventv1.ChatEvent, msg *chatv1.ChatMessage) MessageSnapshot {
	editedAt := time.Now().UTC()
	if msg != nil && msg.GetEditedAt() != nil {
		if ts := msg.GetEditedAt().AsTime(); !ts.IsZero() {
			editedAt = ts
		}
	} else if event != nil && event.GetOccurredAt() != nil {
		if ts := event.GetOccurredAt().AsTime(); !ts.IsZero() {
			editedAt = ts
		}
	}

	snapshot := MessageSnapshot{
		MessageID: strings.TrimSpace(msg.GetMessageId()),
		ChatID:    strings.TrimSpace(msg.GetChatId()),
		ChatType:  string(chatType),
		EditedAt:  editedAt.UTC().Format(time.RFC3339Nano),
		Content:   strings.TrimSpace(msg.GetContent()),
		Status:    strings.TrimSpace(msg.GetStatus()),
	}

	sender := msg.GetSender()
	if sender != nil {
		snapshot.Sender = MemberSnapshot{
			UserID:      strings.TrimSpace(sender.GetUserId()),
			Role:        strings.TrimSpace(sender.GetRole()),
			DisplayName: strings.TrimSpace(sender.GetDisplayName()),
			AvatarURL:   strings.TrimSpace(sender.GetAvatarUrl()),
		}
	}

	if msg.GetAttributes() != nil {
		snapshot.Attributes = msg.GetAttributes()
	}

	if snapshot.ChatID == "" {
		snapshot.ChatID = strings.TrimSpace(event.GetChatId())
	}

	return snapshot
}
