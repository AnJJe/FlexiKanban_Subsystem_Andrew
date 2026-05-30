/**
 * @module UseBoardFileActions
 * @description Локальный хук загрузки, удаления и скачивания файлов доски.
 */

import { useCallback } from 'react';
import type { Dispatch, SetStateAction } from 'react';
import type { BoardFile } from '../../../types/boardFile';
import type { ToastContextValue } from '../../../context/toast-context';
import { boardFilesApi } from '../api/boardFilesApi';

/** Параметры локального хука работы с файлами доски. */
export interface UseBoardFileActionsParams {
    /** Идентификатор проекта текущей доски. */
    projectId?: string;
    /** Идентификатор текущей доски. */
    boardId?: string;
    /** Сеттер состояния списка файлов доски. */
    setFiles: Dispatch<SetStateAction<BoardFile[]>>;
    /** Функция показа глобальных toast-уведомлений. */
    addToast: ToastContextValue['addToast'];
}

/** Результат локального хука работы с файлами доски. */
export interface UseBoardFileActionsResult {
    /** Загружает новый файл на доску. */
    handleUploadFile: (file: File) => Promise<void>;
    /** Удаляет файл доски. */
    handleDeleteFile: (fileId: string) => Promise<void>;
    /** Скачивает файл доски через browser-download helper. */
    handleDownloadFile: (fileId: string) => Promise<void>;
}

/**
 * Инкапсулирует операции над файлами текущей доски.
 * @param params - Параметры маршрута, сеттер файлов и toast API
 * @returns Набор обработчиков для сценариев файлов доски
 */
export function useBoardFileActions({
    projectId,
    boardId,
    setFiles,
    addToast,
}: UseBoardFileActionsParams): UseBoardFileActionsResult {
    const handleUploadFile = useCallback(async (file: File) => {
        if (!projectId || !boardId) {
            return;
        }

        try {
            const newFile = await boardFilesApi.uploadFile(projectId, boardId, file);
            setFiles((prev) => [...prev, newFile]);
            addToast('Файл загружен', 'success');
        } catch {
            addToast('Ошибка загрузки файла', 'error');
        }
    }, [projectId, boardId, setFiles, addToast]);

    const handleDeleteFile = useCallback(async (fileId: string) => {
        if (!projectId || !boardId) {
            return;
        }

        try {
            await boardFilesApi.deleteFile(projectId, boardId, fileId);
            setFiles((prev) => prev.filter((file) => file.id !== fileId));
            addToast('Файл удален', 'success');
        } catch {
            addToast('Ошибка удаления файла', 'error');
        }
    }, [projectId, boardId, setFiles, addToast]);

    const handleDownloadFile = useCallback(async (fileId: string) => {
        try {
            await boardFilesApi.downloadFile(fileId);
        } catch {
            addToast('Ошибка скачивания файла', 'error');
        }
    }, [addToast]);

    return {
        handleUploadFile,
        handleDeleteFile,
        handleDownloadFile,
    };
}
