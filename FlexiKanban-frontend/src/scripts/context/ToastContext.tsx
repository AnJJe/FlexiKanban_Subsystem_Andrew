/**
 * @module ToastContext
 * @description Глобальная система стековых toast-уведомлений.
 * Уведомления анимированы через framer-motion и рендерятся в портал (document.body).
 * Позиция: левый нижний угол (см. src/css/notifications.scss).
 */
import React, { useState, useCallback } from 'react';
import { AnimatePresence, motion } from 'framer-motion';
import { createPortal } from 'react-dom';
import { ToastContext, ToastSeverity } from './toast-context';

/** Внутренняя структура одного уведомления */
interface Toast {
    /** Уникальный идентификатор (генерируется случайно) */
    id: string;
    message: string;
    severity: ToastSeverity;
}

/** Время автоматического скрытия уведомления (мс) */
const TOAST_DURATION = 4000;

/** Маппинг типа уведомления на Material Icons-иконку */
const ICON_MAP: Record<ToastSeverity, string> = {
    success: 'check_circle',
    error: 'error',
    info: 'info',
};

/**
 * Провайдер уведомлений. Подключается в App.tsx.
 * Рендерит список активных toast-ов через портал в document.body.
 */
export function ToastProvider({ children }: { children: React.ReactNode }) {
    const [toasts, setToasts] = useState<Toast[]>([]);

    /** Удаляет уведомление по id */
    const removeToast = useCallback((id: string) => {
        setToasts(prev => prev.filter(t => t.id !== id));
    }, []);

    /** Добавляет уведомление и устанавливает таймер его авто-удаления */
    const addToast = useCallback((message: string, severity: ToastSeverity = 'info') => {
        const id = Math.random().toString(36).slice(2);
        setToasts(prev => [...prev, { id, message, severity }]);
        setTimeout(() => removeToast(id), TOAST_DURATION);
    }, [removeToast]);

    return (
        <ToastContext.Provider value={{ addToast }}>
            {children}
            {createPortal(
                <div className="toast-container">
                    <AnimatePresence initial={false}>
                        {toasts.map((toast) => (
                            <motion.div
                                key={toast.id}
                                layout
                                className={`toast toast--${toast.severity}`}
                                initial={{ opacity: 0, x: -48, scale: 0.88 }}
                                animate={{ opacity: 1, x: 0, scale: 1 }}
                                exit={{ opacity: 0, x: -32, scale: 0.92, transition: { duration: 0.3, ease: 'easeInOut' } }}
                                transition={{ type: 'spring', stiffness: 380, damping: 28 }}
                            >
                                <span className="material-icons toast__icon">
                                    {ICON_MAP[toast.severity]}
                                </span>
                                <span className="toast__message">{toast.message}</span>
                                <button
                                    className="toast__close"
                                    onClick={() => removeToast(toast.id)}
                                    aria-label="Закрыть"
                                >
                                    <span className="material-icons">close</span>
                                </button>
                            </motion.div>
                        ))}
                    </AnimatePresence>
                </div>,
                document.body
            )}
        </ToastContext.Provider>
    );
}
