/**
 * @module chatApi
 * @description API-слой для работы с чат-сервисом: DM-контакты, создание чатов,
 * получение/отправка/редактирование сообщений, вложения и WS-токены.
 */
import { apiClient } from './apiClient';
import type {
    ChatMessageAttachment,
    ChatMessageResponse,
    ChatType,
    ListMessagesResponse,
    WSTokenResponse,
} from '../types/chat';
import { buildAuthorizedChatAttachmentUrl, getChatAttachmentName } from '../utils/chatAttachments';
import { stripApiPrefix } from '../utils/mediaUrl';

/**
 * Извлекает имя файла из заголовка `Content-Disposition`.
 * @param contentDisposition - Значение заголовка ответа
 * @returns Имя файла или `null`
 */
const getFileNameFromDisposition = (contentDisposition?: string): string | null => {
    if (!contentDisposition) {
        return null;
    }

    const encodedFileNameMatch = contentDisposition.match(/filename\*=UTF-8''([^;]+)/i);
    if (encodedFileNameMatch?.[1]) {
        try {
            return decodeURIComponent(encodedFileNameMatch[1]);
        } catch {
            return encodedFileNameMatch[1];
        }
    }

    const plainFileNameMatch = contentDisposition.match(/filename="?([^"]+)"?/i);
    return plainFileNameMatch?.[1] || null;
};

/**
 * Сохраняет blob-ответ как скачиваемый файл в браузере.
 * @param blob - Полученные бинарные данные
 * @param fileName - Имя файла для `download`
 */
const downloadBlob = (blob: Blob, fileName: string) => {
    const objectUrl = window.URL.createObjectURL(blob);
    const link = document.createElement('a');

    link.href = objectUrl;
    link.setAttribute('download', fileName);
    document.body.appendChild(link);
    link.click();

    window.URL.revokeObjectURL(objectUrl);
    document.body.removeChild(link);
};

/**
 * Нормализует URL вложения под axios-клиент с baseURL `/api`.
 * @param url - Исходный URL, который пришёл от chat-service
 * @returns URL, пригодный для `apiClient`
 */
const toAttachmentRequestUrl = (url: string): string => {
    const trimmedUrl = url.trim();

    if (!trimmedUrl) {
        return trimmedUrl;
    }

    return /^https?:\/\//i.test(trimmedUrl)
        ? trimmedUrl
        : stripApiPrefix(trimmedUrl);
};

/**
 * Получает WS-токен для DM-чата (user-type).
 * @param chatId - Идентификатор DM-чата
 * @returns Payload с короткоживущим токеном
 */
const getDMToken = async (chatId: string): Promise<WSTokenResponse> => {
    const res = await apiClient.post<WSTokenResponse>(
        `/chats/user/${chatId}/token`,
        {},
    );
    return res.data;
};

/**
 * Создаёт экземпляр chat API для указанного типа чата.
 * Используется на страницах board, project, task и в DM.
 */
export const createChatApi = (chatType: ChatType) => ({
    /**
     * Получить короткоживущий токен для WebSocket.
     * Для kanban/project/task: POST /api/projects/{projectId}/chats/{chatId}/token
     * Для user (DM): POST /api/chats/user/{chatId}/token
     */
    async getChatToken(projectId: string, chatId: string): Promise<WSTokenResponse> {
        if (chatType === 'user') {
            return getDMToken(chatId);
        }

        const res = await apiClient.post<WSTokenResponse>(
            `/projects/${projectId}/chats/${chatId}/token`,
            {},
        );
        return res.data;
    },

    /**
     * Загрузить историю сообщений.
     * GET /api/v1/chats/{chatType}/{chatId}/messages
     * Токен передаётся через query param `?token=`.
     */
    async getMessages(chatId: string, chatToken?: string): Promise<ListMessagesResponse> {
        const params = chatToken ? { token: chatToken } : undefined;
        const res = await apiClient.get<ListMessagesResponse>(
            `/v1/chats/${chatType}/${chatId}/messages`,
            { params },
        );
        return res.data;
    },

    /**
     * Отправить сообщение.
     * Если переданы файлы, запрос уходит как `multipart/form-data`.
     * POST /api/v1/chats/{chatType}/{chatId}/messages
     * Токен передаётся через query param `?token=`.
     */
    async sendMessage(
        chatId: string,
        content: string,
        chatToken?: string,
        attachments: File[] = [],
    ): Promise<ChatMessageResponse> {
        const params = chatToken ? { token: chatToken } : undefined;

        if (attachments.length > 0) {
            const formData = new FormData();
            const trimmedContent = content.trim();

            if (trimmedContent) {
                formData.append('content', trimmedContent);
            }

            for (const attachment of attachments) {
                formData.append('attachments', attachment, attachment.name);
            }

            const res = await apiClient.post<ChatMessageResponse>(
                `/v1/chats/${chatType}/${chatId}/messages`,
                formData,
                {
                    params,
                    headers: {
                        'Content-Type': 'multipart/form-data',
                    },
                },
            );

            return res.data;
        }

        const res = await apiClient.post<ChatMessageResponse>(
            `/v1/chats/${chatType}/${chatId}/messages`,
            { content },
            { params },
        );
        return res.data;
    },

    /**
     * Отредактировать сообщение.
     * PUT /api/v1/chats/messages/{messageId}
     * Токен передаётся через query param `?token=`.
     */
    async editMessage(messageId: string, content: string, chatToken?: string): Promise<ChatMessageResponse> {
        const params = chatToken ? { token: chatToken } : undefined;
        const res = await apiClient.put<ChatMessageResponse>(
            `/v1/chats/messages/${messageId}`,
            { content },
            { params },
        );
        return res.data;
    },

    /**
     * Скачивает вложение сообщения с учётом chat-token.
     * @param attachment - Вложение, пришедшее от chat-service
     * @param chatToken - Текущий токен чата
     */
    async downloadAttachment(attachment: ChatMessageAttachment, chatToken?: string): Promise<void> {
        if (!attachment.url) {
            throw new Error('У вложения отсутствует URL скачивания.');
        }

        const authorizedUrl = buildAuthorizedChatAttachmentUrl(attachment.url, chatToken);
        const response = await apiClient.get(
            toAttachmentRequestUrl(authorizedUrl),
            { responseType: 'blob' },
        );

        const fileName = getFileNameFromDisposition(response.headers['content-disposition'])
            || getChatAttachmentName(attachment);

        downloadBlob(new Blob([response.data]), fileName);
    },
});
