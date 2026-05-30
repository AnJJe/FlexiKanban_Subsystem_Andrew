/**
 * @module board/api/analysisApi
 * @description API-методы для работы с аналитикой задач (Kano и MoSCoW методики).
 */
import { apiClient } from '../../../api/apiClient';
import { TaskAnalysisQuery, TaskAnalysisReport, UpsertTaskAnalysisRequest } from '../types/board';

/**
 * Модуль API analysisApi.
 */
export const analysisApi = {
    /** GET /api/projects/{projectId}/boards/{boardId}/tasks/{taskId}/analysis — получить отчёт */
    getTaskAnalysis: async (
        projectId: string,
        boardId: string,
        taskId: string,
        query?: TaskAnalysisQuery
    ): Promise<TaskAnalysisReport> => {
        const params = new URLSearchParams();
        if (typeof query?.include_subtasks === 'boolean') {
            params.set('include_subtasks', String(query.include_subtasks));
        }
        if (query?.task_ids?.length) {
            params.set('task_ids', query.task_ids.join(','));
        }

        const queryString = params.toString();
        const res = await apiClient.get<TaskAnalysisReport>(
            `/projects/${projectId}/boards/${boardId}/tasks/${taskId}/analysis${queryString ? `?${queryString}` : ''}`
        );
        return res.data;
    },

    /** PUT /api/projects/{projectId}/boards/{boardId}/tasks/{taskId}/analysis — сохранить оценки */
    saveTaskAnalysis: async (
        projectId: string,
        boardId: string,
        taskId: string,
        data: UpsertTaskAnalysisRequest
    ): Promise<TaskAnalysisReport> => {
        const res = await apiClient.put<TaskAnalysisReport>(
            `/projects/${projectId}/boards/${boardId}/tasks/${taskId}/analysis`,
            data
        );
        return res.data;
    },
};
