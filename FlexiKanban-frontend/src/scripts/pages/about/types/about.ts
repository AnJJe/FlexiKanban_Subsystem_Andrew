/**
 * @module TypesAbout
 * @description Набор типов и интерфейсов соответствующей части приложения.
 */

import { TargetAndTransition, Transition, Variants } from 'framer-motion';

/**
 * Базовая конфигурация анимационного состояния.
 */
export interface AboutMotionPhase {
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
 * Конфигурация анимации карточек ценностей.
 */
export interface AboutValueCardMotion {
    /** Variants-конфигурация появления карточек. */
    variants: Variants;
    /** Анимация при наведении. */
    hover: TargetAndTransition;
    /** Анимация при нажатии. */
    tap: TargetAndTransition;
    /** Базовый transition для карточки. */
    transition: Transition;
}

/**
 * Набор иконок, используемых на странице.
 */
export interface AboutIcons {
    /** Иконка набора инструментов. */
    widgets: string;
    /** Иконка электронной почты. */
    email: string;
    /** Иконка ценности. */
    star: string;
}

/**
 * Текстовый контент страницы "О нас".
 */
export interface AboutContent {
    /** Заголовок блока миссии. */
    missionTitle: string;
    /** Описание миссии. */
    missionDescription: string;
    /** Заголовок блока с инструментами. */
    toolsTitle: string;
    /** Текст блока призыва к действию. */
    ctaDescription: string;
    /** Подпись ссылки для связи. */
    contactLinkLabel: string;
}

/**
 * Полная конфигурация анимаций страницы "О нас".
 */
export interface AboutAnimationConfig {
    /** Анимации страницы целиком. */
    page: AboutMotionPhase;
    /** Анимации заголовка страницы. */
    title: AboutMotionPhase;
    /** Анимации основной контентной секции. */
    contentSection: Variants;
    /** Анимации блока миссии. */
    missionBlock: AboutMotionPhase;
    /** Анимации контейнера ценностей. */
    valuesGrid: Variants;
    /** Анимации карточек ценностей. */
    valueCard: AboutValueCardMotion;
    /** Анимации CTA-блока. */
    cta: AboutMotionPhase;
    /** Анимации карточек инструментов. */
    toolCard: Pick<AboutMotionPhase, 'hover'>;
    /** Анимации ссылки на email. */
    emailLink: Pick<AboutMotionPhase, 'hover'>;
}

/**
 * Интерфейс пропсов для представления About.
 */
export interface AboutViewProps {
    /** Список сильных сторон или ценностей. */
    strongPoints: string[];
    /** Список используемых инструментов. */
    tools: string[];
    /** Текст заголовка страницы. */
    pageTitle: string;
    /** Контактный email для отображения. */
    contactEmail: string;
    /** Текстовый контент страницы. */
    content: AboutContent;
    /** Набор иконок, используемых на странице. */
    icons: AboutIcons;
    /** Набор анимационных конфигураций. */
    animation: AboutAnimationConfig;
}
