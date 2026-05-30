/**
 * @module TypesHeader
 * @description Набор типов и интерфейсов соответствующей части приложения.
 */

/**
 * Пропсы компонента Header.
 */
export interface HeaderProps {
    /** Переключает тему интерфейса. */
    toggleTheme: () => void;
    /** Текущая тема интерфейса. */
    theme: string;
    /** Открывает глобальную DM-модалку. */
    onOpenMessages: () => void;
}

/**
 * Общие поля элемента шапки.
 */
interface BaseHeaderLink {
    /** Отображаемый текст элемента. */
    label: string;
    /** Идентификатор иконки Material Icons. */
    icon: string;
}

/**
 * Конфигурация навигационной ссылки шапки.
 */
export interface HeaderNavigationLink extends BaseHeaderLink {
    /** Тип элемента шапки. */
    type: 'navigation';
    /** Внутренний маршрут приложения. */
    path: string;
}

/**
 * Поддерживаемые действия шапки.
 */
export type HeaderAction = 'toggleTheme' | 'logout' | 'openMessages';

/**
 * Конфигурация action-элемента шапки.
 */
export interface HeaderActionLink extends BaseHeaderLink {
    /** Тип элемента шапки. */
    type: 'action';
    /** Действие, которое нужно выполнить по клику. */
    action: HeaderAction;
}

/**
 * Объединённый тип элемента шапки.
 */
export type HeaderLink = HeaderNavigationLink | HeaderActionLink;
