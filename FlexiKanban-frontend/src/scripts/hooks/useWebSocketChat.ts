/**
 * @module useWebSocketChat
 * @description Хук для работы с чатом через WebSocket с HTTP-фоллбэком.
 *
 * Логика работы:
 * 1. Получает короткоживущий chat-token от бэкенда.
 * 2. Загружает историю сообщений по REST.
 * 3. Подключается к WebSocket и синхронизирует новые/изменённые сообщения.
 * 4. Для сообщений с вложениями использует HTTP multipart, потому что chat-service
 *    принимает файлы только через REST, а не через websocket.
 */
import {
    useState,
    useEffect,
    useCallback,
    useRef,
    useMemo,
    type Dispatch,
    type SetStateAction,
} from 'react';
import type {
    ChatMessageAttachment,
    ChatMessageResponse,
    ChatType,
} from '../types/chat';
import { createChatApi } from '../api/chatApi';

/** Параметры хука useWebSocketChat */
interface UseWebSocketChatParams {
    chatType: ChatType;
    chatId: string;
    /** ID проекта — нужен для получения WS-токена (не применимо к user/DM чатам) */
    projectId?: string;
    /** Отключить инициализацию чата до явного открытия панели */
    disabled?: boolean;
}

/** Результат хука useWebSocketChat */
interface UseWebSocketChatResult {
    /** Список сообщений текущего чата */
    messages: ChatMessageResponse[];
    /** Флаг загрузки истории */
    loading: boolean;
    /** Последняя текстовая ошибка подключения/загрузки */
    error: string | null;
    /** Флаг активного WebSocket-подключения */
    isConnected: boolean;
    /** Актуальный токен текущей chat-сессии */
    chatToken: string;
    /**
     * Отправляет сообщение.
     * @param content - Текст сообщения
     * @param attachments - Локально выбранные вложения
     * @returns Созданное сообщение или `null`, если отправка произошла через WS и сообщение придёт отдельным событием
     */
    sendMessage: (content: string, attachments?: File[]) => Promise<ChatMessageResponse | null>;
    /**
     * Редактирует сообщение через REST.
     * @param messageId - Идентификатор сообщения
     * @param content - Новый текст сообщения
     * @returns Обновлённая версия сообщения
     */
    editMessage: (messageId: string, content: string) => Promise<ChatMessageResponse>;
    /** Прямой доступ к setMessages для локальных манипуляций состоянием */
    setMessages: Dispatch<SetStateAction<ChatMessageResponse[]>>;
}

/** Текст плейсхолдера, который chat-service показывает до завершения safe-mode модерации. */
const CHAT_MODERATION_PLACEHOLDER = 'Content is being moderated';

/**
 * Нормализует сообщение: если `created_at` отсутствует, подставляет его из `edited_at`.
 * @param msg - Сообщение от REST или WS
 * @returns Сообщение с гарантированным временем создания
 */
const normalizeMessage = (msg: ChatMessageResponse): ChatMessageResponse => {
    if (!msg.created_at && msg.edited_at) {
        return { ...msg, created_at: msg.edited_at };
    }

    return msg;
};

/**
 * Нормализует только что созданное сообщение и явно снимает локальную метку редактирования.
 * @param msg - Сообщение, пришедшее из create-пути
 * @returns Нормализованное новое сообщение без ложной метки `(ред.)`
 */
const normalizeCreatedMessage = (msg: ChatMessageResponse): ChatMessageResponse => ({
    ...normalizeMessage(msg),
    is_edited: false,
});

/**
 * Преобразует ISO-строку времени в unix timestamp для безопасного сравнения.
 * @param value - Строка даты из payload сообщения
 * @returns Число миллисекунд или `null`, если дата отсутствует/некорректна
 */
const getMessageDateValue = (value?: string): number | null => {
    if (!value) {
        return null;
    }

    const parsedValue = Date.parse(value);
    return Number.isNaN(parsedValue) ? null : parsedValue;
};

/**
 * Проверяет, что сообщение показывает safe-mode плейсхолдер вместо финального текста.
 * @param msg - Сообщение из локального стейта или websocket-события
 * @returns `true`, если сообщение ещё находится в промежуточном состоянии модерации
 */
const isModerationPlaceholderMessage = (msg?: ChatMessageResponse): boolean =>
    (msg?.content ?? '').trim() === CHAT_MODERATION_PLACEHOLDER;

/**
 * Определяет, нужно ли показывать метку ручного редактирования после `message.edited`.
 * @param previousMessage - Сообщение до обновления
 * @param updatedMessage - Сообщение из websocket/REST после обновления
 * @returns `true`, если это пользовательское редактирование, иначе `false`
 */
const resolveEditedFlag = (
    previousMessage: ChatMessageResponse,
    updatedMessage: ChatMessageResponse,
): boolean => {
    if (previousMessage.is_edited === true) {
        return true;
    }

    const previousEditedAt = getMessageDateValue(previousMessage.edited_at);
    const updatedEditedAt = getMessageDateValue(updatedMessage.edited_at);

    if (
        (previousEditedAt !== null && updatedEditedAt !== null && previousEditedAt === updatedEditedAt)
        || (previousMessage.edited_at && updatedMessage.edited_at && previousMessage.edited_at === updatedMessage.edited_at)
    ) {
        return false;
    }

    if (isModerationPlaceholderMessage(previousMessage) && !isModerationPlaceholderMessage(updatedMessage)) {
        return false;
    }

    return true;
};

/**
 * Возвращает метку времени сообщения для сортировки.
 * @param msg - Сообщение чата
 * @returns ISO-строка времени
 */
const getMessageTimestamp = (msg: ChatMessageResponse): string =>
    msg.created_at || msg.edited_at || '';

/**
 * Сортирует сообщения по времени создания от старых к новым.
 * @param messages - Массив сообщений
 * @returns Новый отсортированный массив
 */
const sortMessages = (messages: ChatMessageResponse[]): ChatMessageResponse[] =>
    [...messages].sort((left, right) => getMessageTimestamp(left).localeCompare(getMessageTimestamp(right)));

/**
 * Преобразует WS-представление вложения в фронтовый контракт.
 * @param payload - Поле `attachments[i]` из websocket-события
 * @returns Нормализованное вложение
 */
const mapWsAttachmentPayload = (payload: Record<string, unknown>): ChatMessageAttachment => ({
    id: payload.id as string,
    kind: payload.kind as string | undefined,
    file_name: payload.file_name as string | undefined,
    url: payload.url as string | undefined,
    content_type: payload.content_type as string | undefined,
    size_bytes: payload.size_bytes as number | undefined,
    sha256: payload.sha256 as string | undefined,
    needs_blur: payload.needs_blur as boolean | undefined,
    moderation_pending: payload.moderation_pending as boolean | undefined,
});

/**
 * Маппит websocket-пейлоад в `ChatMessageResponse`.
 * @param payload - Поле `message` из websocket-события
 * @returns Сообщение в REST-совместимом формате
 */
const mapWsPayload = (payload: Record<string, unknown>): ChatMessageResponse => {
    const sender = payload.sender as Record<string, string> | undefined;
    const attachments = Array.isArray(payload.attachments)
        ? payload.attachments.map((item) => mapWsAttachmentPayload(item as Record<string, unknown>))
        : undefined;

    return {
        id: payload.id as string,
        chat_id: payload.chat_id as string | undefined,
        chat_type: payload.chat_type as ChatMessageResponse['chat_type'],
        content: payload.content as string | undefined,
        created_at: payload.created_at as string | undefined,
        edited_at: payload.edited_at as string | undefined,
        status: payload.status as string | undefined,
        attributes: payload.attributes as Record<string, string> | undefined,
        attachments,
        sender: sender ? {
            user_id: sender.user_id,
            display_name: sender.display_name,
            avatar_url: sender.avatar_url,
            role: sender.role,
        } : undefined,
    };
};

/**
 * Хук useWebSocketChat.
 * @param params - Параметры текущего чата
 * @returns API состояния и действий чата
 */
export const useWebSocketChat = ({
    chatType,
    chatId,
    projectId,
    disabled = false,
}: UseWebSocketChatParams): UseWebSocketChatResult => {
    const [messages, setMessages] = useState<ChatMessageResponse[]>([]);
    const [loading, setLoading] = useState(false);
    const [error, setError] = useState<string | null>(null);
    const [isConnected, setIsConnected] = useState(false);
    const [chatToken, setChatToken] = useState('');

    const wsRef = useRef<WebSocket | null>(null);
    const reconnectTimeoutRef = useRef<number | null>(null);
    /** Кэшированный chat-token текущей сессии. */
    const tokenRef = useRef<string>('');

    // API-клиент для HTTP-операций чата.
    const api = useMemo(() => createChatApi(chatType), [chatType]);

    /**
     * Загружает историю сообщений по REST и нормализует её.
     * @param token - Текущий chat-token
     */
    const fetchMessages = useCallback(async (token?: string) => {
        setLoading(true);
        setError(null);

        try {
            const data = await api.getMessages(chatId, token);
            const normalizedMessages = sortMessages((data.messages || []).map(normalizeMessage));
            setMessages(normalizedMessages);
        } catch (fetchError) {
            console.error('[WS] Не удалось загрузить сообщения чата', fetchError);
            setError('Не удалось загрузить сообщения');
        } finally {
            setLoading(false);
        }
    }, [api, chatId]);

    /**
     * Возвращает кэшированный token или получает новый у бэкенда.
     * @returns Актуальный chat-token
     */
    const getOrFetchToken = useCallback(async () => {
        if (tokenRef.current) {
            return tokenRef.current;
        }

        let token = '';

        try {
            if (chatType === 'user') {
                const tokenResponse = await api.getChatToken('', chatId);
                token = tokenResponse.token;
            } else if (projectId) {
                const tokenResponse = await api.getChatToken(projectId, chatId);
                token = tokenResponse.token;
            }

            tokenRef.current = token;

            if (token) {
                setChatToken(token);
            }
        } catch (tokenError) {
            console.error('[WS] Не удалось получить chat-token', tokenError);
        }

        return token;
    }, [api, chatId, chatType, projectId]);

    /**
     * Устанавливает websocket-подключение и подписки на события.
     * @param token - Уже известный chat-token
     */
    const connectWebSocket = useCallback(async (token?: string) => {
        const resolvedToken = token || await getOrFetchToken();

        if (!resolvedToken) {
            return;
        }

        const protocol = window.location.protocol === 'https:' ? 'wss:' : 'ws:';
        const wsUrl = `${protocol}//${window.location.host}/api/v1/chats/${chatType}/${chatId}/ws?token=${encodeURIComponent(resolvedToken)}`;
        const ws = new WebSocket(wsUrl);

        ws.onopen = () => {
            setIsConnected(true);
            setError(null);

            if (reconnectTimeoutRef.current) {
                window.clearTimeout(reconnectTimeoutRef.current);
            }
        };

        ws.onmessage = (event) => {
            try {
                const data = JSON.parse(event.data) as Record<string, unknown>;

                if (data.type === 'message.created' && data.message) {
                    const createdMessage = normalizeCreatedMessage(mapWsPayload(data.message as Record<string, unknown>));

                    setMessages((prevMessages) => {
                        if (prevMessages.some((message) => message.id === createdMessage.id)) {
                            return prevMessages;
                        }

                        return sortMessages([...prevMessages, createdMessage]);
                    });
                    return;
                }

                if (data.type === 'message.edited' && data.message) {
                    const editedMessage = normalizeMessage(mapWsPayload(data.message as Record<string, unknown>));

                    setMessages((prevMessages) => prevMessages.map((message) => {
                        if (message.id !== editedMessage.id) {
                            return message;
                        }

                        return {
                            ...message,
                            ...editedMessage,
                            created_at: message.created_at || editedMessage.created_at || editedMessage.edited_at,
                            sender: editedMessage.sender ?? message.sender,
                            status: editedMessage.status ?? message.status,
                            attributes: editedMessage.attributes ?? message.attributes,
                            attachments: editedMessage.attachments ?? message.attachments,
                            is_edited: resolveEditedFlag(message, editedMessage),
                        };
                    }));
                    return;
                }

                if (data.type === 'viewer.safe_mode.updated' && (data.data as { refresh_required?: boolean } | undefined)?.refresh_required) {
                    void fetchMessages(tokenRef.current);
                    return;
                }

                if (data.type === 'error') {
                    const nextError = typeof data.error === 'string' ? data.error : 'Ошибка websocket';
                    console.error('[WS] Ошибка от chat-service:', nextError);
                    setError(nextError);
                }
            } catch (parseError) {
                console.error('[WS] Не удалось разобрать websocket-сообщение', parseError);
            }
        };

        ws.onclose = (event) => {
            setIsConnected(false);
            wsRef.current = null;

            // При нештатном закрытии сбрасываем только ref-токен: UI продолжит
            // использовать предыдущий токен для уже отрисованных вложений до реконнекта.
            if (event.code !== 1000) {
                reconnectTimeoutRef.current = window.setTimeout(() => {
                    tokenRef.current = '';
                    void connectWebSocket();
                }, 5000);
            }
        };

        ws.onerror = (socketError) => {
            console.error(`[WS] Ошибка сокета чата ${chatId}:`, socketError);
        };

        wsRef.current = ws;
    }, [chatId, chatType, fetchMessages, getOrFetchToken]);

    /** Закрывает websocket и очищает таймер реконнекта. */
    const disconnectWebSocket = useCallback(() => {
        if (reconnectTimeoutRef.current) {
            window.clearTimeout(reconnectTimeoutRef.current);
        }

        if (wsRef.current) {
            wsRef.current.close(1000, 'Component unmounted');
            wsRef.current = null;
        }

        tokenRef.current = '';
        setChatToken('');
        setIsConnected(false);
    }, []);

    useEffect(() => {
        if (disabled) {
            return;
        }

        let isMounted = true;

        const initChat = async () => {
            const token = await getOrFetchToken();

            if (!isMounted) {
                return;
            }

            await fetchMessages(token);

            if (!isMounted) {
                return;
            }

            void connectWebSocket(token);
        };

        void initChat();

        return () => {
            isMounted = false;
            disconnectWebSocket();
        };
    }, [connectWebSocket, disabled, disconnectWebSocket, fetchMessages, getOrFetchToken]);

    /**
     * Отправляет сообщение в чат.
     * Для сообщений с вложениями всегда используется HTTP multipart.
     * @param content - Текст сообщения
     * @param attachments - Локально выбранные вложения
     * @returns Созданное сообщение или `null` для websocket-пути
     */
    const sendMessage = useCallback(async (content: string, attachments: File[] = []) => {
        const trimmedContent = content.trim();

        if (!trimmedContent && attachments.length === 0) {
            return null;
        }

        const resolvedToken = tokenRef.current || await getOrFetchToken();
        const activeSocket = wsRef.current;
        const canUseWebSocket = activeSocket?.readyState === WebSocket.OPEN;

        if (attachments.length === 0 && canUseWebSocket && activeSocket) {
            activeSocket.send(JSON.stringify({ content: trimmedContent }));
            return null;
        }

        if (!resolvedToken) {
            throw new Error('Не удалось получить токен текущего чата.');
        }

        const createdMessage = normalizeCreatedMessage(
            await api.sendMessage(chatId, trimmedContent, resolvedToken, attachments),
        );

        setMessages((prevMessages) => {
            if (prevMessages.some((message) => message.id === createdMessage.id)) {
                return prevMessages;
            }

            return sortMessages([...prevMessages, createdMessage]);
        });

        return createdMessage;
    }, [api, chatId, getOrFetchToken]);

    /**
     * Редактирует сообщение через REST и синхронизирует локальный список.
     * @param messageId - Идентификатор сообщения
     * @param content - Новый текст сообщения
     * @returns Обновлённое сообщение
     */
    const editMessage = useCallback(async (messageId: string, content: string) => {
        const updatedMessage = normalizeMessage(
            await api.editMessage(messageId, content.trim(), tokenRef.current),
        );

        setMessages((prevMessages) => prevMessages.map((message) => {
            if (message.id !== messageId) {
                return message;
            }

            return {
                ...message,
                ...updatedMessage,
                created_at: message.created_at || updatedMessage.created_at || updatedMessage.edited_at,
                attachments: updatedMessage.attachments ?? message.attachments,
                is_edited: true,
            };
        }));

        return updatedMessage;
    }, [api]);

    return {
        messages,
        loading,
        error,
        isConnected,
        chatToken,
        sendMessage,
        editMessage,
        setMessages,
    };
};
