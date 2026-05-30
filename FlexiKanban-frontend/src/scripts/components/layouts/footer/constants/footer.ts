/**
 * @module FooterConstants
 * @description Конфигурация и статические данные футера приложения.
 */

import { Contact, Document, FooterSection, NavigationLink } from '../types/footer';

/**
 * Контактная информация приложения.
 */
export const APP_CONTACTS: Contact[] = [
    {
        type: 'email',
        value: 'flexikanban@gmail.com',
        icon: 'mail',
    },
    {
        type: 'phone',
        value: '8 (888) 888 88-88',
        icon: 'call',
    },
];

/**
 * Внутренняя навигация из футера.
 */
export const NAVIGATION_LINKS: NavigationLink[] = [
    {
        path: '/about',
        label: 'О нас',
        icon: 'chevron_right',
    },
    {
        path: '/contacts',
        label: 'Контакты',
        icon: 'chevron_right',
    },
];

/**
 * Список документов, открываемых из футера.
 */
export const DOCUMENTS: Document[] = [
    {
        path: `${import.meta.env.BASE_URL}pdf/user_agreement.pdf`,
        label: 'Пользовательское соглашение',
        icon: 'article',
    },
    {
        path: `${import.meta.env.BASE_URL}pdf/personal_data_processing_policy.pdf`,
        label: 'Политика об обработке персональных данных',
        icon: 'security',
    },
];

/**
 * Конфигурация секций футера.
 */
export const FOOTER_SECTIONS: FooterSection[] = [
    {
        title: 'Основная информация',
        icon: 'info',
        type: 'navigation',
    },
    {
        title: 'Быстрые контакты',
        icon: 'contacts',
        type: 'contacts',
    },
    {
        title: 'Документы',
        icon: 'description',
        type: 'documents',
    },
];

/**
 * Текст копирайта футера.
 */
export const COPYRIGHT_TEXT = `© ${new Date().getFullYear()} FlexiKanban. All rights reserved`;
