/**
 * @module TypesThemes
 * @description Набор типов и интерфейсов соответствующей части приложения.
 */

/**
 * Конфигурация доступных тем оформления приложения
 * @interface ThemesConfig
 * @readonly
 * @property {string} LIGHT - Светлая тема (значение: 'light')
 * @property {string} DARK - Тёмная тема (значение: 'dark')
 */
export interface ThemesConfig {
    readonly LIGHT: 'light';
    readonly DARK: 'dark';
}