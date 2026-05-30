/**
 * @module UseBoardNavigation
 * @description Локальный хук навигации и deep-search переходов для страницы доски.
 */

import { useCallback, useEffect, useRef } from 'react';
import type { NavigateFunction } from 'react-router-dom';
import { boardsApi as globalBoardsApi } from '../../../api/boards';
import type { ToastContextValue } from '../../../context/toast-context';
import { projectsApi } from '../../projects/api/projects';
import type { KanbanTask } from '../types/board';
import {
    buildBoardNavigationUrl,
    collectNestedProjectIds,
    extractDeepSearchRouteFromPath,
} from '../utils/board-presenter.utils';

/** Параметры локального навигационного хука страницы доски. */
export interface UseBoardNavigationParams {
    /** Идентификатор текущего проекта. */
    projectId?: string;
    /** Идентификатор текущей доски. */
    boardId?: string;
    /** Идентификатор родительского проекта текущей доски, если доска вложенная. */
    parentProjectId?: string | null;
    /** Текущие query-параметры маршрута доски. */
    searchParams: URLSearchParams;
    /** Функция роут-навигации приложения. */
    navigate: NavigateFunction;
    /** Функция показа глобальных toast-уведомлений. */
    addToast: ToastContextValue['addToast'];
}

/** Результат локального навигационного хука страницы доски. */
export interface UseBoardNavigationResult {
    /** Навигация назад с учетом иерархии родительской доски. */
    handleGoBack: () => Promise<void>;
    /** Переход на страницу подпроекта задачи. */
    handleNavigateToSubProject: (subProjectId: string) => void;
    /** Переход к найденной удаленной задаче из deep-поиска. */
    handleNavigateToDeepSearchTask: (task: KanbanTask) => Promise<void>;
}

/**
 * Управляет переходами между досками и подпроектами из страницы board.
 * @param params - Параметры текущего маршрута, board-контекста и toast API
 * @returns Обработчики навигации страницы доски
 */
export function useBoardNavigation({
    projectId,
    boardId,
    parentProjectId,
    searchParams,
    navigate,
    addToast,
}: UseBoardNavigationParams): UseBoardNavigationResult {
    const boardProjectCacheRef = useRef<Map<string, string>>(new Map());

    // Кэшируем текущую доску, чтобы deep-навигация не искала ее повторно.
    useEffect(() => {
        if (projectId && boardId) {
            boardProjectCacheRef.current.set(boardId, projectId);
        }
    }, [projectId, boardId]);

    /**
     * Определяет проект-владелец целевой доски из deep-поиска.
     * @param targetBoardId - Идентификатор целевой доски
     * @returns Идентификатор проекта-владельца или `null`, если найти его не удалось
     */
    const resolveDeepSearchBoardProjectId = useCallback(async (targetBoardId: string): Promise<string | null> => {
        if (!projectId) {
            return null;
        }

        const cachedProjectId = boardProjectCacheRef.current.get(targetBoardId);
        if (cachedProjectId) {
            return cachedProjectId;
        }

        try {
            const projectsResponse = await projectsApi.getAll();
            const allProjects = Array.isArray(projectsResponse.projects)
                ? projectsResponse.projects
                : [];
            const nestedProjectIds = collectNestedProjectIds(projectId, allProjects);
            const boardGroups = await Promise.all(
                nestedProjectIds.map(async (candidateProjectId) => {
                    const { boards } = await globalBoardsApi.getAll(candidateProjectId);
                    return {
                        projectId: candidateProjectId,
                        boards,
                    };
                }),
            );

            for (const boardGroup of boardGroups) {
                for (const board of boardGroup.boards) {
                    boardProjectCacheRef.current.set(board.id, boardGroup.projectId);
                }
            }

            return boardProjectCacheRef.current.get(targetBoardId) ?? null;
        } catch (error) {
            console.error('Ошибка определения проекта целевой доски deep-поиска', error);
            return null;
        }
    }, [projectId]);

    /**
     * Навигация назад с учетом иерархии досок.
     * Приоритеты: 1) URL-параметры -> 2) parent_id из данных доски -> 3) страница проекта.
     * @returns Promise завершения навигационного сценария
     */
    const handleGoBack = useCallback(async () => {
        const parentProject = searchParams.get('parentProject');
        const parentBoard = searchParams.get('parentBoard');

        if (parentProject && parentBoard) {
            navigate(`/projects/${parentProject}/boards/${parentBoard}`);
            return;
        }

        if (parentProjectId) {
            try {
                const { boards } = await globalBoardsApi.getAll(parentProjectId);
                if (boards && boards.length > 0) {
                    navigate(`/projects/${parentProjectId}/boards/${boards[0].id}`);
                } else {
                    navigate(`/projects/${parentProjectId}`);
                }
            } catch {
                navigate(`/projects/${parentProjectId}`);
            }
            return;
        }

        navigate(`/projects/${projectId}`);
    }, [searchParams, parentProjectId, navigate, projectId]);

    /**
     * Переходит на страницу подпроекта задачи.
     * @param subProjectId - Идентификатор подпроекта задачи
     */
    const handleNavigateToSubProject = useCallback((subProjectId: string) => {
        navigate(`/projects/${subProjectId}?parentProject=${projectId}&parentBoard=${boardId}`);
    }, [boardId, navigate, projectId]);

    /**
     * Переходит на точную доску задачи из deep-поиска.
     * Сначала использует backend breadcrumbs (`task.path`), а затем fallback-резолв по `task.board_id`.
     * @param task - Задача из deep-поиска
     * @returns Promise завершения навигационного сценария
     */
    const handleNavigateToDeepSearchTask = useCallback(async (task: KanbanTask) => {
        if (!projectId || !boardId) {
            return;
        }

        const resolvedFromPath = extractDeepSearchRouteFromPath(task.path, boardId);
        if (resolvedFromPath) {
            navigate(
                buildBoardNavigationUrl({
                    projectId: resolvedFromPath.projectId,
                    boardId: resolvedFromPath.boardId,
                    parentProjectId: projectId,
                    parentBoardId: boardId,
                    highlightTaskId: task.id,
                }),
            );
            return;
        }

        const targetProjectId = await resolveDeepSearchBoardProjectId(task.board_id);
        if (!targetProjectId) {
            addToast('Не удалось определить доску задачи из глубокого поиска', 'error');
            return;
        }

        navigate(
            buildBoardNavigationUrl({
                projectId: targetProjectId,
                boardId: task.board_id,
                parentProjectId: projectId,
                parentBoardId: boardId,
                highlightTaskId: task.id,
            }),
        );
    }, [addToast, boardId, navigate, projectId, resolveDeepSearchBoardProjectId]);

    return {
        handleGoBack,
        handleNavigateToSubProject,
        handleNavigateToDeepSearchTask,
    };
}
