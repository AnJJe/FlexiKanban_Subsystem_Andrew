/**
 * @module UseToast
 * @description Хук доступа к контексту глобальных toast-уведомлений.
 */

import { useContext } from 'react';
import { ToastContext } from './toast-context';

/**
 * Возвращает API глобальной системы toast-уведомлений.
 * @throws {Error} Если хук используется вне `ToastProvider`.
 */
export function useToast() {
    const ctx = useContext(ToastContext);
    if (!ctx) throw new Error('useToast must be used inside ToastProvider');
    return ctx;
}
