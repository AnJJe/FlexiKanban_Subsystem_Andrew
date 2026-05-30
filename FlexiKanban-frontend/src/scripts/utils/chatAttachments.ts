/**
 * @module ChatAttachments
 * @description Общие правила, валидация и вспомогательные функции для чатовых вложений.
 * Лимиты синхронизированы с дефолтной конфигурацией chat-service на бэкенде.
 */
import type { ChatMessageAttachment } from '../types/chat';

/** Максимальное количество файлов в одном сообщении. */
export const CHAT_ATTACHMENT_MAX_FILES = 4;

/** Максимальный размер одного вложения в байтах. */
export const CHAT_ATTACHMENT_MAX_FILE_BYTES = 8 * 1024 * 1024;

/** Максимальный суммарный размер вложений в одном сообщении в байтах. */
export const CHAT_ATTACHMENT_MAX_TOTAL_BYTES = 20 * 1024 * 1024;

/** Список расширений, разрешённых chat-service. */
export const CHAT_ATTACHMENT_ACCEPT = '.jpg,.jpeg,.png,.gif,.webp,.pdf,.txt,.md,.csv,.json,.zip';

const CHAT_ATTACHMENT_IMAGE_EXTENSIONS = new Set(['.jpg', '.jpeg', '.png', '.gif', '.webp']);
const CHAT_ATTACHMENT_ALLOWED_EXTENSIONS = new Set([
    ...CHAT_ATTACHMENT_IMAGE_EXTENSIONS,
    '.pdf',
    '.txt',
    '.md',
    '.csv',
    '.json',
    '.zip',
]);

type ChatAttachmentLike = Pick<ChatMessageAttachment, 'content_type' | 'file_name' | 'kind'> | File;

/**
 * Возвращает отображаемое имя вложения.
 * @param attachment - Вложение сервера или локальный файл
 * @returns Имя файла для UI
 */
export const getChatAttachmentName = (attachment: Pick<ChatMessageAttachment, 'file_name'> | File): string => {
    if (attachment instanceof File) {
        return attachment.name;
    }

    return attachment.file_name?.trim() || 'Файл';
};

/**
 * Возвращает расширение вложения в нижнем регистре.
 * @param fileName - Имя файла
 * @returns Расширение с точкой или пустую строку
 */
export const getChatAttachmentExtension = (fileName: string): string => {
    const trimmedFileName = fileName.trim();
    const dotIndex = trimmedFileName.lastIndexOf('.');

    if (dotIndex <= 0 || dotIndex === trimmedFileName.length - 1) {
        return '';
    }

    return trimmedFileName.slice(dotIndex).toLowerCase();
};

/**
 * Определяет, является ли вложение изображением.
 * @param attachment - Вложение сервера или локальный файл
 * @returns `true`, если вложение нужно рендерить как изображение
 */
export const isChatAttachmentImage = (attachment: ChatAttachmentLike): boolean => {
    if (attachment instanceof File) {
        return attachment.type.startsWith('image/')
            || CHAT_ATTACHMENT_IMAGE_EXTENSIONS.has(getChatAttachmentExtension(attachment.name));
    }

    return attachment.kind === 'image'
        || attachment.content_type?.startsWith('image/')
        || CHAT_ATTACHMENT_IMAGE_EXTENSIONS.has(getChatAttachmentExtension(attachment.file_name || ''));
};

/**
 * Форматирует размер файла в компактный человекочитаемый вид.
 * @param sizeBytes - Размер в байтах
 * @returns Отформатированное значение
 */
export const formatChatAttachmentSize = (sizeBytes?: number): string => {
    if (!sizeBytes || sizeBytes <= 0) {
        return '0 Б';
    }

    const units = ['Б', 'КБ', 'МБ', 'ГБ'];
    let value = sizeBytes;
    let unitIndex = 0;

    while (value >= 1024 && unitIndex < units.length - 1) {
        value /= 1024;
        unitIndex += 1;
    }

    const normalizedValue = value >= 10 || unitIndex === 0
        ? Math.round(value).toString()
        : value.toFixed(1);

    return `${normalizedValue} ${units[unitIndex]}`;
};

/**
 * Добавляет chat-token к URL защищённого вложения.
 * @param url - Исходный URL вложения
 * @param chatToken - Токен доступа к чату
 * @returns URL, готовый для защищённого запроса
 */
export const buildAuthorizedChatAttachmentUrl = (url: string, chatToken?: string): string => {
    const trimmedUrl = url.trim();

    if (!trimmedUrl || !chatToken) {
        return trimmedUrl;
    }

    const baseOrigin = typeof window !== 'undefined' ? window.location.origin : 'http://localhost';
    const parsedUrl = new URL(trimmedUrl, baseOrigin);
    parsedUrl.searchParams.set('token', chatToken);

    if (/^https?:\/\//i.test(trimmedUrl)) {
        return parsedUrl.toString();
    }

    return `${parsedUrl.pathname}${parsedUrl.search}${parsedUrl.hash}`;
};

/**
 * Проверяет итоговый набор выбранных пользователем файлов.
 * @param files - Список файлов
 * @returns Текст ошибки или `null`, если всё корректно
 */
export const validateSelectedChatFiles = (files: File[]): string | null => {
    if (files.length === 0) {
        return null;
    }

    if (files.length > CHAT_ATTACHMENT_MAX_FILES) {
        return `Можно прикрепить не больше ${CHAT_ATTACHMENT_MAX_FILES} файлов к одному сообщению.`;
    }

    let totalSizeBytes = 0;

    for (const file of files) {
        const fileName = file.name.trim() || 'Файл';
        const extension = getChatAttachmentExtension(fileName);

        if (!extension || !CHAT_ATTACHMENT_ALLOWED_EXTENSIONS.has(extension)) {
            return `Файл «${fileName}» не поддерживается. Разрешены JPG, PNG, GIF, WEBP, PDF, TXT, MD, CSV, JSON и ZIP.`;
        }

        if (file.size <= 0) {
            return `Файл «${fileName}» пустой и не может быть отправлен.`;
        }

        if (file.size > CHAT_ATTACHMENT_MAX_FILE_BYTES) {
            return `Файл «${fileName}» превышает лимит ${formatChatAttachmentSize(CHAT_ATTACHMENT_MAX_FILE_BYTES)}.`;
        }

        totalSizeBytes += file.size;
    }

    if (totalSizeBytes > CHAT_ATTACHMENT_MAX_TOTAL_BYTES) {
        return `Суммарный размер вложений не должен превышать ${formatChatAttachmentSize(CHAT_ATTACHMENT_MAX_TOTAL_BYTES)}.`;
    }

    return null;
};

/**
 * Сливает уже выбранные и новые файлы в один набор с дедупликацией.
 * @param currentFiles - Текущий набор файлов в composer
 * @param incomingFiles - Новый набор из file input
 * @returns Итоговый список файлов и, при необходимости, текст ошибки
 */
export const mergeSelectedChatFiles = (
    currentFiles: File[],
    incomingFiles: File[],
): { files: File[]; error?: string } => {
    const uniqueFiles = new Map<string, File>();

    for (const file of [...currentFiles, ...incomingFiles]) {
        uniqueFiles.set(buildLocalFileKey(file), file);
    }

    const files = Array.from(uniqueFiles.values());
    const error = validateSelectedChatFiles(files);

    if (error) {
        return { files: currentFiles, error };
    }

    return { files };
};

/**
 * Возвращает стабильный ключ локального файла для React и дедупликации.
 * @param file - Локально выбранный файл
 * @returns Строковый ключ
 */
export const buildLocalFileKey = (file: File): string =>
    `${file.name}::${file.size}::${file.lastModified}`;
