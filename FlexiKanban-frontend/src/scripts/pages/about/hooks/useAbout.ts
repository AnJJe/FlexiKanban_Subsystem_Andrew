/**
 * @module HooksUseAbout
 * @description Хук с логикой состояния и поведением соответствующей части приложения.
 */

import { useEffect } from 'react';

import { ABOUT_VIEW_MODEL } from '../constants/about.constants';
import { AboutViewProps } from '../types/about';

/**
 * Хук для управления данными и побочными эффектами страницы About.
 * @returns {AboutViewProps} Объект с данными для отображения страницы About
 */
export const useAbout = (): AboutViewProps => {
    // Синхронизируем title документа с текущим экраном.
    useEffect(() => {
        document.title = ABOUT_VIEW_MODEL.pageTitle;
    }, []);

    return ABOUT_VIEW_MODEL;
};
