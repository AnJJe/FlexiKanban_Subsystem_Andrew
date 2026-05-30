/**
 * @module ApiClient
 * @description Общие axios-клиенты приложения с обработкой JWT, refresh-логики и принудительного logout.
 */

import axios, {
    AxiosError,
    AxiosInstance,
    InternalAxiosRequestConfig,
} from 'axios';

// Основной backend API проксируется через Vite по префиксу /api.
const API_BASE_URL = '/api';
// Локальный сервис разделения задач проксируется отдельно, чтобы не смешивать маршруты.
const SPLIT_API_BASE_URL = '/split-api';

const PUBLIC_AUTH_ENDPOINTS = [
    '/auth/login',
    '/auth/refresh',
    '/auth/logout',
    '/register',
    '/forgot-password',
    '/reset-password',
    '/confirm',
];

// Общая очередь refresh нужна для всех HTTP-клиентов, использующих access token.
let isRefreshing = false;
let failedQueue: Array<{
    resolve: (value?: unknown) => void;
    reject: (reason?: unknown) => void;
}> = [];

/**
 * Разблокирует запросы, ожидающие завершения refresh token flow.
 * @param error - Ошибка обновления токена
 * @param token - Новый access token
 */
const processQueue = (
    error: AxiosError | null,
    token: string | null = null
) => {
    failedQueue.forEach((item) => {
        if (error) {
            item.reject(error);
            return;
        }

        item.resolve(token);
    });

    failedQueue = [];
};

/**
 * Сбрасывает локальную авторизацию и переводит пользователя на экран логина.
 */
const triggerLogout = () => {
    localStorage.removeItem('access_token');
    window.dispatchEvent(new Event('auth:logout'));
    window.location.href = '/login';
};

/**
 * Проверяет, относится ли запрос к chat-service, который использует отдельный chat token.
 * @param url - URL запроса
 * @returns `true`, если JWT к запросу прикладывать нельзя
 */
const isChatEndpoint = (url?: string): boolean => Boolean(url?.includes('/v1/chats/'));

/**
 * Добавляет bearer token в заголовки запроса.
 * @param config - Конфигурация axios-запроса
 * @param token - Access token
 */
const attachAuthorizationHeader = (
    config: InternalAxiosRequestConfig,
    token: string
) => {
    config.headers.Authorization = `Bearer ${token}`;
};

/**
 * Создаёт axios-клиент с общими auth-интерсепторами приложения.
 * @param baseURL - Базовый путь прокси для конкретного сервиса
 * @returns Настроенный axios-инстанс
 */
const createApiClient = (baseURL: string): AxiosInstance => {
    const client = axios.create({
        baseURL,
        withCredentials: true,
        headers: {
            'Content-Type': 'application/json',
        },
    });

    client.interceptors.request.use(
        (config: InternalAxiosRequestConfig) => {
            // Для FormData не задаем Content-Type вручную, чтобы браузер сам добавил boundary.
            if (typeof FormData !== 'undefined' && config.data instanceof FormData) {
                if (typeof config.headers?.delete === 'function') {
                    config.headers.delete('Content-Type');
                } else if (config.headers) {
                    delete config.headers['Content-Type'];
                }
            }

            if (isChatEndpoint(config.url)) {
                return config;
            }

            const token = localStorage.getItem('access_token');
            if (token) {
                attachAuthorizationHeader(config, token);
            }

            return config;
        },
        async (error) => Promise.reject(error)
    );

    client.interceptors.response.use(
        (response) => response,
        async (error: AxiosError) => {
            const originalRequest = error.config as InternalAxiosRequestConfig & {
                _isRetry?: boolean;
            };

            if (
                (error.response?.status !== 401 && error.response?.status !== 403)
                || !originalRequest
            ) {
                return Promise.reject(error);
            }

            if (
                originalRequest.url
                && PUBLIC_AUTH_ENDPOINTS.some(endpoint => originalRequest.url?.includes(endpoint))
            ) {
                return Promise.reject(error);
            }

            if (isChatEndpoint(originalRequest.url) || originalRequest._isRetry) {
                return Promise.reject(error);
            }

            if (isRefreshing) {
                return new Promise((resolve, reject) => {
                    failedQueue.push({ resolve, reject });
                }).then((token) => {
                    if (typeof token === 'string' && token) {
                        attachAuthorizationHeader(originalRequest, token);
                    }

                    return client(originalRequest);
                });
            }

            originalRequest._isRetry = true;
            isRefreshing = true;

            try {
                const refreshResponse = await axios.post(
                    `${API_BASE_URL}/users/auth/refresh`,
                    {},
                    { withCredentials: true }
                );

                const newAccessToken = refreshResponse.data.accessToken || refreshResponse.data.token;
                if (!newAccessToken) {
                    throw new Error('Не удалось получить новый access token');
                }

                localStorage.setItem('access_token', newAccessToken);
                client.defaults.headers.common.Authorization = `Bearer ${newAccessToken}`;
                processQueue(null, newAccessToken);
                attachAuthorizationHeader(originalRequest, newAccessToken);

                return client(originalRequest);
            } catch (refreshError) {
                processQueue(refreshError as AxiosError, null);
                triggerLogout();
                return Promise.reject(refreshError);
            } finally {
                isRefreshing = false;
            }
        }
    );

    return client;
};

/**
 * Основной axios-клиент для project/user/chat API.
 */
export const apiClient = createApiClient(API_BASE_URL);

/**
 * Отдельный axios-клиент для локального сервиса разделения задач.
 */
export const splitApiClient = createApiClient(SPLIT_API_BASE_URL);
