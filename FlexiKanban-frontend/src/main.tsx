/**
 * @module Главная точка входа приложения
 * @description Корневой модуль инициализации React-приложения
 *
 * @file
 * Этот файл выполняет:
 * 1. Импорт глобальных стилей
 * 2. Создание корневого DOM-узла
 * 3. Рендеринг основного компонента приложения
 * 4. Подключение строгого режима React
 */

import { StrictMode } from 'react'
import { createRoot } from 'react-dom/client'
import './index.scss'
import { StyledEngineProvider } from '@mui/material/styles';
import { App } from './App.tsx'

import { initializeTheme } from "./scripts/components/themes/views/themes.ts";
import { before } from "./before.ts";
import { AuthProvider } from './scripts/context/AuthContext.tsx';

/**
 * Корневой DOM-элемент приложения.
 * @constant {HTMLElement}
 * @default document.getElementById('root')
 */
const rootElement = document.getElementById('root')

/**
 * Инициализация темы ДО рендера приложения
 */
const initialTheme = initializeTheme();

before();

/**
 * Инициализирует и рендерит корневой компонент приложения.
 * @function
 *
 * @example
 * // HTML-структура должна содержать элемент с id="root"
 * <div id="root"></div>
 *
 * @throws {Error} Если элемент с id="root" не найден в DOM
 *
 * @description
 * - Использует StrictMode для дополнительных проверок
 * - Подключает глобальные стили из index.scss
 * - Рендерит компонент {@link App} как корневой
 */
/**
 * Активирует MSW (Mock Service Worker), если задана переменная VITE_USE_MOCKS=true.
 * Запускается асинхронно до первого рендера приложения.
 * При ошибке запуска сервис-воркера приложение всё равно рендерится.
 */
async function enableMocking() {
    // В Vite переменные окружения доступны через import.meta.env
    if (import.meta.env.VITE_USE_MOCKS !== 'true') {
        return;
    }
    const { worker } = await import('./scripts/mocks/browser');

    // Запускаем воркер с таймаутом 2 с — если не успел, продолжаем без моков
    try {
        await Promise.race([
            worker.start({
                serviceWorker: {
                    url: '/mockServiceWorker.js',
                },
                onUnhandledRequest: 'bypass',
            }),
            new Promise((_, reject) => setTimeout(() => reject(new Error('MSW start timeout')), 2000))
        ]);
        console.log('[MSW] Mock Service Worker запущен успешно');
    } catch (err) {
        console.error('[MSW] Не удалось запустить Mock Service Worker (или истёк таймаут)', err);
        // Продолжаем рендер даже если MSW не запустился
    }
}

enableMocking().finally(() => {
    createRoot(rootElement!).render(
        <StrictMode>
            <StyledEngineProvider injectFirst>
                <AuthProvider>
                    <App initialTheme={initialTheme} />
                </AuthProvider>
            </StyledEngineProvider>
        </StrictMode>,
    )
});
