/**
 * @module wsEvents
 * @description Типы WebSocket-событий project-service.
 * Структура соответствует internal/adapters/websocket/ws_hub.go бэкенда.
 */

// ─── Типы событий, приходящих в project-room ───

/** События, рассылаемые в комнату проекта */
export type ProjectWSEventType =
    | 'project.updated'
    | 'project.avatar.updated'
    | 'project.avatar.deleted'
    | 'project.deleted'
    | 'board.created'
    | 'board.updated'
    | 'board.deleted'
    | 'board.reordered';

// ─── Типы событий, приходящих в board-room ───

/** События, рассылаемые в комнату доски */
export type BoardWSEventType =
    | 'board.created'
    | 'board.updated'
    | 'board.deleted'
    | 'column.created'
    | 'column.updated'
    | 'column.deleted'
    | 'column.reordered'
    | 'column.duplicated'
    | 'task.created'
    | 'task.updated'
    | 'task.deleted'
    | 'task.moved'
    | 'task.subproject.created';

// ─── Общая структура события ───

/**
 * Событие WebSocket от project-service.
 * Формат соответствует Go-структуре websocket.Event.
 */
export interface WSEvent {
    /** Тип события (например, "task.created", "column.deleted") */
    type: string;
    /** ID проекта, к которому относится событие */
    project_id?: string;
    /** ID доски, к которой относится событие */
    board_id?: string;
    /** ID сущности, которая изменилась (задача, колонка, доска и т.д.) */
    entity_id?: string;
    /** ID пользователя, вызвавшего изменение */
    actor_id?: string;
    /** Временная метка события (ISO 8601) */
    timestamp: string;
    /** Дополнительные данные события */
    data?: Record<string, unknown>;
}

// ─── Ответ на запрос WS-токена ───

/** Ответ эндпоинта выдачи WS-токена (project/board) */
export interface WSTokenResponse {
    /** Короткоживущий токен для подключения к WebSocket */
    token: string;
    /** Время истечения токена (ISO 8601) */
    expires_at: string;
    /** URL для WebSocket-подключения (относительный) */
    ws_url?: string;
}

// ─── Scope WebSocket-подключения ───

/** Область подключения: проект или доска */
export type WSScope = 'project' | 'board';
