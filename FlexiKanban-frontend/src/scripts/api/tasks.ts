/**
 * @module ApiTasks
 * @description Глобальный API-модуль для работы с задачами, файлами задач и подпроектами.
 */

import { apiClient } from './apiClient';
import type { Project } from '../types/project';
import { downloadBlobFile } from '../utils/browserFileDownload';
import type {
    KanbanTask,
    TaskFile,
    ListTasksResponse,
    CreateTaskRequest,
    UpdateTaskRequest,
    MoveTaskRequest,
    SearchTasksRequest,
    CreateTaskSubProjectRequest,
} from '../types/task';

/**
 * Модуль API tasksApi.
 */
export const tasksApi = {
    /**
     * Выполняет поиск задач на доске.
     * @param projectId - Идентификатор проекта
     * @param boardId - Идентификатор доски
     * @param data - Параметры поиска
     * @returns Результат поиска задач
     */
    searchTasks: async (
        projectId: string,
        boardId: string,
        data: SearchTasksRequest
    ): Promise<ListTasksResponse> => {
        const response = await apiClient.post<ListTasksResponse>(
            `/projects/${projectId}/boards/${boardId}/tasks/search`,
            data
        );

        // Нормализуем ответ, чтобы обход задач не ломался на неполных payload от backend.
        return {
            tasks: Array.isArray(response.data?.tasks) ? response.data.tasks : [],
            total: typeof response.data?.total === 'number' ? response.data.total : 0,
        };
    },

    /**
     * Создает новую задачу на доске.
     * @param projectId - Идентификатор проекта
     * @param boardId - Идентификатор доски
     * @param data - Данные новой задачи
     * @returns Созданная задача
     */
    createTask: async (
        projectId: string,
        boardId: string,
        data: CreateTaskRequest
    ): Promise<KanbanTask> => {
        const response = await apiClient.post<KanbanTask>(
            `/projects/${projectId}/boards/${boardId}/tasks`,
            data
        );
        return response.data;
    },

    /**
     * Загружает подробные данные задачи.
     * @param projectId - Идентификатор проекта
     * @param boardId - Идентификатор доски
     * @param taskId - Идентификатор задачи
     * @returns Подробные данные задачи
     */
    getTask: async (
        projectId: string,
        boardId: string,
        taskId: string
    ): Promise<KanbanTask> => {
        const response = await apiClient.get<KanbanTask>(
            `/projects/${projectId}/boards/${boardId}/tasks/${taskId}`
        );
        return response.data;
    },

    /**
     * Обновляет задачу.
     * @param projectId - Идентификатор проекта
     * @param boardId - Идентификатор доски
     * @param taskId - Идентификатор задачи
     * @param data - Изменяемые поля задачи
     * @returns Обновленная задача
     */
    updateTask: async (
        projectId: string,
        boardId: string,
        taskId: string,
        data: UpdateTaskRequest
    ): Promise<KanbanTask> => {
        const response = await apiClient.put<KanbanTask>(
            `/projects/${projectId}/boards/${boardId}/tasks/${taskId}`,
            data
        );
        return response.data;
    },

    /**
     * Удаляет задачу.
     * @param projectId - Идентификатор проекта
     * @param boardId - Идентификатор доски
     * @param taskId - Идентификатор задачи
     */
    deleteTask: async (
        projectId: string,
        boardId: string,
        taskId: string
    ): Promise<void> => {
        await apiClient.delete(
            `/projects/${projectId}/boards/${boardId}/tasks/${taskId}`
        );
    },

    /**
     * Перемещает задачу между колонками.
     * @param projectId - Идентификатор проекта
     * @param boardId - Идентификатор доски
     * @param taskId - Идентификатор задачи
     * @param data - Параметры перемещения
     */
    moveTask: async (
        projectId: string,
        boardId: string,
        taskId: string,
        data: MoveTaskRequest
    ): Promise<void> => {
        await apiClient.post(
            `/projects/${projectId}/boards/${boardId}/tasks/${taskId}/move`,
            data
        );
    },

    /**
     * Загружает список файлов задачи.
     * @param projectId - Идентификатор проекта
     * @param boardId - Идентификатор доски
     * @param taskId - Идентификатор задачи
     * @returns Файлы задачи
     */
    listTaskFiles: async (
        projectId: string,
        boardId: string,
        taskId: string
    ): Promise<TaskFile[]> => {
        const response = await apiClient.get<TaskFile[]>(
            `/projects/${projectId}/boards/${boardId}/tasks/${taskId}/files`
        );
        return response.data;
    },

    /**
     * Загружает файл в задачу.
     * @param projectId - Идентификатор проекта
     * @param boardId - Идентификатор доски
     * @param taskId - Идентификатор задачи
     * @param file - Файл для загрузки
     * @returns Созданная запись файла
     */
    uploadTaskFile: async (
        projectId: string,
        boardId: string,
        taskId: string,
        file: File
    ): Promise<TaskFile> => {
        const formData = new FormData();
        formData.append('file', file);

        const response = await apiClient.post<TaskFile>(
            `/projects/${projectId}/boards/${boardId}/tasks/${taskId}/files`,
            formData,
            { headers: { 'Content-Type': 'multipart/form-data' } }
        );

        return response.data;
    },

    /**
     * Скачивает файл задачи.
     * @param fileId - Идентификатор файла
     */
    downloadTaskFile: async (fileId: string): Promise<void> => {
        const response = await apiClient.get(
            `/projects/boards/tasks/files/${fileId}`,
            { responseType: 'blob' }
        );

        downloadBlobFile(
            new Blob([response.data]),
            response.headers['content-disposition'],
            'task_file',
        );
    },

    /**
     * Удаляет файл задачи.
     * @param fileId - Идентификатор файла
     */
    deleteTaskFile: async (fileId: string): Promise<void> => {
        await apiClient.delete(`/projects/boards/tasks/files/${fileId}`);
    },

    /**
     * Создает подпроект для задачи.
     * @param projectId - Идентификатор проекта
     * @param boardId - Идентификатор доски
     * @param taskId - Идентификатор задачи
     * @param data - Параметры подпроекта
     * @returns Созданный проект-подпроект
     */
    createTaskSubProject: async (
        projectId: string,
        boardId: string,
        taskId: string,
        data: CreateTaskSubProjectRequest
    ): Promise<Project> => {
        const response = await apiClient.post<Project>(
            `/projects/${projectId}/boards/${boardId}/tasks/${taskId}/subproject`,
            data
        );
        return response.data;
    },
};
