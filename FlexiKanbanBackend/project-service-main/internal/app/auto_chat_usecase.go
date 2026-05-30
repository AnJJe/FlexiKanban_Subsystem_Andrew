package app

import (
	"context"
	"errors"
	"fmt"
	"strings"
	"time"

	"github.com/google/uuid"
	"project-service-main/internal/domain"
	"project-service-main/internal/ports"
)

// AutoChatUseCase provisions scope chats in chat-service and persists chat links.
type AutoChatUseCase struct {
	access      *AccessUseCase
	projectRepo ports.ProjectRepository
	boardRepo   ports.BoardRepository
	taskRepo    ports.TaskRepository
	chatLinks   ports.ChatLinkRepository
	provisioner ports.ChatProvisioner
}

// NewAutoChatUseCase constructs an auto chat provisioner usecase.
func NewAutoChatUseCase(
	access *AccessUseCase,
	projectRepo ports.ProjectRepository,
	boardRepo ports.BoardRepository,
	taskRepo ports.TaskRepository,
	chatLinks ports.ChatLinkRepository,
	provisioner ports.ChatProvisioner,
) *AutoChatUseCase {
	if access == nil || projectRepo == nil || boardRepo == nil || taskRepo == nil || chatLinks == nil || provisioner == nil {
		return nil
	}
	return &AutoChatUseCase{
		access:      access,
		projectRepo: projectRepo,
		boardRepo:   boardRepo,
		taskRepo:    taskRepo,
		chatLinks:   chatLinks,
		provisioner: provisioner,
	}
}

func (uc *AutoChatUseCase) EnsureProjectChat(ctx context.Context, projectID, userID uuid.UUID) (*domain.ChatLink, error) {
	if uc == nil {
		return nil, domain.ErrInternal
	}
	if err := uc.access.EnsureProjectAccess(ctx, projectID, userID); err != nil {
		return nil, err
	}

	return uc.ensureScopeChat(ctx, createScopeChatInput{
		userID:    userID,
		projectID: projectID,
		chatID:    projectID.String(),
		chatType:  domain.ChatTypeProject,
		loadMeta: func(ctx context.Context) (string, string, error) {
			project, err := uc.projectRepo.GetByID(ctx, projectID, userID)
			if err != nil {
				return "", "", err
			}
			return project.Title, stringPtrValue(project.AvatarURL), nil
		},
	})
}

func (uc *AutoChatUseCase) EnsureBoardChat(ctx context.Context, projectID, boardID, userID uuid.UUID) (*domain.ChatLink, error) {
	if uc == nil {
		return nil, domain.ErrInternal
	}
	if err := uc.access.EnsureBoardAccess(ctx, projectID, boardID, userID); err != nil {
		return nil, err
	}

	return uc.ensureScopeChat(ctx, createScopeChatInput{
		userID:    userID,
		projectID: projectID,
		boardID:   &boardID,
		chatID:    boardID.String(),
		chatType:  domain.ChatTypeKanban,
		loadMeta: func(ctx context.Context) (string, string, error) {
			board, err := uc.boardRepo.GetBoardByID(ctx, boardID, projectID, userID)
			if err != nil {
				return "", "", err
			}
			return board.Title, "", nil
		},
	})
}

func (uc *AutoChatUseCase) EnsureTaskChat(ctx context.Context, projectID, boardID, taskID, userID uuid.UUID) (*domain.ChatLink, error) {
	if uc == nil {
		return nil, domain.ErrInternal
	}
	if err := uc.access.EnsureTaskAccess(ctx, projectID, boardID, taskID, userID); err != nil {
		return nil, err
	}

	return uc.ensureScopeChat(ctx, createScopeChatInput{
		userID:    userID,
		projectID: projectID,
		boardID:   &boardID,
		taskID:    &taskID,
		chatID:    taskID.String(),
		chatType:  domain.ChatTypeTask,
		loadMeta: func(ctx context.Context) (string, string, error) {
			task, err := uc.taskRepo.GetTaskByID(ctx, taskID, boardID, projectID, userID)
			if err != nil {
				return "", "", err
			}
			return task.Title, "", nil
		},
	})
}

func (uc *AutoChatUseCase) EnsureChatByID(ctx context.Context, projectID uuid.UUID, chatID string, userID uuid.UUID) (*domain.ChatLink, error) {
	if uc == nil {
		return nil, domain.ErrInternal
	}
	if projectID == uuid.Nil || userID == uuid.Nil {
		return nil, domain.ErrInvalidInput
	}

	trimmedChatID := strings.TrimSpace(chatID)
	if trimmedChatID == "" {
		return nil, domain.ErrInvalidChatID
	}

	parsedChatID, err := uuid.Parse(trimmedChatID)
	if err != nil {
		return nil, domain.ErrNotFound
	}

	if parsedChatID == projectID {
		return uc.EnsureProjectChat(ctx, projectID, userID)
	}

	board, err := uc.boardRepo.GetBoardByID(ctx, parsedChatID, projectID, userID)
	if err == nil && board != nil {
		return uc.EnsureBoardChat(ctx, projectID, parsedChatID, userID)
	}
	if err != nil && !errors.Is(err, domain.ErrNotFound) {
		return nil, err
	}

	boards, err := uc.boardRepo.ListBoardsByProject(ctx, projectID, userID)
	if err != nil {
		return nil, err
	}
	for _, board := range boards {
		if board == nil || board.ID == uuid.Nil {
			continue
		}
		task, err := uc.taskRepo.GetTaskByID(ctx, parsedChatID, board.ID, projectID, userID)
		if err == nil && task != nil {
			return uc.EnsureTaskChat(ctx, projectID, board.ID, parsedChatID, userID)
		}
		if err != nil && !errors.Is(err, domain.ErrNotFound) {
			return nil, err
		}
	}

	return nil, domain.ErrNotFound
}

type createScopeChatInput struct {
	userID    uuid.UUID
	projectID uuid.UUID
	boardID   *uuid.UUID
	taskID    *uuid.UUID
	chatID    string
	chatType  domain.ChatType
	loadMeta  func(context.Context) (title string, avatarURL string, err error)
}

func (uc *AutoChatUseCase) ensureScopeChat(ctx context.Context, input createScopeChatInput) (*domain.ChatLink, error) {
	if existing, err := uc.chatLinks.GetByScopeForUser(ctx, input.chatType, input.projectID, input.boardID, input.taskID, input.userID); err == nil {
		return existing, nil
	} else if !errors.Is(err, domain.ErrNotFound) {
		return nil, err
	}

	var link *domain.ChatLink
	err := uc.chatLinks.WithScopeLock(ctx, buildChatScopeKey(input.chatType, input.projectID, input.boardID, input.taskID), func(ctx context.Context) error {
		existing, err := uc.chatLinks.GetByScopeForUser(ctx, input.chatType, input.projectID, input.boardID, input.taskID, input.userID)
		if err == nil {
			link = existing
			return nil
		}
		if !errors.Is(err, domain.ErrNotFound) {
			return err
		}

		title, avatarURL, err := input.loadMeta(ctx)
		if err != nil {
			return err
		}
		return uc.createScopeChat(ctx, input, title, avatarURL, &link)
	})
	if err != nil {
		return nil, err
	}
	return link, nil
}

func (uc *AutoChatUseCase) createScopeChat(ctx context.Context, input createScopeChatInput, title string, avatarURL string, out **domain.ChatLink) error {
	if err := uc.provisioner.CreateChat(ctx, ports.CreateChatInput{
		ChatID:           input.chatID,
		ChatType:         input.chatType,
		ExternalParentID: input.chatID,
		Title:            title,
		AvatarURL:        avatarURL,
	}); err != nil && !errors.Is(err, domain.ErrAlreadyExists) {
		return err
	}

	link := &domain.ChatLink{
		ID:        uuid.New(),
		ChatID:    input.chatID,
		ChatType:  input.chatType,
		ProjectID: input.projectID,
		BoardID:   input.boardID,
		TaskID:    input.taskID,
		CreatedBy: input.userID,
		CreatedAt: time.Now().UTC(),
	}
	if err := uc.chatLinks.Create(ctx, link); err != nil {
		if errors.Is(err, domain.ErrAlreadyExists) {
			existing, getErr := uc.chatLinks.GetByScopeForUser(ctx, input.chatType, input.projectID, input.boardID, input.taskID, input.userID)
			if getErr != nil {
				return getErr
			}
			*out = existing
			return nil
		}
		return err
	}
	*out = link
	return nil
}

func stringPtrValue(value *string) string {
	if value == nil {
		return ""
	}
	return *value
}

func buildChatScopeKey(chatType domain.ChatType, projectID uuid.UUID, boardID, taskID *uuid.UUID) string {
	switch chatType {
	case domain.ChatTypeProject:
		return fmt.Sprintf("project:%s", projectID)
	case domain.ChatTypeKanban:
		if boardID == nil {
			return fmt.Sprintf("kanban:%s:<nil>", projectID)
		}
		return fmt.Sprintf("kanban:%s:%s", projectID, *boardID)
	case domain.ChatTypeTask:
		if boardID == nil || taskID == nil {
			return fmt.Sprintf("task:%s:<nil>:<nil>", projectID)
		}
		return fmt.Sprintf("task:%s:%s:%s", projectID, *boardID, *taskID)
	default:
		return fmt.Sprintf("%s:%s", chatType, projectID)
	}
}
