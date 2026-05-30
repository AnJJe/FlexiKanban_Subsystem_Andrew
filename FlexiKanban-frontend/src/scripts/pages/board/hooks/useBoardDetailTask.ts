/**
 * @module UseBoardDetailTask
 * @description Локальный хук управления detail-task модалкой страницы доски.
 */

import { useCallback, useEffect, useRef, useState } from 'react';
import { tasksApi as globalTasksApi } from '../../../api/tasks';
import type { ToastContextValue } from '../../../context/toast-context';
import type { KanbanTask } from '../types/board';

/** Параметры локального detail-task хука страницы доски. */
export interface UseBoardDetailTaskParams {
    /** Идентификатор проекта текущей доски. */
    projectId?: string;
    /** Идентификатор текущей доски. */
    boardId?: string;
    /** Функция показа глобальных toast-уведомлений. */
    addToast: ToastContextValue['addToast'];
}

/** Результат локального detail-task хука страницы доски. */
export interface UseBoardDetailTaskResult {
    /** Открытая задача в модальном окне. */
    detailTask: KanbanTask | null;
    /** Признак догрузки расширенных данных задачи. */
    detailTaskLoading: boolean;
    /** Открывает задачу или закрывает модальное окно. */
    setDetailTask: (task: KanbanTask | null) => void;
    /** Локально сливает патч в уже открытую задачу. */
    mergeDetailTask: (taskId: string, patch: Partial<KanbanTask>) => void;
    /** Закрывает detail-task, если была удалена именно открытая задача. */
    clearDetailTaskById: (taskId: string) => void;
}

/**
 * Управляет состоянием detail-task модалки и догрузкой полной карточки задачи.
 * @param params - Параметры текущего маршрута и toast API
 * @returns Состояние detail-task и локальные обработчики синхронизации
 */
export function useBoardDetailTask({
    projectId,
    boardId,
    addToast,
}: UseBoardDetailTaskParams): UseBoardDetailTaskResult {
    const [detailTask, setDetailTaskState] = useState<KanbanTask | null>(null);
    const [detailTaskLoading, setDetailTaskLoading] = useState(false);
    const detailTaskRequestIdRef = useRef(0);

    useEffect(() => () => {
        detailTaskRequestIdRef.current += 1;
    }, [projectId, boardId]);

    const clearDetailTaskById = useCallback((taskId: string) => {
        detailTaskRequestIdRef.current += 1;
        setDetailTaskLoading(false);
        setDetailTaskState((prev) => (prev?.id === taskId ? null : prev));
    }, []);

    const mergeDetailTask = useCallback((taskId: string, patch: Partial<KanbanTask>) => {
        setDetailTaskState((prev) => (prev?.id === taskId ? { ...prev, ...patch } : prev));
    }, []);

    const setDetailTask = useCallback((task: KanbanTask | null) => {
        detailTaskRequestIdRef.current += 1;
        const requestId = detailTaskRequestIdRef.current;

        if (!task) {
            setDetailTaskLoading(false);
            setDetailTaskState(null);
            return;
        }

        setDetailTaskState(task);

        if (!projectId || !boardId) {
            setDetailTaskLoading(false);
            return;
        }

        setDetailTaskLoading(true);

        void globalTasksApi.getTask(projectId, boardId, task.id)
            .then((detailedTask) => {
                if (detailTaskRequestIdRef.current !== requestId) {
                    return;
                }

                setDetailTaskState((prev) => ({
                    ...(prev ?? task),
                    ...detailedTask,
                }));
            })
            .catch((error) => {
                if (detailTaskRequestIdRef.current !== requestId) {
                    return;
                }

                console.error('Ошибка загрузки расширенных данных задачи', error);
                addToast('Не удалось загрузить расширенные данные задачи', 'error');
            })
            .finally(() => {
                if (detailTaskRequestIdRef.current === requestId) {
                    setDetailTaskLoading(false);
                }
            });
    }, [projectId, boardId, addToast]);

    return {
        detailTask,
        detailTaskLoading,
        setDetailTask,
        mergeDetailTask,
        clearDetailTaskById,
    };
}
