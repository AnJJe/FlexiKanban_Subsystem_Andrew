/**
 * @module wsTokenApi
 * @description API для получения короткоживущих WS-токенов project-service.
 * Эндпоинты описаны в ws_handlers.go бэкенда.
 */
import { apiClient } from './apiClient';
import type { WSTokenResponse } from '../types/wsEvents';

/**
 * Получает WS-токен для подключения к комнате проекта.
 * @param projectId - ID проекта
 * @returns Объект с токеном, временем истечения и WS-URL
 */
export async function getProjectWSToken(projectId: string): Promise<WSTokenResponse> {
    const { data } = await apiClient.post<WSTokenResponse>(
        `/projects/${projectId}/ws/token`,
        {}
    );
    return data;
}

/**
 * Получает WS-токен для подключения к комнате доски.
 * @param projectId - ID проекта
 * @param boardId - ID доски
 * @returns Объект с токеном, временем истечения и WS-URL
 */
export async function getBoardWSToken(projectId: string, boardId: string): Promise<WSTokenResponse> {
    const { data } = await apiClient.post<WSTokenResponse>(
        `/projects/${projectId}/boards/${boardId}/ws/token`,
        {}
    );
    return data;
}
