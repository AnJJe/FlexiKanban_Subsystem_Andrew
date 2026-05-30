/**
 * @module boardFile
 * @description Тип файла, прикреплённого к доске.
 */

/** Файл, загруженный в контексте конкретной доски */
export interface BoardFile {
    /** Уникальный идентификатор сущности. */
    id: string;
    /** Идентификатор связанной доски. */
    board_id: string;
    /** ID проекта (опционально, для контекста навигации) */
    project_id?: string;
    /** URL загруженного файла. */
    file_url: string;
    /** MIME-тип или общий тип файла. */
    file_type: string;
    /** Дата и время загрузки файла. */
    uploaded_at: string;
    /** Имя файла для отображения. */
    file_name?: string;
    /** Значение поля `size`. */
    size?: number;
    /** Значение поля `mime_type`. */
    mime_type?: string;
    /** Нужно ли скрывать изображение до подтверждения пользователя. */
    needs_blur?: boolean;
    /** Ожидает ли изображение завершения модерации. */
    moderation_pending?: boolean;
    /** Дата и время создания сущности. */
    created_at?: string;
}
