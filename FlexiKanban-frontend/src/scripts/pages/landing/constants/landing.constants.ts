/**
 * @module LandingConstants
 * @description Статическая модель представления лендинга и связанные с ней константы.
 */

import type { LandingViewProps } from '../types/landing';

/** Заголовок вкладки для лендинга. */
export const LANDING_DOCUMENT_TITLE = 'FlexiKanban';

/**
 * Готовая модель представления лендинга.
 * Вынесена в отдельный модуль, чтобы view не хранил статический контент внутри JSX.
 */
export const LANDING_VIEW_MODEL: LandingViewProps = {
    hero: {
        title: 'FlexiKanban',
        description: 'Управляйте проектами легко и эффективно. Гибкая система для вашей продуктивности.',
        cta: {
            label: 'Начать работу',
            to: '/login',
        },
    },
    features: [
        {
            id: 'simplicity',
            title: 'Простота',
            description: 'Интуитивный интерфейс, понятный с первых минут.',
        },
        {
            id: 'flexibility',
            title: 'Гибкость',
            description: 'Настраивайте доски под свои нужды и процессы.',
        },
        {
            id: 'speed',
            title: 'Скорость',
            description: 'Мгновенная работа и синхронизация в реальном времени.',
        },
    ],
};
