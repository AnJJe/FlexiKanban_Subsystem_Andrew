/**
 * @module AuthContext
 * @description Контекст авторизации. Хранит данные текущего пользователя,
 * обрабатывает вход/выход и проверяет токен при инициализации приложения.
 */
import React, { useState, useEffect, useCallback, ReactNode } from 'react';
import { authApi } from '../api/auth';
import { UserProfile } from '../types/auth';
import { AuthContext } from './auth-context';

/** Пропсы провайдера авторизации */
interface AuthProviderProps {
    children: ReactNode;
}

/**
 * Провайдер авторизации. Оборачивает всё приложение в main.tsx.
 * При монтировании проверяет наличие токена в localStorage и загружает профиль.
 * Подписывается на событие `auth:logout` (диспетчится из apiClient при невозможности обновить токен).
 */
export const AuthProvider: React.FC<AuthProviderProps> = ({ children }) => {
    const [user, setUser] = useState<UserProfile | null>(null);
    const [isLoggedIn, setIsLoggedIn] = useState<boolean>(false);
    const [isLoading, setIsLoading] = useState<boolean>(true);

    /** Очищает локальное состояние авторизации без дополнительных сетевых вызовов. */
    const clearAuthState = useCallback(() => {
        localStorage.removeItem('access_token');
        setUser(null);
        setIsLoggedIn(false);
    }, []);

    // Слушаем событие принудительного выхода от apiClient
    useEffect(() => {
        const handleLogout = () => {
            clearAuthState();
            setIsLoading(false);
        };

        window.addEventListener('auth:logout', handleLogout);

        return () => {
            window.removeEventListener('auth:logout', handleLogout);
        };
    }, [clearAuthState]);

    // Проверяем токен при первом монтировании
    useEffect(() => {
        const checkAuth = async () => {
            const token = localStorage.getItem('access_token');
            if (token) {
                try {
                    const profile = await authApi.getMe();
                    setUser(profile);
                    setIsLoggedIn(true);
                } catch (error) {
                    console.error('Не удалось загрузить профиль пользователя', error);
                    clearAuthState();
                }
            }
            setIsLoading(false);
        };

        checkAuth();
    }, [clearAuthState]);

    /** Сохраняет access-токен и устанавливает данные пользователя */
    const login = (token: string, userData: UserProfile) => {
        localStorage.setItem('access_token', token);
        setUser(userData);
        setIsLoggedIn(true);
    };

    /** Вызывает logout на бэкенде и очищает локальное состояние */
    const logout = async () => {
        try {
            await authApi.logout();
        } catch (error) {
            console.error('Ошибка при выходе на бэкенде', error);
        } finally {
            clearAuthState();
        }
    };

    /** Синхронно обновляет данные пользователя в контексте */
    const updateUser = (userData: UserProfile) => {
        setUser(userData);
    };

    return (
        <AuthContext.Provider value={{ user, isLoggedIn, isLoading, login, logout, updateUser }}>
            {children}
        </AuthContext.Provider>
    );
};
