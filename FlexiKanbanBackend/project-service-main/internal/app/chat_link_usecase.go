package app

import (
	"context"
	"strings"
	"time"

	"github.com/google/uuid"
	"project-service-main/internal/domain"
	"project-service-main/internal/ports"
)

// ChatLinkUseCase manages chat links for project entities.
type ChatLinkUseCase struct {
	access *AccessUseCase
	repo   ports.ChatLinkRepository
}

// NewChatLinkUseCase constructs chat link usecase.
func NewChatLinkUseCase(access *AccessUseCase, repo ports.ChatLinkRepository) *ChatLinkUseCase {
	return &ChatLinkUseCase{access: access, repo: repo}
}

type CreateChatLinkInput struct {
	UserID    uuid.UUID
	ProjectID uuid.UUID
	BoardID   *uuid.UUID
	TaskID    *uuid.UUID
	ChatID    string
	ChatType  string
}

type ListChatLinksInput struct {
	UserID    uuid.UUID
	ProjectID uuid.UUID
	BoardID   *uuid.UUID
	TaskID    *uuid.UUID
}

func (uc *ChatLinkUseCase) CreateLink(ctx context.Context, input CreateChatLinkInput) (*domain.ChatLink, error) {
	if input.UserID == uuid.Nil || input.ProjectID == uuid.Nil {
		return nil, domain.ErrInvalidInput
	}
	chatID := strings.TrimSpace(input.ChatID)
	if chatID == "" {
		return nil, domain.ErrInvalidChatID
	}
	chatType, err := domain.ParseChatType(input.ChatType)
	if err != nil {
		return nil, err
	}
	if chatType == domain.ChatTypeUser {
		return nil, domain.ErrInvalidChatType
	}

	if err := uc.access.EnsureProjectAccess(ctx, input.ProjectID, input.UserID); err != nil {
		return nil, err
	}

	if err := validateChatScope(chatType, input.BoardID, input.TaskID); err != nil {
		return nil, err
	}
	if input.BoardID != nil {
		if err := uc.access.EnsureBoardAccess(ctx, input.ProjectID, *input.BoardID, input.UserID); err != nil {
			return nil, err
		}
	}
	if input.TaskID != nil {
		if err := uc.access.EnsureTaskAccess(ctx, input.ProjectID, *input.BoardID, *input.TaskID, input.UserID); err != nil {
			return nil, err
		}
	}

	link := &domain.ChatLink{
		ID:        uuid.New(),
		ChatID:    chatID,
		ChatType:  chatType,
		ProjectID: input.ProjectID,
		BoardID:   input.BoardID,
		TaskID:    input.TaskID,
		CreatedBy: input.UserID,
		CreatedAt: time.Now().UTC(),
	}
	if err := uc.repo.Create(ctx, link); err != nil {
		return nil, err
	}
	return link, nil
}

func (uc *ChatLinkUseCase) ListLinks(ctx context.Context, input ListChatLinksInput) ([]*domain.ChatLink, error) {
	if input.UserID == uuid.Nil || input.ProjectID == uuid.Nil {
		return nil, domain.ErrInvalidInput
	}
	if input.TaskID != nil && input.BoardID == nil {
		return nil, domain.ErrInvalidInput
	}
	if input.TaskID != nil {
		return uc.repo.ListByTask(ctx, input.ProjectID, *input.BoardID, *input.TaskID, input.UserID)
	}
	if input.BoardID != nil {
		return uc.repo.ListByBoard(ctx, input.ProjectID, *input.BoardID, input.UserID)
	}
	return uc.repo.ListByProject(ctx, input.ProjectID, input.UserID)
}

func (uc *ChatLinkUseCase) GetByChatIDForUser(ctx context.Context, chatID string, userID uuid.UUID) (*domain.ChatLink, error) {
	if userID == uuid.Nil {
		return nil, domain.ErrInvalidInput
	}
	trimmed := strings.TrimSpace(chatID)
	if trimmed == "" {
		return nil, domain.ErrInvalidChatID
	}
	return uc.repo.GetByChatIDForUser(ctx, trimmed, userID)
}

func validateChatScope(chatType domain.ChatType, boardID, taskID *uuid.UUID) error {
	switch chatType {
	case domain.ChatTypeProject:
		if boardID != nil || taskID != nil {
			return domain.ErrInvalidInput
		}
	case domain.ChatTypeKanban:
		if boardID == nil || taskID != nil {
			return domain.ErrInvalidInput
		}
	case domain.ChatTypeTask:
		if boardID == nil || taskID == nil {
			return domain.ErrInvalidInput
		}
	default:
		return domain.ErrInvalidChatType
	}
	return nil
}
