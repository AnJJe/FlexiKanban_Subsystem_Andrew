/**
 * @module HeaderConstants
 * @description Конфигурация навигационных элементов шапки приложения.
 */

import { HeaderActionLink, HeaderLink } from '../types/header';

/**
 * Основные навигационные ссылки шапки.
 */
export const HEADER_LEFT_LINKS: HeaderLink[] = [
    { label: 'Проекты', icon: 'dashboard', type: 'navigation', path: '/projects' },
    { label: 'Сообщения', icon: 'chat_bubble_outline', type: 'action', action: 'openMessages' },
    { label: 'Тема', icon: 'theme', type: 'action', action: 'toggleTheme' },
];

/**
 * Набор ссылок шапки для неавторизованного пользователя.
 */
const HEADER_LOGGED_OUT_LINKS: HeaderLink[] = [
    { label: 'Вход', icon: 'login', type: 'navigation', path: '/login' },
];

/**
 * Набор ссылок шапки для авторизованного пользователя.
 */
const HEADER_LOGGED_IN_LINKS: HeaderLink[] = [
    { label: 'Мой профиль', icon: 'account_circle', type: 'navigation', path: '/profile' },
    { label: 'Выход', icon: 'logout', type: 'action', action: 'logout' },
];

/**
 * Конфигурация авторизационных ссылок шапки.
 */
export const HEADER_AUTH_LINKS: Record<'loggedOut' | 'loggedIn', HeaderLink[]> = {
    loggedOut: HEADER_LOGGED_OUT_LINKS,
    loggedIn: HEADER_LOGGED_IN_LINKS,
};

/**
 * Возвращает `true`, если ссылка шапки является действием открытия сообщений.
 * @param link - Конфигурация ссылки шапки
 * @returns Признак действия открытия DM-модалки
 */
export const isOpenMessagesAction = (link: HeaderLink): link is HeaderActionLink =>
    link.type === 'action' && link.action === 'openMessages';
