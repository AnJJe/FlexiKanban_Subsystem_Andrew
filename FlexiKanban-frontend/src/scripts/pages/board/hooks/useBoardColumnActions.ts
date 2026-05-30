/**
 * @module UseBoardColumnActions
 * @description Локальный хук CRUD-операций над колонками канбан-доски.
 */

import { useCallback } from 'react';
import type { Dispatch, SetStateAction } from 'react';
import type { ToastContextValue } from '../../../context/toast-context';
import { columnsApi } from '../api/columnsApi';
import type { CreateColumnRequest, KanbanColumn, KanbanTask } from '../types/board';

/** Параметры локального хука управления колонками доски. */
export interface UseBoardColumnActionsParams {
    /** Идентификатор проекта текущей доски. */
    projectId?: string;
    /** Идентификатор текущей доски. */
    boardId?: string;
    /** Функция показа глобальных toast-уведомлений. */
    addToast: ToastContextValue['addToast'];
    /** Сеттер состояния списка колонок. */
    setColumns: Dispatch<SetStateAction<KanbanColumn[]>>;
    /** Сеттер состояния списка задач. */
    setTasks: Dispatch<SetStateAction<KanbanTask[]>>;
    /** Полная перезагрузка данных доски для отката optimistic update. */
    reloadBoardData: () => Promise<void>;
    /** Закрывает модалку создания колонки после успешного сохранения. */
    closeCreateColumnModal: () => void;
}

/** Результат локального хука управления колонками доски. */
export interface UseBoardColumnActionsResult {
    /** Создает новую колонку на доске. */
    handleCreateColumn: (data: CreateColumnRequest) => Promise<void>;
    /** Удаляет колонку и локально очищает связанные задачи. */
    handleDeleteColumn: (columnId: string) => Promise<void>;
    /** Обновляет заголовок колонки с optimistic update. */
    handleUpdateColumn: (columnId: string, title: string) => Promise<void>;
    /** Обновляет цвет колонки с optimistic update. */
    handleUpdateColumnColor: (columnId: string, color: Record<string, unknown>) => Promise<void>;
}

/**
 * Инкапсулирует CRUD-операции колонок текущей доски.
 * @param params - Параметры маршрута, setters состояния и callbacks UI
 * @returns Набор обработчиков для работы с колонками
 */
export function useBoardColumnActions({
    projectId,
    boardId,
    addToast,
    setColumns,
    setTasks,
    reloadBoardData,
    closeCreateColumnModal,
}: UseBoardColumnActionsParams): UseBoardColumnActionsResult {
    const handleCreateColumn = useCallback(async (data: CreateColumnRequest) => {
        if (!projectId || !boardId) {
            return;
        }

        try {
            const newColumn = await columnsApi.createColumn(projectId, boardId, data);
            setColumns((prev) => [...prev, newColumn]);
            closeCreateColumnModal();
            addToast('Колонка создана', 'success');
        } catch (error) {
            addToast('Ошибка создания колонки', 'error');
            throw error instanceof Error
                ? error
                : new Error('Не удалось создать колонку');
        }
    }, [projectId, boardId, setColumns, closeCreateColumnModal, addToast]);

    const handleDeleteColumn = useCallback(async (columnId: string) => {
        if (!projectId || !boardId) {
            return;
        }

        try {
            await columnsApi.deleteColumn(projectId, boardId, columnId);
            setColumns((prev) => prev.filter((column) => column.id !== columnId));
            setTasks((prev) => prev.filter((task) => task.column_id !== columnId));
            addToast('Колонка удалена', 'success');
        } catch {
            addToast('Ошибка удаления колонки', 'error');
        }
    }, [projectId, boardId, setColumns, setTasks, addToast]);

    const handleUpdateColumn = useCallback(async (columnId: string, title: string) => {
        if (!projectId || !boardId) {
            return;
        }

        // Показываем новый заголовок сразу, а при ошибке откатываемся через полную перезагрузку данных.
        setColumns((prev) => prev.map((column) => (
            column.id === columnId ? { ...column, title } : column
        )));

        try {
            const updatedColumn = await columnsApi.updateColumn(projectId, boardId, columnId, { title });
            setColumns((prev) => prev.map((column) => (
                column.id === columnId ? { ...column, ...updatedColumn } : column
            )));
            addToast('Колонка обновлена', 'success');
        } catch {
            addToast('Ошибка обновления колонки', 'error');
            void reloadBoardData();
        }
    }, [projectId, boardId, setColumns, reloadBoardData, addToast]);

    const handleUpdateColumnColor = useCallback(async (
        columnId: string,
        color: Record<string, unknown>,
    ) => {
        if (!projectId || !boardId) {
            return;
        }

        setColumns((prev) => prev.map((column) => (
            column.id === columnId ? { ...column, color } : column
        )));

        try {
            const updatedColumn = await columnsApi.updateColumn(projectId, boardId, columnId, { color });
            setColumns((prev) => prev.map((column) => (
                column.id === columnId ? { ...column, ...updatedColumn } : column
            )));
        } catch {
            addToast('Ошибка изменения цвета', 'error');
            void reloadBoardData();
        }
    }, [projectId, boardId, setColumns, reloadBoardData, addToast]);

    return {
        handleCreateColumn,
        handleDeleteColumn,
        handleUpdateColumn,
        handleUpdateColumnColor,
    };
}
