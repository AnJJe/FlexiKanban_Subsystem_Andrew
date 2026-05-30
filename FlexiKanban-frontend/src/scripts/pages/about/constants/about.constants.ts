/**
 * @module AboutConstants
 * @description Статический контент и анимационные конфигурации страницы "О нас".
 */

import { AboutViewProps } from '../types/about';

/**
 * Готовая модель представления страницы "О нас".
 * Хранится отдельно от hook, чтобы не смешивать статический контент и побочные эффекты.
 */
export const ABOUT_VIEW_MODEL: AboutViewProps = {
    pageTitle: 'О FlexiKanban',
    strongPoints: [
        'Ориентация на клиента',
        'Инновации',
        'Качество',
        'Гибкость',
        'Эффективность',
    ],
    tools: [
        'Канбан доска',
        'Анализ Кано',
        'MoSCoW анализ',
    ],
    contactEmail: 'flexikanban@gmail.com',
    content: {
        missionTitle: 'Наша миссия',
        missionDescription: 'Предоставить организациям мощные и гибкие инструменты для управления проектами, позволяющие оптимизировать процессы и достигать максимальных результатов.',
        toolsTitle: 'Наши инструменты',
        ctaDescription: 'Остались вопросы или предложения? Мы всегда открыты для общения!',
        contactLinkLabel: 'Напишите нам!',
    },
    icons: {
        widgets: 'widgets',
        email: 'email',
        star: 'star',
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
        contentSection: {
            hidden: { opacity: 0, y: 20 },
            visible: { opacity: 1, y: 0 },
        },
        missionBlock: {
            initial: { opacity: 0, x: -30 },
            animate: { opacity: 1, x: 0 },
            transition: { duration: 0.6, delay: 0.2 },
        },
        valuesGrid: {
            hidden: {},
            visible: {
                transition: {
                    staggerChildren: 0.1,
                },
            },
        },
        valueCard: {
            variants: {
                hidden: { opacity: 0, y: 20 },
                visible: { opacity: 1, y: 0 },
            },
            hover: {
                scale: 1.05,
                y: -5,
                boxShadow: 'var(--card-hover-shadow)',
            },
            tap: { scale: 0.95 },
            transition: { duration: 0.4 },
        },
        cta: {
            initial: { opacity: 0, y: 20 },
            animate: { opacity: 1, y: 0 },
            transition: { duration: 0.8, delay: 0.3 },
            hover: { scale: 1.05 },
        },
        toolCard: {
            hover: { rotate: 2 },
        },
        emailLink: {
            hover: { scale: 1.1, rotate: 2 },
        },
    },
};
