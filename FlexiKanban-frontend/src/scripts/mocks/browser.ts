/**
 * @module mocks/browser
 * @description Настройка MSW (Mock Service Worker) для браузерного окружения.
 * Воркер активируется в main.tsx при VITE_USE_MOCKS=true.
 */
import { setupWorker } from 'msw/browser';
import { handlers } from './handlers';

/** Экземпляр MSW-воркера со всеми зарегистрированными обработчиками */
export const worker = setupWorker(...handlers);
