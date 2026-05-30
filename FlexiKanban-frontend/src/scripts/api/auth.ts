/**
 * @module authApi
 * @description API-модуль для работы с user-service: аутентификация, регистрация и управление профилем.
 * Базовый URL всех методов: /api/users
 */
import { apiClient } from './apiClient';
import {
    LoginResponse,
    RegisterResponse,
    UserProfile,
    UpdateUserRequest,
    UpdateUserResponse,
    RegisterRequest,
    ForgotPasswordRequest,
    ResetPasswordRequest,
    UserSessionsResponse,
} from '../types/auth';

/** Префикс всех эндпоинтов user-service */
const API_BASE_URL = '/users';

/**
 * Модуль API authApi.
 */
export const authApi = {
    /**
     * Выполняет вход по email и паролю.
     * @param email - Email пользователя
     * @param password - Пароль пользователя
     * @returns Ответ backend с access token и данными входа
     */
    login: async (email: string, password: string): Promise<LoginResponse> => {
        const response = await apiClient.post<LoginResponse>(`${API_BASE_URL}/auth/login`, { email, password });
        return response.data;
    },

    /**
     * Регистрирует нового пользователя.
     * @param data - Данные регистрационной формы
     * @returns Ответ backend после создания пользователя
     */
    register: async (data: RegisterRequest): Promise<RegisterResponse> => {
        const response = await apiClient.post<RegisterResponse>(`${API_BASE_URL}/register`, data);
        return response.data;
    },

    /**
     * Завершает текущий сеанс на backend.
     * @returns Promise без payload
     */
    logout: async (): Promise<void> => {
        await apiClient.post(`${API_BASE_URL}/auth/logout`);
    },

    /**
     * Возвращает профиль текущего авторизованного пользователя.
     * @returns Профиль текущего пользователя
     */
    getMe: async (): Promise<UserProfile> => {
        const response = await apiClient.get<UserProfile>(`${API_BASE_URL}/profile/me`);
        return response.data;
    },

    /**
     * Удаляет текущий аватар авторизованного пользователя.
     * @returns Promise без payload
     */
    deleteProfileAvatar: async (): Promise<void> => {
        await apiClient.delete(`${API_BASE_URL}/profile/avatar`);
    },

    /**
     * PUT /api/users/profile/update — обновить данные профиля.
     * Если передан файл аватара, отправляет multipart/form-data,
     * иначе — обычный JSON.
     */
    updateProfile: async (data: UpdateUserRequest, avatarFile?: File): Promise<UpdateUserResponse> => {
        if (avatarFile) {
            const formData = new FormData();
            formData.append('user', new Blob([JSON.stringify(data)], { type: 'application/json' }));
            formData.append('avatar', avatarFile);

            const response = await apiClient.put<UpdateUserResponse>(`${API_BASE_URL}/profile/update`, formData);
            return response.data;
        } else {
            const response = await apiClient.put<UpdateUserResponse>(`${API_BASE_URL}/profile/update`, data);
            return response.data;
        }
    },

    /**
     * Запрашивает письмо со ссылкой на сброс пароля.
     * @param data - Email для отправки письма
     * @returns Promise без payload
     */
    forgotPassword: async (data: ForgotPasswordRequest): Promise<void> => {
        await apiClient.post(`${API_BASE_URL}/forgot-password`, data);
    },

    /**
     * Устанавливает новый пароль по токену сброса.
     * @param data - Токен и новый пароль
     * @returns Promise без payload
     */
    resetPassword: async (data: ResetPasswordRequest): Promise<void> => {
        await apiClient.post(`${API_BASE_URL}/reset-password`, data);
    },

    /**
     * Подтверждает email по токену из письма.
     * @param token - Токен подтверждения email
     * @returns Promise без payload
     */
    confirmEmail: async (token: string): Promise<void> => {
        await apiClient.get(`${API_BASE_URL}/confirm`, { params: { token } });
    },

    /**
     * Возвращает список активных сессий пользователя.
     * @returns Информация об активных сессиях
     */
    getSessions: async (): Promise<UserSessionsResponse> => {
        const response = await apiClient.get<UserSessionsResponse>(`${API_BASE_URL}/profile/sessions`);
        return response.data;
    },

    /**
     * Завершает выбранную сессию пользователя.
     * @param sessionId - Идентификатор активной сессии
     * @returns Promise без payload
     */
    terminateSession: async (sessionId: string): Promise<void> => {
        await apiClient.delete(`${API_BASE_URL}/profile/sessions/${sessionId}`);
    },
};
