/**
 * @module boardsApi
 * @description Глобальный API-модуль для работы с досками (boards) в рамках проекта.
 * Используется на странице проекта для CRUD-операций над досками.
 */
import { apiClient } from './apiClient';
import {
    Board,
    BoardTemplateListResponse,
    RecommendBoardTemplatesPayload,
    RecommendedBoardTemplateListResponse,
} from '../types/board';

/**
 * Модуль API boardsApi.
 */
export const boardsApi = {
    /**
     * Возвращает данные одной доски проекта.
     * @param projectId - Идентификатор проекта
     * @param boardId - Идентификатор доски
     * @returns Данные доски
     */
    getBoard: async (projectId: string, boardId: string): Promise<Board> => {
        const response = await apiClient.get<Board>(`/projects/${projectId}/boards/${boardId}`);
        return response.data;
    },

    /** GET /api/projects/{projectId}/boards — получить все доски проекта */
    getAll: async (projectId: string): Promise<{ boards: Board[] }> => {
        const response = await apiClient.get<{ boards: Board[] }>(`/projects/${projectId}/boards`);

        // Нормализуем ответ, чтобы UI не падал, если backend временно вернул boards не как массив.
        return {
            boards: Array.isArray(response.data?.boards) ? response.data.boards : [],
        };
    },

    /** POST /api/projects/{projectId}/boards — создать новую доску */
    create: async (projectId: string, boardRequest: Partial<Board>): Promise<Board> => {
        const response = await apiClient.post<Board>(`/projects/${projectId}/boards`, boardRequest);
        return response.data;
    },

    /** PUT /api/projects/{projectId}/boards/{boardId} — обновить данные доски */
    update: async (projectId: string, boardId: string, data: Partial<Board>): Promise<Board> => {
        const response = await apiClient.put<Board>(`/projects/${projectId}/boards/${boardId}`, data);
        return response.data;
    },

    /** DELETE /api/projects/{projectId}/boards/{boardId} — удалить доску */
    delete: async (projectId: string, boardId: string): Promise<void> => {
        await apiClient.delete(`/projects/${projectId}/boards/${boardId}`);
    },

    /** PUT /api/projects/{projectId}/boards/reorder — изменить порядок досок */
    reorder: async (projectId: string, boardIds: string[]): Promise<void> => {
        await apiClient.put(`/projects/${projectId}/boards/reorder`, { board_ids: boardIds });
    },

    /** GET /api/projects/boards/templates — получить доступные шаблоны досок */
    listTemplates: async (): Promise<BoardTemplateListResponse> => {
        const response = await apiClient.get<BoardTemplateListResponse>('/projects/boards/templates');
        return response.data;
    },

    /** POST /api/projects/{projectId}/boards/templates/recommended — получить рекомендации шаблонов для черновика */
    recommendTemplates: async (
        projectId: string,
        payload: RecommendBoardTemplatesPayload
    ): Promise<RecommendedBoardTemplateListResponse> => {
        const response = await apiClient.post<RecommendedBoardTemplateListResponse>(
            `/projects/${projectId}/boards/templates/recommended`,
            payload
        );
        return response.data;
    },
};
