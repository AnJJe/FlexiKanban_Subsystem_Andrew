/**
 * @module UseAuth
 * @description Хук доступа к контексту авторизации приложения.
 */

import { useContext } from 'react';
import { AuthContext } from './auth-context';

/**
 * Возвращает значение контекста авторизации.
 * @throws {Error} Если хук используется вне `AuthProvider`.
 */
export const useAuth = () => {
    const context = useContext(AuthContext);
    if (!context) {
        throw new Error('useAuth must be used within an AuthProvider');
    }
    return context;
};
