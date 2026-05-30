/**
 * @module BoardPresenterUtils
 * @description Чистые утилиты presenter-слоя страницы доски.
 */

import type { Project } from '../../projects/types/project';
import type { KanbanTask } from '../types/board';

/** Параметры построения URL перехода на доску. */
export interface BuildBoardNavigationUrlParams {
    /** Идентификатор целевого проекта. */
    projectId: string;
    /** Идентификатор целевой доски. */
    boardId: string;
    /** Идентификатор родительского проекта для кнопки "назад". */
    parentProjectId: string;
    /** Идентификатор родительской доски для кнопки "назад". */
    parentBoardId: string;
    /** Идентификатор задачи, которую нужно подсветить после перехода. */
    highlightTaskId?: string;
}

/**
 * Формирует заголовок вкладки для страницы доски.
 * @param boardTitle - Название доски
 * @param boardId - Идентификатор доски
 * @returns Текст заголовка документа
 */
export function buildBoardDocumentTitle(boardTitle?: string, boardId?: string): string {
    const normalizedTitle = boardTitle?.trim();

    if (normalizedTitle) {
        return `Доска «${normalizedTitle}»`;
    }

    return boardId ? `Доска ${boardId}` : 'Доска';
}

/**
 * Собирает ID текущего проекта и всех его вложенных подпроектов.
 * @param rootProjectId - Корневой проект, из которого стартует deep-поиск
 * @param projects - Все доступные пользователю проекты
 * @returns Список идентификаторов проектов из поддерева
 */
export function collectNestedProjectIds(rootProjectId: string, projects: Project[]): string[] {
    const projectIds = new Set<string>([rootProjectId]);
    let hasChanges = true;

    while (hasChanges) {
        hasChanges = false;

        for (const project of projects) {
            if (!project.parent_id || projectIds.has(project.id)) {
                continue;
            }

            if (projectIds.has(project.parent_id)) {
                projectIds.add(project.id);
                hasChanges = true;
            }
        }
    }

    return Array.from(projectIds);
}

/**
 * Извлекает точный route к удаленной задаче из backend breadcrumbs deep-поиска.
 * @param path - Иерархический путь задачи из backend
 * @param currentBoardId - Идентификатор текущей доски
 * @returns Пара `projectId/boardId` или `null`, если path недостаточен
 */
export function extractDeepSearchRouteFromPath(
    path: KanbanTask['path'],
    currentBoardId: string,
): { projectId: string; boardId: string } | null {
    if (!path || path.length === 0) {
        return null;
    }

    for (let index = path.length - 1; index >= 0; index -= 1) {
        const node = path[index];
        if (node.kind !== 'board' || !node.id || node.id === currentBoardId) {
            continue;
        }

        for (let projectIndex = index - 1; projectIndex >= 0; projectIndex -= 1) {
            const projectNode = path[projectIndex];
            if (projectNode.kind === 'project' && projectNode.id) {
                return {
                    projectId: projectNode.id,
                    boardId: node.id,
                };
            }
        }
    }

    return null;
}

/**
 * Собирает URL перехода на доску с контекстом родительской доски и подсветкой задачи.
 * @param params - Параметры целевого маршрута
 * @returns Полный URL перехода на доску
 */
export function buildBoardNavigationUrl(params: BuildBoardNavigationUrlParams): string {
    const nextSearchParams = new URLSearchParams({
        parentProject: params.parentProjectId,
        parentBoard: params.parentBoardId,
    });

    if (params.highlightTaskId) {
        nextSearchParams.set('highlightTask', params.highlightTaskId);
    }

    return `/projects/${params.projectId}/boards/${params.boardId}?${nextSearchParams.toString()}`;
}
