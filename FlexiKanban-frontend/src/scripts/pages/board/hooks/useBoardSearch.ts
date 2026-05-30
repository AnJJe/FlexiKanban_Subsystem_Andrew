/**
 * @module UseBoardSearch
 * @description Локальный хук server/deep search для страницы доски.
 */

import { useEffect, useRef, useState } from 'react';
import { tasksApi as globalTasksApi } from '../../../api/tasks';
import type { KanbanTask, SearchTasksRequest } from '../types/board';

/** Параметры локального search-хука страницы доски. */
export interface UseBoardSearchParams {
    /** Идентификатор проекта текущей доски. */
    projectId?: string;
    /** Идентификатор текущей доски. */
    boardId?: string;
}

/** Результат локального search-хука страницы доски. */
export interface UseBoardSearchResult {
    /** Текущее значение поисковой строки. */
    searchQuery: string;
    /** Изменяет текст поисковой строки. */
    setSearchQuery: (query: string) => void;
    /** Активный режим поиска. */
    searchMode: 'level' | 'deep';
    /** Изменяет режим поиска. */
    setSearchMode: (mode: 'level' | 'deep') => void;
    /** Результаты серверного поиска. */
    searchedTasks: KanbanTask[];
    /** Общее число найденных задач. */
    searchTotal: number;
    /** Признак активного запроса поиска. */
    searchLoading: boolean;
    /** Есть ли сейчас активные серверные фильтры поиска. */
    isServerSearchActive: boolean;
}

/**
 * Управляет server/deep search на странице доски.
 * @param params - Параметры текущего маршрута доски
 * @returns Состояние поиска и обработчики его изменения
 */
export function useBoardSearch({
    projectId,
    boardId,
}: UseBoardSearchParams): UseBoardSearchResult {
    const [searchQuery, setSearchQuery] = useState('');
    const [searchPayload, setSearchPayload] = useState<SearchTasksRequest>({});
    const [searchedTasks, setSearchedTasks] = useState<KanbanTask[]>([]);
    const [searchTotal, setSearchTotal] = useState(0);
    const [searchLoading, setSearchLoading] = useState(false);
    const [searchMode, setSearchMode] = useState<'level' | 'deep'>('level');
    const searchVersionRef = useRef(0);

    useEffect(() => () => {
        searchVersionRef.current += 1;
    }, [projectId, boardId]);

    const isServerSearchActive = Boolean(
        searchPayload.query ||
        searchPayload.column_id ||
        searchPayload.column_ids?.length ||
        searchPayload.priority ||
        searchPayload.sprint_id ||
        searchPayload.assignee_id ||
        searchPayload.reviewer_id ||
        searchPayload.favorite !== undefined ||
        searchPayload.done !== undefined ||
        (searchPayload.mode && searchPayload.mode !== 'level')
    );

    useEffect(() => {
        if (!isServerSearchActive || !projectId || !boardId) {
            setSearchedTasks([]);
            setSearchTotal(0);
            setSearchLoading(false);
            return;
        }

        setSearchLoading(true);
        searchVersionRef.current += 1;
        const version = searchVersionRef.current;

        const timer = setTimeout(async () => {
            try {
                const result = await globalTasksApi.searchTasks(projectId, boardId, searchPayload);

                if (searchVersionRef.current !== version) {
                    return;
                }

                setSearchedTasks(result.tasks);
                setSearchTotal(result.total);
            } catch {
                if (searchVersionRef.current !== version) {
                    return;
                }

                setSearchedTasks([]);
                setSearchTotal(0);
            } finally {
                if (searchVersionRef.current === version) {
                    setSearchLoading(false);
                }
            }
        }, 300);

        return () => clearTimeout(timer);
    }, [isServerSearchActive, searchPayload, projectId, boardId]);

    useEffect(() => {
        const trimmedQuery = searchQuery.trim();

        setSearchPayload((prev) => {
            const nextQuery = trimmedQuery || undefined;

            if (prev.query === nextQuery && prev.mode === searchMode) {
                return prev;
            }

            return {
                ...prev,
                query: nextQuery,
                mode: searchMode,
            };
        });
    }, [searchQuery, searchMode]);

    return {
        searchQuery,
        setSearchQuery,
        searchMode,
        setSearchMode,
        searchedTasks,
        searchTotal,
        searchLoading,
        isServerSearchActive,
    };
}
