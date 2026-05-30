/**
 * @module UseBoardDnd
 * @description Локальный хук drag-and-drop сценариев страницы доски.
 */

import { useCallback, useEffect, useRef, useState } from 'react';
import type { Dispatch, SetStateAction } from 'react';
import type { DragEndEvent, DragOverEvent, DragStartEvent } from '@dnd-kit/core';
import { columnsApi } from '../api/columnsApi';
import {
    reorderColumnsForDrag,
    reorderTasksForDrag,
} from '../utils/boardDnd';
import { tasksApi as globalTasksApi } from '../../../api/tasks';
import type { ToastContextValue } from '../../../context/toast-context';
import type { KanbanColumn, KanbanTask } from '../types/board';

/** Параметры локального DnD-хука страницы доски. */
export interface UseBoardDndParams {
    /** Идентификатор проекта текущей доски. */
    projectId?: string;
    /** Идентификатор текущей доски. */
    boardId?: string;
    /** Текущий список колонок доски. */
    columns: KanbanColumn[];
    /** Текущий список задач доски. */
    tasks: KanbanTask[];
    /** Устанавливает следующее состояние колонок. */
    setColumns: Dispatch<SetStateAction<KanbanColumn[]>>;
    /** Устанавливает следующее состояние задач. */
    setTasks: Dispatch<SetStateAction<KanbanTask[]>>;
    /** Показывает глобальные toast-уведомления. */
    addToast: ToastContextValue['addToast'];
    /** Перезагружает данные доски после неудачного optimistic update. */
    reloadBoardData: () => Promise<void>;
}

/** Результат локального DnD-хука страницы доски. */
export interface UseBoardDndResult {
    /** Идентификатор активной перетаскиваемой задачи. */
    activeTaskId: string | null;
    /** Идентификатор активной перетаскиваемой колонки. */
    activeColumnId: string | null;
    /** Идентификатор колонки с краткой подсветкой после успешного drop. */
    recentlyDroppedColumnId: string | null;
    /** Запускает DnD-сценарий при начале перетаскивания. */
    handleDragStart: (event: DragStartEvent) => void;
    /** Обновляет optimistic состояние в процессе перетаскивания. */
    handleDragOver: (event: DragOverEvent) => void;
    /** Завершает DnD-сценарий и синхронизирует его с сервером. */
    handleDragEnd: (event: DragEndEvent) => Promise<void>;
}

/**
 * Управляет drag-and-drop колонок и задач на странице доски.
 * @param params - Параметры текущего board-состояния и API синхронизации
 * @returns Идентификаторы активных элементов и DnD-обработчики
 */
export function useBoardDnd({
    projectId,
    boardId,
    columns,
    tasks,
    setColumns,
    setTasks,
    addToast,
    reloadBoardData,
}: UseBoardDndParams): UseBoardDndResult {
    const [activeTaskId, setActiveTaskId] = useState<string | null>(null);
    const [activeColumnId, setActiveColumnId] = useState<string | null>(null);
    const [recentlyDroppedColumnId, setRecentlyDroppedColumnId] = useState<string | null>(null);

    const columnsBeforeDragRef = useRef<KanbanColumn[] | null>(null);
    const columnsLiveRef = useRef<KanbanColumn[]>([]);
    const tasksBeforeDragRef = useRef<KanbanTask[] | null>(null);
    const droppedColumnTimerRef = useRef<ReturnType<typeof setTimeout> | null>(null);
    // Последняя пара (active, over), обработанная в handleDragOver.
    // Нужна, чтобы не запускать дорогой reorder на каждый пиксель движения,
    // когда реальная drop-цель не изменилась.
    const lastOverPairRef = useRef<{ active: string; over: string } | null>(null);

    /**
     * Кратко подсвечивает успешно перемещенную колонку.
     * @param columnId - Идентификатор колонки для подсветки или `null`
     */
    const markRecentlyDroppedColumn = useCallback((columnId: string | null) => {
        if (droppedColumnTimerRef.current) {
            clearTimeout(droppedColumnTimerRef.current);
            droppedColumnTimerRef.current = null;
        }

        setRecentlyDroppedColumnId(columnId);

        if (columnId) {
            droppedColumnTimerRef.current = setTimeout(() => {
                setRecentlyDroppedColumnId(null);
                droppedColumnTimerRef.current = null;
            }, 220);
        }
    }, []);

    useEffect(() => {
        columnsLiveRef.current = columns;
    }, [columns]);

    useEffect(() => () => {
        if (droppedColumnTimerRef.current) {
            clearTimeout(droppedColumnTimerRef.current);
        }
    }, []);

    /**
     * Запоминает исходное состояние до начала DnD.
     * @param event - Событие начала перетаскивания
     */
    const handleDragStart = useCallback((event: DragStartEvent) => {
        lastOverPairRef.current = null;
        // Определяем тип перетаскиваемого элемента: колонка или задача.
        if (event.active.data.current?.type === 'column') {
            columnsBeforeDragRef.current = columns;
            markRecentlyDroppedColumn(null);
            setActiveColumnId(event.active.id as string);
            return;
        }

        tasksBeforeDragRef.current = tasks;
        setActiveTaskId(event.active.id as string);
    }, [columns, tasks, markRecentlyDroppedColumn]);

    /**
     * Обновляет optimistic порядок элементов во время drag-over.
     * @param event - Событие перемещения над drop-целью
     */
    const handleDragOver = useCallback((event: DragOverEvent) => {
        const { active, over } = event;
        if (!over) {
            lastOverPairRef.current = null;
            return;
        }

        const activeId = active.id as string;
        const overId = over.id as string;

        // Пропускаем тик, если drop-цель не изменилась с прошлого раза:
        // иначе reorder запускается на каждый пиксель движения мыши.
        const lastPair = lastOverPairRef.current;
        if (lastPair && lastPair.active === activeId && lastPair.over === overId) {
            return;
        }
        lastOverPairRef.current = { active: activeId, over: overId };

        if (active.data.current?.type === 'column') {
            setColumns((prev) => {
                const next = reorderColumnsForDrag(prev, activeId, overId);
                columnsLiveRef.current = next;
                return next;
            });
            return;
        }

        setTasks((prev) => reorderTasksForDrag(columns, prev, activeId, overId));
    }, [columns, setColumns, setTasks]);

    /**
     * Завершает DnD и синхронизирует серверный порядок колонок или задач.
     * @param event - Событие завершения перетаскивания
     * @returns Promise завершения серверной синхронизации
     */
    const handleDragEnd = useCallback(async (event: DragEndEvent) => {
        const { active, over } = event;
        lastOverPairRef.current = null;

        if (active.data.current?.type === 'column') {
            setActiveColumnId(null);
            const previousColumns = columnsBeforeDragRef.current;
            columnsBeforeDragRef.current = null;

            if (!over || !projectId || !boardId) {
                markRecentlyDroppedColumn(null);
                if (previousColumns) {
                    columnsLiveRef.current = previousColumns;
                    setColumns(previousColumns);
                }
                return;
            }

            let targetColId = over.id as string;
            if (!columns.some((column) => column.id === targetColId)) {
                const overTask = tasks.find((task) => task.id === targetColId);
                if (overTask) {
                    targetColId = overTask.column_id;
                } else {
                    return;
                }
            }

            const currentColumns = columnsLiveRef.current;
            const previousOrder = previousColumns?.map((column) => column.id).join(',');
            const nextOrder = currentColumns.map((column) => column.id).join(',');

            if (!currentColumns.length || previousOrder === nextOrder) {
                markRecentlyDroppedColumn(null);
                return;
            }

            // Подсветку оставляем только при реальном изменении порядка колонок.
            void targetColId;
            markRecentlyDroppedColumn(active.id as string);

            try {
                await columnsApi.reorderColumns(projectId, boardId, {
                    column_ids: currentColumns.map((column) => column.id),
                });
            } catch {
                markRecentlyDroppedColumn(null);
                if (previousColumns) {
                    columnsLiveRef.current = previousColumns;
                    setColumns(previousColumns);
                }
                addToast('Ошибка перестановки колонок', 'error');
                void reloadBoardData();
            }
            return;
        }

        setActiveTaskId(null);
        const previousTasks = tasksBeforeDragRef.current;
        tasksBeforeDragRef.current = null;

        if (!over || !projectId || !boardId) {
            if (previousTasks) {
                setTasks(previousTasks);
            }
            return;
        }

        const reorderedTasks = reorderTasksForDrag(columns, tasks, active.id as string, over.id as string);
        setTasks(reorderedTasks);

        const activeTask = reorderedTasks.find((task) => task.id === active.id);
        if (!activeTask) {
            if (previousTasks) {
                setTasks(previousTasks);
            }
            return;
        }

        const orderedIds = reorderedTasks
            .filter((task) => task.column_id === activeTask.column_id)
            .sort((left, right) => left.position - right.position)
            .map((task) => task.id);

        try {
            await globalTasksApi.moveTask(projectId, boardId, activeTask.id, {
                to_column_id: activeTask.column_id,
                position: activeTask.position,
                ordered_ids: orderedIds,
            });
        } catch {
            if (previousTasks) {
                setTasks(previousTasks);
            }
            addToast('Ошибка перемещения задачи', 'error');
            void reloadBoardData();
        }
    }, [
        addToast,
        boardId,
        columns,
        markRecentlyDroppedColumn,
        projectId,
        reloadBoardData,
        setColumns,
        setTasks,
        tasks,
    ]);

    return {
        activeTaskId,
        activeColumnId,
        recentlyDroppedColumnId,
        handleDragStart,
        handleDragOver,
        handleDragEnd,
    };
}
