/**
 * @module UseBackground
 * @description Хук доступа к контексту фонового режима приложения.
 */

import { useContext } from 'react';
import { BackgroundContext } from './background-context';

/**
 * Возвращает значение контекста фонового режима приложения.
 */
export const useBackground = () => useContext(BackgroundContext);
