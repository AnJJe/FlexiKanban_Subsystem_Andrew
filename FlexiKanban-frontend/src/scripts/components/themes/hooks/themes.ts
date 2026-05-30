/**
 * @module HooksThemes
 * @description Хук с логикой состояния и поведением соответствующей части приложения.
 */

import { ThemesConfig } from "../types/themes";

/**
 * Конфигурация тем оформления
 * @typedef {Object} ThemesConfig
 * @property {string} LIGHT - Светлая тема
 * @property {string} DARK - Темная тема
 */
export const THEMES: ThemesConfig = {
    LIGHT: 'light',
    DARK: 'dark',
} as const;