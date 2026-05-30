/**
 * @module TypesLanding
 * @description Набор типов и интерфейсов соответствующей части приложения.
 */

/**
 * Конфигурация главного действия на лендинге.
 */
export interface LandingCta {
    /** Текст кнопки или ссылки действия. */
    label: string;
    /** Целевой маршрут действия. */
    to: string;
}

/**
 * Контент hero-секции лендинга.
 */
export interface LandingHero {
    /** Главный заголовок лендинга. */
    title: string;
    /** Краткое описание продукта. */
    description: string;
    /** Основное действие пользователя. */
    cta: LandingCta;
}

/**
 * Описание одной карточки преимуществ лендинга.
 */
export interface LandingFeature {
    /** Уникальный идентификатор карточки. */
    id: string;
    /** Заголовок преимущества. */
    title: string;
    /** Поясняющий текст преимущества. */
    description: string;
}

/**
 * Пропсы компонента представления лендинга.
 */
export interface LandingViewProps {
    /** Контент hero-секции. */
    hero: LandingHero;
    /** Список преимуществ продукта. */
    features: LandingFeature[];
}
