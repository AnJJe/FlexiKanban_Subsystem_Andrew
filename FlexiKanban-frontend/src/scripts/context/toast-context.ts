/**
 * @module ToastContextTypes
 * @description Типы и объект контекста глобальных toast-уведомлений приложения.
 */

import { createContext } from 'react';

/**
 * Тип уровня важности toast-уведомления.
 */
export type ToastSeverity = 'success' | 'error' | 'info';

/**
 * Интерфейс значения контекста toast-уведомлений.
 */
export interface ToastContextValue {
    /** Добавляет новое уведомление в стек toast-сообщений. */
    addToast: (message: string, severity?: ToastSeverity) => void;
}

/**
 * React-контекст глобальной системы toast-уведомлений.
 */
export const ToastContext = createContext<ToastContextValue | null>(null);
