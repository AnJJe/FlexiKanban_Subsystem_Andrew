/**
 * @module AuthContextTypes
 * @description Типы и объект контекста авторизации приложения.
 */

import { createContext } from 'react';
import { UserProfile } from '../types/auth';

/**
 * Интерфейс значения контекста авторизации.
 */
export interface AuthContextType {
    /** Текущий пользователь или `null`, если пользователь не авторизован. */
    user: UserProfile | null;
    /** Флаг авторизованного состояния пользователя. */
    isLoggedIn: boolean;
    /** Флаг первичной проверки авторизации при старте приложения. */
    isLoading: boolean;
    /** Сохраняет токен и данные пользователя после успешного входа. */
    login: (token: string, user: UserProfile) => void;
    /** Выполняет выход пользователя и очищает локальное состояние. */
    logout: () => void;
    /** Обновляет данные пользователя в уже загруженном контексте. */
    updateUser: (user: UserProfile) => void;
}

/**
 * React-контекст авторизации приложения.
 */
export const AuthContext = createContext<AuthContextType | undefined>(undefined);
