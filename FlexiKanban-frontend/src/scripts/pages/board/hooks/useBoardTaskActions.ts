/**
 * @module UseBoardTaskActions
 * @description Локальный хук CRUD-операций задач, split-flow и подпроектов доски.
 */

import { useCallback } from 'react';
import type { Dispatch, SetStateAction } from 'react';
import { tasksApi as globalTasksApi } from '../../../api/tasks';
import type { ToastContextValue } from '../../../context/toast-context';
import type {
    ApplyTaskSplitPayload,
    CreateTaskRequest,
    KanbanTask,
    UpdateTaskRequest,
} from '../types/board';
import {
    buildSplitCreatePayload,
    buildSplitOrderedIds,
    buildSplitUpdatePayload,
    normalizeSplitDrafts,
} from '../utils/task-split.utils';

/** Параметры локального хука управления задачами доски. */
export interface UseBoardTaskActionsParams {
    /** Идентификатор проекта текущей доски. */
    projectId?: string;
    /** Идентификатор текущей доски. */
    boardId?: string;
    /** Текущий список задач доски. */
    tasks: KanbanTask[];
    /** Сеттер состояния списка задач. */
    setTasks: Dispatch<SetStateAction<KanbanTask[]>>;
    /** Закрывает detail-task модалку или открывает новую задачу. */
    setDetailTask: (task: KanbanTask | null) => void;
    /** Локально сливает patch в detail-task, если он открыт. */
    mergeDetailTask: (taskId: string, patch: Partial<KanbanTask>) => void;
    /** Перезагружает только колонки и задачи после сложных операций. */
    reloadColumnsAndTasks: () => Promise<void>;
    /** Функция показа глобальных toast-уведомлений. */
    addToast: ToastContextValue['addToast'];
    /** Закрывает quick-add модалку после успешного создания задачи. */
    closeCreateTaskModal: () => void;
}

/** Результат локального хука управления задачами доски. */
export interface UseBoardTaskActionsResult {
    /** Создает новую задачу на доске. */
    handleCreateTask: (data: CreateTaskRequest) => Promise<void>;
    /** Обновляет задачу с optimistic update и синхронизацией detail-task. */
    handleUpdateTask: (taskId: string, data: UpdateTaskRequest) => Promise<void>;
    /** Удаляет задачу и закрывает detail-task при необходимости. */
    handleDeleteTask: (taskId: string) => Promise<void>;
    /** Разделяет задачу на несколько новых карточек. */
    handleSplitTask: (payload: ApplyTaskSplitPayload) => Promise<void>;
    /** Создает подпроект для выбранной задачи. */
    handleCreateSubProject: (taskId: string, title: string) => Promise<void>;
}

/**
 * Инкапсулирует операции над задачами текущей доски.
 * @param params - Параметры маршрута, состояние задач и UI callbacks
 * @returns Набор обработчиков для сценариев задач доски
 */
export function useBoardTaskActions({
    projectId,
    boardId,
    tasks,
    setTasks,
    setDetailTask,
    mergeDetailTask,
    reloadColumnsAndTasks,
    addToast,
    closeCreateTaskModal,
}: UseBoardTaskActionsParams): UseBoardTaskActionsResult {
    const handleCreateTask = useCallback(async (data: CreateTaskRequest) => {
        if (!projectId || !boardId) {
            return;
        }

        try {
            const newTask = await globalTasksApi.createTask(projectId, boardId, data);
            setTasks((prev) => [...prev, newTask]);
            closeCreateTaskModal();
            addToast('Задача создана', 'success');
        } catch (error) {
            addToast('Ошибка создания задачи', 'error');
            throw error instanceof Error
                ? error
                : new Error('Не удалось создать задачу');
        }
    }, [projectId, boardId, setTasks, closeCreateTaskModal, addToast]);

    const handleUpdateTask = useCallback(async (taskId: string, data: UpdateTaskRequest) => {
        if (!projectId || !boardId) {
            return;
        }

        const optimisticData = data as Partial<KanbanTask>;
        setTasks((prev) => prev.map((task) => (
            task.id === taskId ? { ...task, ...optimisticData } : task
        )));

        try {
            const updatedTask = await globalTasksApi.updateTask(projectId, boardId, taskId, data);
            setTasks((prev) => prev.map((task) => (
                task.id === taskId ? { ...task, ...updatedTask } : task
            )));
            mergeDetailTask(taskId, {
                ...optimisticData,
                ...updatedTask,
            });
            addToast('Задача обновлена', 'success');
        } catch (error) {
            addToast('Ошибка обновления задачи', 'error');
            void reloadColumnsAndTasks();
            throw error;
        }
    }, [projectId, boardId, setTasks, mergeDetailTask, reloadColumnsAndTasks, addToast]);

    const handleDeleteTask = useCallback(async (taskId: string) => {
        if (!projectId || !boardId) {
            return;
        }

        try {
            await globalTasksApi.deleteTask(projectId, boardId, taskId);
            setTasks((prev) => prev.filter((task) => task.id !== taskId));
            setDetailTask(null);
            addToast('Задача удалена', 'success');
        } catch {
            addToast('Ошибка удаления задачи', 'error');
        }
    }, [projectId, boardId, setTasks, setDetailTask, addToast]);

    const handleSplitTask = useCallback(async ({
        sourceTask,
        baseUpdate,
        drafts,
    }: ApplyTaskSplitPayload) => {
        if (!projectId || !boardId) {
            return;
        }

        const normalizedDrafts = normalizeSplitDrafts(drafts);
        if (normalizedDrafts.length < 2) {
            throw new Error('Для разделения нужны минимум две непустые части задачи.');
        }

        try {
            await globalTasksApi.updateTask(
                projectId,
                boardId,
                sourceTask.id,
                buildSplitUpdatePayload(baseUpdate, normalizedDrafts[0]),
            );

            const createdTasks: KanbanTask[] = [];
            for (const draft of normalizedDrafts.slice(1)) {
                const createdTask = await globalTasksApi.createTask(
                    projectId,
                    boardId,
                    buildSplitCreatePayload(sourceTask, baseUpdate, draft),
                );

                createdTasks.push(createdTask);
            }

            if (createdTasks.length > 0) {
                await globalTasksApi.moveTask(projectId, boardId, sourceTask.id, {
                    to_column_id: sourceTask.column_id,
                    ordered_ids: buildSplitOrderedIds(
                        tasks,
                        sourceTask.column_id,
                        sourceTask.id,
                        createdTasks.map((task) => task.id),
                    ),
                    position: sourceTask.position,
                });
            }

            await reloadColumnsAndTasks();
            addToast(`Задача разделена на ${normalizedDrafts.length} части`, 'success');
        } catch (error) {
            await reloadColumnsAndTasks();
            addToast(
                error instanceof Error
                    ? error.message
                    : 'Ошибка разделения задачи',
                'error',
            );
            throw error;
        }
    }, [projectId, boardId, tasks, reloadColumnsAndTasks, addToast]);

    const handleCreateSubProject = useCallback(async (taskId: string, title: string) => {
        if (!projectId || !boardId) {
            return;
        }

        try {
            const subProject = await globalTasksApi.createTaskSubProject(
                projectId,
                boardId,
                taskId,
                { title },
            );

            // Локально обновляем задачу, чтобы сразу показать привязанный подпроект.
            setTasks((prev) => prev.map((task) => (
                task.id === taskId ? { ...task, sub_project_id: subProject.id } : task
            )));
            mergeDetailTask(taskId, { sub_project_id: subProject.id });
            addToast('Подпроект создан', 'success');
        } catch {
            addToast('Ошибка создания подпроекта', 'error');
            throw new Error('Не удалось создать подпроект');
        }
    }, [projectId, boardId, setTasks, mergeDetailTask, addToast]);

    return {
        handleCreateTask,
        handleUpdateTask,
        handleDeleteTask,
        handleSplitTask,
        handleCreateSubProject,
    };
}
