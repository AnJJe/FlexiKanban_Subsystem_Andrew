/**
 * @module BackgroundContextTypes
 * @description Типы и объект контекста, управляющего режимом фоновой подложки приложения.
 */

import { createContext } from 'react';

/**
 * Интерфейс значения контекста фонового режима.
 */
export interface BackgroundContextType {
    /** Включен ли облегченный оптимизированный фон вместо тяжелого WebGL-фона. */
    optimizedBackground: boolean;
    /** Переключает текущий режим фона и сохраняет его в localStorage. */
    setOptimizedBackground: (value: boolean) => void;
}

/**
 * React-контекст выбора фонового режима приложения.
 */
export const BackgroundContext = createContext<BackgroundContextType>({
    optimizedBackground: false,
    setOptimizedBackground: () => { },
});

/**
 * Ключ localStorage для сохранения выбранного режима фоновой подложки.
 */
export const BACKGROUND_STORAGE_KEY = 'optimized_background';
