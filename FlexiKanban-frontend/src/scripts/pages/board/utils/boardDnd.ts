/**
 * @module UtilsBoarddnd
 * @description Модуль страницы приложения.
 */

import { arrayMove } from '@dnd-kit/sortable';
import { KanbanColumn, KanbanTask } from '../types/board';

/**
 * Публичный экспорт sortColumnsByPosition.
 */
export const sortColumnsByPosition = (columns: KanbanColumn[]) => (
    [...columns].sort((left, right) => left.position - right.position)
);

const reindexColumnTasks = (columnTasks: KanbanTask[], columnId: string) => (
    columnTasks.map((task, index) => ({
        ...task,
        column_id: columnId,
        position: index,
    }))
);

/**
 * Публичный экспорт reorderColumnsForDrag.
 */
export const reorderColumnsForDrag = (
    allColumns: KanbanColumn[],
    activeColumnId: string,
    overColumnId: string
) => {
    if (activeColumnId === overColumnId) {
        return allColumns;
    }

    const oldIndex = allColumns.findIndex((column) => column.id === activeColumnId);
    const newIndex = allColumns.findIndex((column) => column.id === overColumnId);

    if (oldIndex === -1 || newIndex === -1 || oldIndex === newIndex) {
        return allColumns;
    }

    return arrayMove(allColumns, oldIndex, newIndex).map((column, index) => ({
        ...column,
        position: index,
    }));
};

/**
 * Публичный экспорт reorderTasksForDrag.
 */
export const reorderTasksForDrag = (
    columns: KanbanColumn[],
    allTasks: KanbanTask[],
    activeTaskId: string,
    overId: string
) => {
    const activeTask = allTasks.find((task) => task.id === activeTaskId);
    if (!activeTask) {
        return allTasks;
    }

    const overTask = allTasks.find((task) => task.id === overId);
    const targetColumnId = overTask
        ? overTask.column_id
        : (columns.some((column) => column.id === overId) ? overId : activeTask.column_id);

    if (!columns.some((column) => column.id === targetColumnId)) {
        return allTasks;
    }

    const sourceColumnId = activeTask.column_id;

    if (overTask && sourceColumnId === targetColumnId) {
        const sourceColumnTasks = allTasks
            .filter((task) => task.column_id === sourceColumnId)
            .sort((left, right) => left.position - right.position);

        const oldIndex = sourceColumnTasks.findIndex((task) => task.id === activeTaskId);
        const newIndex = sourceColumnTasks.findIndex((task) => task.id === overTask.id);

        if (oldIndex === -1 || newIndex === -1 || oldIndex === newIndex) {
            return allTasks;
        }

        const reorderedSourceTasks = reindexColumnTasks(
            arrayMove(sourceColumnTasks, oldIndex, newIndex),
            sourceColumnId
        );
        const updates = new Map(reorderedSourceTasks.map((task) => [task.id, task]));

        return allTasks.map((task) => updates.get(task.id) ?? task);
    }

    if (sourceColumnId === targetColumnId) {
        return allTasks;
    }

    const remainingTasks = allTasks.filter((task) => task.id !== activeTaskId);
    const sourceColumnTasks = remainingTasks
        .filter((task) => task.column_id === sourceColumnId)
        .sort((left, right) => left.position - right.position);
    const targetColumnTasks = remainingTasks
        .filter((task) => task.column_id === targetColumnId)
        .sort((left, right) => left.position - right.position);

    const insertIndex = overTask
        ? targetColumnTasks.findIndex((task) => task.id === overTask.id)
        : targetColumnTasks.length;
    const nextTargetColumnTasks = [...targetColumnTasks];

    nextTargetColumnTasks.splice(
        insertIndex >= 0 ? insertIndex : nextTargetColumnTasks.length,
        0,
        { ...activeTask, column_id: targetColumnId }
    );

    const updates = new Map(
        [
            ...reindexColumnTasks(sourceColumnTasks, sourceColumnId),
            ...reindexColumnTasks(nextTargetColumnTasks, targetColumnId),
        ].map((task) => [task.id, task])
    );

    return allTasks.map((task) => updates.get(task.id) ?? task);
};
