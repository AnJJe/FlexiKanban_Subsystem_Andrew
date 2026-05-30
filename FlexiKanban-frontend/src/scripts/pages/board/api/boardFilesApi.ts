/**
 * @module board/api/boardFilesApi
 * @description API-методы для работы с файлами, прикреплёнными к доске.
 * Swagger-пути: GET/DELETE /projects/boards/files/{fileID}, POST/GET-list /projects/{id}/boards/{boardID}/files
 */
import { apiClient } from '../../../api/apiClient';
import { BoardFile } from '../../../types/boardFile';
import { downloadBlobFile } from '../../../utils/browserFileDownload';

/**
 * Модуль API boardFilesApi.
 */
export const boardFilesApi = {
    /** GET /api/projects/{projectId}/boards/{boardId}/files — получить список файлов доски */
    getFiles: async (projectId: string, boardId: string): Promise<BoardFile[]> => {
        const res = await apiClient.get<BoardFile[]>(
            `/projects/${projectId}/boards/${boardId}/files`
        );
        return res.data;
    },

    /** POST /api/projects/{projectId}/boards/{boardId}/files — загрузить файл на доску (multipart/form-data) */
    uploadFile: async (projectId: string, boardId: string, file: File): Promise<BoardFile> => {
        const formData = new FormData();
        formData.append('file', file);
        const res = await apiClient.post<BoardFile>(
            `/projects/${projectId}/boards/${boardId}/files`,
            formData,
            {
                headers: {
                    'Content-Type': 'multipart/form-data',
                },
            }
        );
        return res.data;
    },

    /** DELETE /api/projects/boards/files/{fileId} — удалить файл доски */
    deleteFile: async (_projectId: string, _boardId: string, fileId: string): Promise<void> => {
        await apiClient.delete(
            `/projects/boards/files/${fileId}`
        );
    },

    /**
     * GET /api/projects/boards/files/{fileId} — скачать файл доски.
     * Имя файла извлекается из заголовка Content-Disposition.
     */
    downloadFile: async (fileId: string): Promise<void> => {
        const response = await apiClient.get(
            `/projects/boards/files/${fileId}`,
            { responseType: 'blob' }
        );

        downloadBlobFile(
            new Blob([response.data]),
            response.headers['content-disposition'],
            `file-${fileId}`,
        );
    },
};
