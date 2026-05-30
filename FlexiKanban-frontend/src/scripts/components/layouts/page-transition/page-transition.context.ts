/**
 * @module PageTransitionContext
 * @description Контекст и хук доступа к состоянию анимации переходов между страницами.
 */

import { createContext, useContext } from 'react';

interface PageTransitionContextValue {
    /** Завершилась ли текущая анимация page-transition. */
    isTransitionComplete: boolean;
}

/**
 * React-контекст состояния анимации переходов между страницами.
 */
export const PageTransitionContext = createContext<PageTransitionContextValue>({
    isTransitionComplete: false,
});

/**
 * Возвращает текущее состояние завершенности page-transition.
 */
export const usePageTransition = () => useContext(PageTransitionContext);
