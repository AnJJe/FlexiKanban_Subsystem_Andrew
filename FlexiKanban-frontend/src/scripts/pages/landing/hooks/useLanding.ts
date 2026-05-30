/**
 * @module HooksUselanding
 * @description Хук с логикой состояния и поведением лендинга.
 */

import { useEffect } from 'react';

import { LANDING_DOCUMENT_TITLE, LANDING_VIEW_MODEL } from '../constants/landing.constants';
import type { LandingViewProps } from '../types/landing';

/**
 * Хук useLanding.
 * Устанавливает заголовок страницы и возвращает готовую модель представления лендинга.
 * @returns {LandingViewProps} Готовые данные для компонента LandingView.
 */
export const useLanding = (): LandingViewProps => {
    // Синхронизируем title документа с лендингом.
    useEffect(() => {
        document.title = LANDING_DOCUMENT_TITLE;
    }, []);

    return LANDING_VIEW_MODEL;
};
