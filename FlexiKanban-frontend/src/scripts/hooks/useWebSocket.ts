/**
 * @module useWebSocket
 * @description Универсальный хук для подключения к WebSocket project-service.
 *
 * Поддерживает два scope:
 * - «project» — комната проекта (события о проекте, досках)
 * - «board» — комната доски (события о колонках, задачах)
 *
 * Логика работы:
 * 1. Получает короткоживущий WS-токен от бэкенда.
 * 2. Подключается к WebSocket, передавая токен через query-параметр.
 * 3. Все входящие события передаются через колбэк `onEvent`.
 * 4. События от текущего пользователя (actor_id === userId) игнорируются,
 *    т.к. его UI уже обновлён оптимистично.
 * 5. При обрыве соединения выполняет авто-реконнект через 5 секунд.
 */
import { useState, useEffect, useCallback, useRef } from 'react';
import { getProjectWSToken, getBoardWSToken } from '../api/wsTokenApi';
import type { WSEvent, WSScope } from '../types/wsEvents';

/** Параметры хука useWebSocket */
interface UseWebSocketParams {
    /** Область подключения: проект или доска */
    scope: WSScope;
    /** ID проекта */
    projectId: string;
    /** ID доски (обязателен при scope === 'board') */
    boardId?: string;
    /** ID текущего пользователя — события от этого актора игнорируются */
    userId?: string;
    /** Колбэк, вызываемый при получении события от другого пользователя */
    onEvent: (event: WSEvent) => void;
    /** Отключить WebSocket (например, пока данные ещё не загружены) */
    disabled?: boolean;
}

/** Задержка перед повторным подключением (мс) */
const RECONNECT_DELAY = 5000;

/**
 * Универсальный хук для real-time подписки на события project-service.
 * @param params - Параметры подключения
 * @returns Состояние подключения (`isConnected`)
 */
export function useWebSocket({
    scope,
    projectId,
    boardId,
    userId,
    onEvent,
    disabled = false,
}: UseWebSocketParams) {
    const [isConnected, setIsConnected] = useState(false);

    const wsRef = useRef<WebSocket | null>(null);
    const reconnectTimeoutRef = useRef<number | null>(null);
    /** Кешированный WS-токен (переиспользуется при реконнекте) */
    const tokenRef = useRef<string>('');
    const reconnectRef = useRef<() => void>(() => { });
    /** Ref на колбэк — чтобы не пересоздавать connectWebSocket при каждом рендере */
    const onEventRef = useRef(onEvent);
    onEventRef.current = onEvent;
    /** Ref на userId — актуален всегда */
    const userIdRef = useRef(userId);
    userIdRef.current = userId;

    /** Получает WS-токен или возвращает кешированный */
    const fetchToken = useCallback(async () => {
        if (tokenRef.current) return tokenRef.current;

        try {
            const resp = scope === 'board' && boardId
                ? await getBoardWSToken(projectId, boardId)
                : await getProjectWSToken(projectId);

            tokenRef.current = resp.token;
            return resp.token;
        } catch (err) {
            console.error(`[WS:${scope}] Не удалось получить токен`, err);
            return '';
        }
    }, [scope, projectId, boardId]);

    /** Устанавливает WebSocket-соединение */
    const connect = useCallback((token: string) => {
        if (!token) return;

        const protocol = window.location.protocol === 'https:' ? 'wss:' : 'ws:';
        const wsPath = scope === 'board' && boardId
            ? `/api/projects/${projectId}/boards/${boardId}/ws`
            : `/api/projects/${projectId}/ws`;
        const wsUrl = `${protocol}//${window.location.host}${wsPath}?token=${encodeURIComponent(token)}`;

        const ws = new WebSocket(wsUrl);

        ws.onopen = () => {
            console.log(`[WS:${scope}] Подключено (${scope === 'board' ? boardId : projectId})`);
            setIsConnected(true);
            if (reconnectTimeoutRef.current) {
                window.clearTimeout(reconnectTimeoutRef.current);
                reconnectTimeoutRef.current = null;
            }
        };

        ws.onmessage = (event) => {
            try {
                const data: WSEvent = JSON.parse(event.data);

                // Пропускаем собственные события — UI уже обновлён оптимистично
                if (data.actor_id && userIdRef.current && data.actor_id === userIdRef.current) {
                    return;
                }

                onEventRef.current(data);
            } catch (err) {
                console.error(`[WS:${scope}] Ошибка разбора события`, err);
            }
        };

        ws.onclose = (event) => {
            console.log(`[WS:${scope}] Отключено`, event.reason);
            setIsConnected(false);
            wsRef.current = null;

            // Авто-реконнект при нештатном закрытии
            if (event.code !== 1000) {
                reconnectTimeoutRef.current = window.setTimeout(() => {
                    console.log(`[WS:${scope}] Переподключение...`);
                    // Сбрасываем токен — он мог истечь за время отключения
                    tokenRef.current = '';
                    reconnectRef.current();
                }, RECONNECT_DELAY);
            }
        };

        ws.onerror = (error) => {
            console.error(`[WS:${scope}] Ошибка WebSocket:`, error);
        };

        wsRef.current = ws;
    }, [scope, projectId, boardId]);

    /** Закрывает соединение и отменяет таймер реконнекта */
    const disconnect = useCallback(() => {
        if (reconnectTimeoutRef.current) {
            window.clearTimeout(reconnectTimeoutRef.current);
            reconnectTimeoutRef.current = null;
        }
        if (wsRef.current) {
            wsRef.current.close(1000, 'Component unmounted');
            wsRef.current = null;
        }
        tokenRef.current = '';
        setIsConnected(false);
    }, []);

    /** Инициализирует подключение: получает токен → подключается */
    const initConnection = useCallback(async () => {
        const token = await fetchToken();
        if (token) {
            connect(token);
        }
    }, [fetchToken, connect]);

    reconnectRef.current = () => {
        void initConnection();
    };

    useEffect(() => {
        if (disabled || !projectId || (scope === 'board' && !boardId)) {
            return;
        }

        let isMounted = true;

        const init = async () => {
            const token = await fetchToken();
            if (!isMounted || !token) return;
            connect(token);
        };

        init();

        return () => {
            isMounted = false;
            disconnect();
        };
    }, [disabled, projectId, boardId, scope, fetchToken, connect, disconnect]);

    return { isConnected };
}
