/**
 * @module chat
 * @description Общие типы для чат-сервиса (board, project, task и DM-чаты).
 */

/** Тип чата — определяет контекст, в котором используется чат */
export type ChatType = 'task' | 'kanban' | 'project' | 'user';

/** Тип вложения сообщения чата */
export type ChatAttachmentKind = 'image' | 'file';

/** Данные об отправителе сообщения */
export interface MessageSenderPayload {
    /** Идентификатор пользователя, связанного с сущностью. */
    user_id?: string;
    /** Отображаемое имя пользователя. */
    display_name?: string;
    /** URL аватара пользователя в legacy-формате. */
    avatar_url?: string;
    /** Роль пользователя в соответствующем контексте. */
    role?: string;
}

/** Вложение сообщения чата */
export interface ChatMessageAttachment {
    /** Уникальный идентификатор вложения. */
    id: string;
    /** Тип вложения. */
    kind?: ChatAttachmentKind | string;
    /** Имя файла, отображаемое в UI. */
    file_name?: string;
    /** URL скачивания или inline-предпросмотра. */
    url?: string;
    /** MIME-тип вложения. */
    content_type?: string;
    /** Размер файла в байтах. */
    size_bytes?: number;
    /** Контрольная сумма SHA-256. */
    sha256?: string;
    /** Нужно ли скрывать изображение до подтверждения пользователя. */
    needs_blur?: boolean;
    /** Ожидает ли изображение завершения модерации. */
    moderation_pending?: boolean;
}

/** Одно сообщение чата (ответ от сервера) */
export interface ChatMessageResponse {
    /** Уникальный идентификатор сущности. */
    id: string;
    /** ID чата, которому принадлежит сообщение */
    chat_id?: string;
    /** Тип чата. */
    chat_type?: ChatType;
    /** Текстовое содержимое сущности. */
    content?: string;
    /** Дата создания сообщения (ISO 8601) — может отсутствовать в ответе бэкенда */
    created_at?: string;
    /** Дата последнего редактирования (ISO 8601); бэкенд всегда заполняет это поле */
    edited_at?: string;
    /** Данные отправителя сообщения. */
    sender?: MessageSenderPayload;
    /** Текущее состояние или статус сущности. */
    status?: string;
    /** Значение поля `attributes`. */
    attributes?: Record<string, string>;
    /** Прикреплённые к сообщению файлы. */
    attachments?: ChatMessageAttachment[];
    /** Признак незавершённой модерации контента в safe-mode. */
    moderation_pending?: boolean;
    /** Подсказка от сервера при длительной модерации. */
    moderation_notice?: string;
    /** Локальный признак ручного редактирования для UI. Не приходит от бэкенда. */
    is_edited?: boolean;
}

/** Постраничный список сообщений чата */
export interface ListMessagesResponse {
    /** Значение поля `messages`. */
    messages: ChatMessageResponse[];
    /** Токен для получения следующей страницы (cursor-based пагинация) */
    next_paging_token?: string;
}

/** Короткоживущий токен для WebSocket-подключения к чату */
export interface WSTokenResponse {
    /** Токен, используемый в соответствующем сценарии. */
    token: string;
}
