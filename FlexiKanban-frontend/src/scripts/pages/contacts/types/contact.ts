/**
 * @module TypesContact
 * @description Набор типов и интерфейсов соответствующей части приложения.
 */

import { TargetAndTransition, Transition, Variants } from 'framer-motion';

/**
 * Базовая конфигурация анимационного состояния.
 */
export interface ContactsMotionPhase {
    /** Начальное состояние анимации. */
    initial: TargetAndTransition;
    /** Основное состояние анимации. */
    animate: TargetAndTransition;
    /** Состояние при размонтировании. */
    exit?: TargetAndTransition;
    /** Настройки перехода. */
    transition?: Transition;
    /** Состояние при наведении. */
    hover?: TargetAndTransition;
}

/**
 * Категории контактной информации.
 */
export interface ContactsCategories {
    /** Категория электронной почты. */
    email: string;
    /** Категория социальных сетей. */
    social: string;
}

/**
 * Элемент контактной информации.
 */
export interface ContactItemType {
    /** Уникальный идентификатор элемента. */
    id: string;
    /** Человекочитаемая подпись. */
    label: string;
    /** Основное значение соответствующего поля. */
    value: string;
    /** Ссылка на внешний ресурс или навигационный адрес. */
    link?: string;
    /** Иконка или ссылка на нее. */
    icon?: string;
}

/**
 * Секция контактной информации.
 */
export interface ContactSection {
    /** Уникальный идентификатор секции. */
    id: string;
    /** Категория, к которой относится сущность. */
    category: string;
    /** Набор связанных элементов. */
    items: ContactItemType[];
}

/**
 * Конфигурация иконок интерфейса.
 */
export interface ContactsIcons {
    /** Иконка секции email. */
    mail: string;
    /** Иконка секции соцсетей. */
    social: string;
    /** Иконка по умолчанию для элемента. */
    default: string;
    /** Иконка блока времени ответа. */
    responseTime: string;
}

/**
 * Текстовый контент страницы контактов.
 */
export interface ContactsContent {
    /** Заголовок страницы. */
    title: string;
    /** Текст дополнительного информационного блока. */
    additionalInfo: string;
}

/**
 * Полная конфигурация анимаций для страницы контактов.
 */
export interface ContactsAnimationConfig {
    /** Анимации страницы целиком. */
    page: ContactsMotionPhase;
    /** Анимации заголовка. */
    title: ContactsMotionPhase;
    /** Variants-конфигурация основной секции контактов. */
    content: Variants;
    /** Анимации заголовков секций. */
    sectionTitle: Pick<ContactsMotionPhase, 'hover'>;
    /** Анимации элементов списка. */
    item: Pick<ContactsMotionPhase, 'hover'>;
    /** Анимации дополнительного информационного блока. */
    additionalInfo: ContactsMotionPhase;
}

/**
 * Пропсы для компонента ContactsView.
 */
export interface ContactsViewProps {
    /** Секции с контактной информацией. */
    sections: ContactSection[];
    /** Набор категорий контактных данных. */
    categories: ContactsCategories;
    /** Набор иконок, используемых на странице. */
    icons: ContactsIcons;
    /** Текстовый контент страницы. */
    content: ContactsContent;
    /** Набор анимационных конфигураций. */
    animation: ContactsAnimationConfig;
}
