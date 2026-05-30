/**
 * @module BackgroundContext
 * @description Контекст управления фоном приложения.
 * Переключает между тяжёлым Three.js-фоном (LiquidEther) и оптимизированным CSS-градиентом.
 * Выбор сохраняется в localStorage.
 */
import React, { useState } from 'react';
import { BACKGROUND_STORAGE_KEY, BackgroundContext } from './background-context';

/**
 * Провайдер контекста фона. Оборачивает App в App.tsx.
 * Читает сохранённое значение из localStorage при инициализации.
 */
export const BackgroundProvider: React.FC<{ children: React.ReactNode }> = ({ children }) => {
    const [optimizedBackground, setOptimizedBg] = useState(() => {
        const stored = localStorage.getItem(BACKGROUND_STORAGE_KEY);
        // Если пользователь явно менял настройку — уважаем его выбор
        if (stored !== null) return stored === 'true';
        // По умолчанию на мобильных устройствах включаем оптимизированный фон
        return window.matchMedia('(max-width: 768px)').matches;
    });

    /** Переключает режим фона и сохраняет в localStorage */
    const setOptimizedBackground = (value: boolean) => {
        setOptimizedBg(value);
        localStorage.setItem(BACKGROUND_STORAGE_KEY, String(value));
    };

    return (
        <BackgroundContext.Provider value={{ optimizedBackground, setOptimizedBackground }}>
            {children}
        </BackgroundContext.Provider>
    );
};
