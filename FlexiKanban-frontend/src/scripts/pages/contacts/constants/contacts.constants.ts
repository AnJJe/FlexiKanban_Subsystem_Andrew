/**
 * @module ContactsConstants
 * @description Статический контент и анимационные конфигурации страницы контактов.
 */

import { ContactsViewProps } from '../types/contact';

/**
 * Готовая модель представления страницы контактов.
 * Вынесена в отдельный модуль, чтобы не перегружать hook статическими данными.
 */
export const CONTACTS_VIEW_MODEL: ContactsViewProps = {
    categories: {
        email: 'Электронная почта',
        social: 'Мы в телеграме',
    },
    icons: {
        mail: 'mail',
        social: 'send',
        default: 'link',
        responseTime: 'history_toggle_off',
    },
    sections: [
        {
            id: 'emails',
            category: 'Электронная почта',
            items: [
                {
                    id: 'support-email',
                    label: 'Техническая поддержка:',
                    value: 'flexikanban@gmail.com',
                    icon: 'support',
                },
                {
                    id: 'company-email',
                    label: 'Общая почта организации:',
                    value: 'anyflexsolutions@gmail.com',
                    icon: 'business',
                },
                {
                    id: 'owner-email',
                    label: 'Почта владельца сайта:',
                    value: 'dimakurenkov333@gmail.com',
                    icon: 'person',
                },
            ],
        },
        {
            id: 'socials',
            category: 'Мы в телеграме',
            items: [
                {
                    id: 'telegram-group',
                    label: 'Группа:',
                    value: 'FlexiKanbanGroup',
                    link: 'https://t.me/+tjxnT0XSr6owN2Ri',
                    icon: 'group',
                },
                {
                    id: 'telegram-channel',
                    label: 'Канал:',
                    value: 'FlexiKanban',
                    link: 'https://t.me/+YkOjBYjTXigwZWVi',
                    icon: 'campaign',
                },
            ],
        },
    ],
    content: {
        title: 'Контакты',
        additionalInfo: 'Мы стремимся отвечать на все обращения в течение 72 часов',
    },
    animation: {
        page: {
            initial: { opacity: 0 },
            animate: { opacity: 1 },
            exit: { opacity: 0 },
        },
        title: {
            initial: { scale: 0.9 },
            animate: { scale: 1 },
            transition: { duration: 0.5 },
        },
        content: {
            hidden: { opacity: 0, y: 20 },
            visible: { opacity: 1, y: 0 },
        },
        sectionTitle: {
            hover: { x: 5 },
        },
        item: {
            hover: { scale: 1.02 },
        },
        additionalInfo: {
            initial: { opacity: 0 },
            animate: { opacity: 1 },
            transition: { delay: 0.2 },
            hover: { scale: 1.01 },
        },
    },
};
