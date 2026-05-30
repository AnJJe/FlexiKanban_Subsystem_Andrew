/**
 * @module board/api/columnsApi
 * @description API-методы для работы с колонками канбан-доски.
 */
import { apiClient } from '../../../api/apiClient';
import {
    KanbanColumn,
    ListColumnsResponse,
    CreateColumnRequest,
    UpdateColumnRequest,
    ReorderColumnsRequest,
} from '../types/board';

/**
 * Модуль API columnsApi.
 */
export const columnsApi = {
    /** GET /api/projects/{projectId}/boards/{boardId}/columns — получить все колонки */
    getColumns: async (projectId: string, boardId: string): Promise<ListColumnsResponse> => {
        const res = await apiClient.get<ListColumnsResponse>(
            `/projects/${projectId}/boards/${boardId}/columns`
        );
        return res.data;
    },

    /** POST /api/projects/{projectId}/boards/{boardId}/columns — создать колонку */
    createColumn: async (
        projectId: string,
        boardId: string,
        data: CreateColumnRequest
    ): Promise<KanbanColumn> => {
        const res = await apiClient.post<KanbanColumn>(
            `/projects/${projectId}/boards/${boardId}/columns`,
            data
        );
        return res.data;
    },

    /** PUT /api/projects/{projectId}/boards/{boardId}/columns/{columnId} — обновить колонку */
    updateColumn: async (
        projectId: string,
        boardId: string,
        columnId: string,
        data: UpdateColumnRequest
    ): Promise<KanbanColumn> => {
        const res = await apiClient.put<KanbanColumn>(
            `/projects/${projectId}/boards/${boardId}/columns/${columnId}`,
            data
        );
        return res.data;
    },

    /** DELETE /api/projects/{projectId}/boards/{boardId}/columns/{columnId} — удалить колонку */
    deleteColumn: async (
        projectId: string,
        boardId: string,
        columnId: string
    ): Promise<void> => {
        await apiClient.delete(
            `/projects/${projectId}/boards/${boardId}/columns/${columnId}`
        );
    },

    /** PUT /api/projects/{projectId}/boards/{boardId}/columns/reorder — изменить порядок колонок */
    reorderColumns: async (
        projectId: string,
        boardId: string,
        data: ReorderColumnsRequest
    ): Promise<void> => {
        await apiClient.put(
            `/projects/${projectId}/boards/${boardId}/columns/reorder`,
            data
        );
    },
};
