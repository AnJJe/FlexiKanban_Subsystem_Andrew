/**
 * @module HooksUseboard
 * @description Presenter-хук страницы канбан-доски.
 */

import { useCallback, useMemo, useRef, useState } from 'react';
import { useNavigate, useParams, useSearchParams } from 'react-router-dom';
import {
    PointerSensor,
    useSensor,
    useSensors,
} from '@dnd-kit/core';
import type { KanbanTask } from '../types/board';
import { useToast } from '../../../context/useToast';
import { useAuth } from '../../../context/useAuth';
import { useBoardSearch } from './useBoardSearch';
import { useBoardDetailTask } from './useBoardDetailTask';
import { useBoardNavigation } from './useBoardNavigation';
import { useBoardDnd } from './useBoardDnd';
import { useBoardData } from './useBoardData';
import { useBoardColumnActions } from './useBoardColumnActions';
import { useBoardTaskActions } from './useBoardTaskActions';
import { useBoardFileActions } from './useBoardFileActions';

// Стабильная ссылка для колонок без задач: экономит рендеры KanbanColumn
const EMPTY_TASKS: KanbanTask[] = [];

/**
 * Управляет пользовательскими сценариями страницы доски и собирает view-model для view-компонента.
 * @returns Состояние экрана доски и обработчики пользовательских действий
 */
export function useBoardPresenter() {
    const { projectId, boardId } = useParams<{ projectId: string; boardId: string }>();
    const { addToast } = useToast();
    const { user } = useAuth();
    const navigate = useNavigate();
    const [searchParams, setSearchParams] = useSearchParams();
    const [isAddColumnOpen, setIsAddColumnOpen] = useState(false);
    const [addTaskColumnId, setAddTaskColumnId] = useState<string | null>(null);
    const routeHighlightTaskId = searchParams.get('highlightTask');

    const {
        searchQuery,
        setSearchQuery,
        searchMode,
        setSearchMode,
        searchedTasks,
        searchTotal,
        searchLoading,
        isServerSearchActive,
    } = useBoardSearch({
        projectId,
        boardId,
    });
    const {
        detailTask,
        detailTaskLoading,
        setDetailTask,
        mergeDetailTask,
        clearDetailTaskById,
    } = useBoardDetailTask({
        projectId,
        boardId,
        addToast,
    });
    const {
        board,
        columns,
        setColumns,
        tasks,
        setTasks,
        files,
        setFiles,
        projectUsers,
        projectUsersLoading,
        loading,
        error,
        loadData,
        reloadColumnsAndTasks,
    } = useBoardData({
        projectId,
        boardId,
        userId: user?.id,
        addToast,
        navigate,
        clearDetailTaskById,
    });
    const {
        handleGoBack,
        handleNavigateToSubProject,
        handleNavigateToDeepSearchTask,
    } = useBoardNavigation({
        projectId,
        boardId,
        parentProjectId: board?.parent_id,
        searchParams,
        navigate,
        addToast,
    });
    const {
        activeTaskId,
        activeColumnId,
        recentlyDroppedColumnId,
        handleDragStart,
        handleDragOver,
        handleDragEnd,
    } = useBoardDnd({
        projectId,
        boardId,
        columns,
        tasks,
        setColumns,
        setTasks,
        addToast,
        reloadBoardData: loadData,
    });
    const {
        handleCreateColumn,
        handleDeleteColumn,
        handleUpdateColumn,
        handleUpdateColumnColor,
    } = useBoardColumnActions({
        projectId,
        boardId,
        addToast,
        setColumns,
        setTasks,
        reloadBoardData: loadData,
        closeCreateColumnModal: () => setIsAddColumnOpen(false),
    });
    const {
        handleCreateTask,
        handleUpdateTask,
        handleDeleteTask,
        handleSplitTask,
        handleCreateSubProject,
    } = useBoardTaskActions({
        projectId,
        boardId,
        tasks,
        setTasks,
        setDetailTask,
        mergeDetailTask,
        reloadColumnsAndTasks,
        addToast,
        closeCreateTaskModal: () => setAddTaskColumnId(null),
    });
    const {
        handleUploadFile,
        handleDeleteFile,
        handleDownloadFile,
    } = useBoardFileActions({
        projectId,
        boardId,
        setFiles,
        addToast,
    });

    const sensors = useSensors(
        useSensor(PointerSensor, { activationConstraint: { distance: 8 } }),
    );

    /**
     * Удаляет одноразовый query-параметр подсветки после перехода на целевую доску.
     */
    const clearRouteHighlightTask = useCallback(() => {
        if (!routeHighlightTaskId) {
            return;
        }

        const nextSearchParams = new URLSearchParams(searchParams);
        nextSearchParams.delete('highlightTask');
        setSearchParams(nextSearchParams, { replace: true });
    }, [routeHighlightTaskId, searchParams, setSearchParams]);

    // Ref-кэш предыдущей карты позволяет переиспользовать тот же массив задач
    // для колонок, у которых список не изменился ни по составу, ни по порядку.
    // Это сохраняет ссылочную стабильность props и даёт работать React.memo
    // на KanbanColumn/TaskCard во время частых тиков drag-over.
    const tasksByColumnRef = useRef<Map<string, KanbanTask[]>>(new Map());

    /**
     * Карта «columnId -> задачи колонки», пересобираемая только при изменении
     * исходных задач или режима поиска. Для неизменившихся колонок ссылка
     * на массив задач остаётся прежней.
     */
    const tasksByColumn = useMemo(() => {
        // При активном серверном поиске в level mode показываем серверные результаты.
        const source = (isServerSearchActive && searchMode === 'level')
            ? searchedTasks
            : tasks;

        const next = new Map<string, KanbanTask[]>();
        for (const task of source) {
            const bucket = next.get(task.column_id);
            if (bucket) {
                bucket.push(task);
            } else {
                next.set(task.column_id, [task]);
            }
        }

        const prev = tasksByColumnRef.current;
        for (const [columnId, list] of next) {
            list.sort((left, right) => left.position - right.position);
            const prevList = prev.get(columnId);
            // Переиспользуем старый массив, если состав и порядок совпадают
            if (
                prevList &&
                prevList.length === list.length &&
                prevList.every((task, index) => task === list[index])
            ) {
                next.set(columnId, prevList);
            }
        }

        tasksByColumnRef.current = next;
        return next;
    }, [tasks, searchedTasks, isServerSearchActive, searchMode]);

    /**
     * Возвращает задачи выбранной колонки с учетом активного режима поиска.
     * @param columnId - Идентификатор колонки
     * @returns Отсортированный список задач колонки
     */
    const getTasksForColumn = useCallback((columnId: string) => {
        return tasksByColumn.get(columnId) ?? EMPTY_TASKS;
    }, [tasksByColumn]);

    const activeTask = activeTaskId
        ? tasks.find((task) => task.id === activeTaskId) || null
        : null;
    const activeColumn = activeColumnId
        ? columns.find((column) => column.id === activeColumnId) || null
        : null;

    return {
        board,
        columns,
        tasks,
        files,
        projectUsers,
        projectUsersLoading,
        loading,
        error,
        projectId: projectId || '',
        boardId: boardId || '',
        sensors,
        activeTask,
        activeColumn,
        recentlyDroppedColumnId,
        handleDragStart,
        handleDragOver,
        handleDragEnd,
        handleCreateColumn,
        handleDeleteColumn,
        handleUpdateColumn,
        handleUpdateColumnColor,
        isAddColumnOpen,
        setIsAddColumnOpen,
        getTasksForColumn,
        handleCreateTask,
        handleUpdateTask,
        handleDeleteTask,
        handleSplitTask,
        addTaskColumnId,
        setAddTaskColumnId,
        detailTask,
        detailTaskLoading,
        setDetailTask,
        handleUploadFile,
        handleDeleteFile,
        handleDownloadFile,
        searchQuery,
        setSearchQuery,
        searchMode,
        setSearchMode,
        searchedTasks,
        searchTotal,
        searchLoading,
        isServerSearchActive,
        routeHighlightTaskId,
        clearRouteHighlightTask,
        handleGoBack,
        handleCreateSubProject,
        handleNavigateToSubProject,
        handleNavigateToDeepSearchTask,
    };
}
