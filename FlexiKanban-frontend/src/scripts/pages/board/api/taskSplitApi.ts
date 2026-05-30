/**
 * @module board/api/taskSplitApi
 * @description API-методы для взаимодействия с локальным сервисом разделения задач.
 */

import { splitApiClient } from '../../../api/apiClient';

const SPLIT_WS_PROXY_PATH = '/split-ws';
const SPLIT_WS_TIMEOUT_MS = 95_000;
const SPLIT_WS_KEEPALIVE_INTERVAL_MS = 15_000;

/** Ответ сервиса на постановку задачи в очередь на разделение. */
export interface TaskSplitCreateResponse {
    /** Идентификатор задачи разделения в ML-сервисе. */
    task_id: string;
    /** Текущий статус обработки. */
    status: string;
}

/** Ответ сервиса со статусом и готовыми частями задачи. */
export interface TaskSplitStatusResponse {
    /** Идентификатор задачи разделения в ML-сервисе. */
    task_id: string;
    /** Текущий статус обработки. */
    status: string;
    /** Исходный текст описания, отправленный на разделение. В WebSocket-сообщении может отсутствовать. */
    original_text?: string;
    /** Определённый языковой код. */
    language?: string;
    /** Список частей, если разделение уже завершено. */
    parts?: string[];
    /** Текст ошибки, если сервис завершился неуспешно. */
    error?: string;
}

/** Параметры ожидания результата разделения через WebSocket. */
export interface TaskSplitWebSocketOptions {
    /** Сигнал отмены ожидания, например при закрытии модального окна. */
    signal?: AbortSignal;
    /** Максимальное время ожидания результата по WebSocket. */
    timeoutMs?: number;
}

/**
 * Создаёт задачу на разделение описания.
 * @param text - Исходное описание задачи
 * @returns Идентификатор задачи в split-сервисе
 */
const createSplitTask = async (text: string): Promise<TaskSplitCreateResponse> => {
    const response = await splitApiClient.post<TaskSplitCreateResponse>('/api/v1/tasks', {
        text,
    });

    return response.data;
};

/**
 * Запрашивает текущий статус задачи разделения.
 * @param taskId - Идентификатор задачи в split-сервисе
 * @returns Текущее состояние обработки
 */
const getSplitTaskStatus = async (taskId: string): Promise<TaskSplitStatusResponse> => {
    const response = await splitApiClient.get<TaskSplitStatusResponse>(`/api/v1/tasks/${taskId}`);
    return response.data;
};

/**
 * Ожидает финальное состояние задачи разделения через WebSocket split-сервиса.
 * @param taskId - Идентификатор задачи в split-сервисе
 * @param options - Параметры ожидания и отмены
 * @returns Финальное состояние разделения
 */
const waitForSplitTaskResult = (
    taskId: string,
    options: TaskSplitWebSocketOptions = {}
): Promise<TaskSplitStatusResponse> => new Promise((resolve, reject) => {
    const timeoutMs = options.timeoutMs ?? SPLIT_WS_TIMEOUT_MS;
    let settled = false;
    let keepAliveIntervalId: number | null = null;
    let timeoutId: number | null = null;
    let socket: WebSocket | null = null;

    /**
     * Снимает все обработчики и закрывает WebSocket после завершения ожидания.
     */
    const cleanup = () => {
        if (timeoutId !== null) {
            window.clearTimeout(timeoutId);
            timeoutId = null;
        }

        if (keepAliveIntervalId !== null) {
            window.clearInterval(keepAliveIntervalId);
            keepAliveIntervalId = null;
        }

        options.signal?.removeEventListener('abort', handleAbort);

        if (socket && socket.readyState !== WebSocket.CLOSED && socket.readyState !== WebSocket.CLOSING) {
            socket.close(1000, 'Split task result received');
        }
    };

    /**
     * Проверяет, что ожидание ещё не завершалось, и выполняет общую очистку.
     * @returns true, если можно завершать текущий промис
     */
    const prepareSettle = (): boolean => {
        if (settled) {
            return false;
        }

        settled = true;
        cleanup();
        return true;
    };

    /**
     * Завершает ожидание успешным сообщением от split-сервиса.
     * @param value - Финальное состояние split-задачи
     */
    const settleResolve = (value: TaskSplitStatusResponse) => {
        if (prepareSettle()) {
            resolve(value);
        }
    };

    /**
     * Завершает ожидание ошибкой транспорта или таймаута.
     * @param error - Ошибка ожидания
     */
    const settleReject = (error: Error) => {
        if (prepareSettle()) {
            reject(error);
        }
    };

    /**
     * Обрабатывает внешнюю отмену ожидания.
     */
    function handleAbort() {
        settleReject(createAbortError());
    }

    if (options.signal?.aborted) {
        handleAbort();
        return;
    }

    try {
        socket = new WebSocket(buildSplitWebSocketUrl(taskId));
    } catch (error) {
        reject(error instanceof Error ? error : new Error('Не удалось открыть WebSocket split-сервиса.'));
        return;
    }

    options.signal?.addEventListener('abort', handleAbort, { once: true });

    timeoutId = window.setTimeout(() => {
        settleReject(new Error('Сервис разделения не отправил результат по WebSocket вовремя.'));
    }, timeoutMs);

    socket.onopen = () => {
        keepAliveIntervalId = window.setInterval(() => {
            if (socket?.readyState === WebSocket.OPEN) {
                socket.send('ping');
            }
        }, SPLIT_WS_KEEPALIVE_INTERVAL_MS);
    };

    socket.onmessage = (event) => {
        const message = parseSplitTaskMessage(event.data);

        if (!message || message.task_id !== taskId) {
            return;
        }

        if (message.status === 'DONE' || message.status === 'ERROR') {
            settleResolve(message);
        }
    };

    socket.onerror = () => {
        settleReject(new Error('Не удалось получить результат через WebSocket split-сервиса.'));
    };

    socket.onclose = (event) => {
        if (!settled) {
            settleReject(
                new Error(event.reason || 'WebSocket split-сервиса закрыл соединение до результата.')
            );
        }
    };
});

/**
 * Модуль API taskSplitApi.
 */
export const taskSplitApi = {
    createSplitTask,
    getSplitTaskStatus,
    waitForSplitTaskResult,
};

/**
 * Строит WebSocket URL для split-сервиса с текущим access token.
 * @param taskId - Идентификатор задачи разделения
 * @returns Абсолютный WebSocket URL
 * @throws {Error} Если пользовательский access token отсутствует
 */
function buildSplitWebSocketUrl(taskId: string): string {
    const token = localStorage.getItem('access_token');

    if (!token) {
        throw new Error('Не найден access token для подключения к split-сервису.');
    }

    const baseUrl = import.meta.env.VITE_SPLIT_SERVICE_WS_URL?.trim() || SPLIT_WS_PROXY_PATH;
    const normalizedBaseUrl = baseUrl.replace(/\/+$/, '');
    const url = new URL(`${normalizedBaseUrl}/${encodeURIComponent(taskId)}`, window.location.origin);

    if (url.protocol === 'http:') {
        url.protocol = 'ws:';
    }

    if (url.protocol === 'https:') {
        url.protocol = 'wss:';
    }

    url.searchParams.set('access_token', token);
    return url.toString();
}

/**
 * Преобразует сырое WebSocket-сообщение split-сервиса в типизированный ответ.
 * @param rawMessage - Тело сообщения из WebSocket
 * @returns Нормализованное сообщение или null, если формат неизвестен
 */
function parseSplitTaskMessage(rawMessage: string | ArrayBuffer | Blob): TaskSplitStatusResponse | null {
    if (typeof rawMessage !== 'string') {
        return null;
    }

    try {
        const parsedMessage: unknown = JSON.parse(rawMessage);

        if (!isRecord(parsedMessage)) {
            return null;
        }

        const taskId = parsedMessage.task_id;
        const status = parsedMessage.status;

        if (typeof taskId !== 'string' || typeof status !== 'string') {
            return null;
        }

        return {
            task_id: taskId,
            status,
            original_text: typeof parsedMessage.original_text === 'string'
                ? parsedMessage.original_text
                : undefined,
            language: typeof parsedMessage.language === 'string'
                ? parsedMessage.language
                : undefined,
            parts: Array.isArray(parsedMessage.parts)
                ? parsedMessage.parts.filter((part): part is string => typeof part === 'string')
                : undefined,
            error: typeof parsedMessage.error === 'string'
                ? parsedMessage.error
                : undefined,
        };
    } catch {
        return null;
    }
}

/**
 * Проверяет, что значение является обычным объектом.
 * @param value - Проверяемое значение
 * @returns true, если значение можно читать как словарь
 */
function isRecord(value: unknown): value is Record<string, unknown> {
    return typeof value === 'object' && value !== null && !Array.isArray(value);
}

/**
 * Создаёт ошибку отмены для единообразной обработки в хуке.
 * @returns Ошибка с именем AbortError
 */
function createAbortError(): Error {
    const error = new Error('Ожидание результата разделения отменено.');
    error.name = 'AbortError';
    return error;
}
