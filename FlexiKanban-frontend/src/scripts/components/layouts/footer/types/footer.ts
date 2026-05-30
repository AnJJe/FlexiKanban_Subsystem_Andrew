/**
 * @module TypesFooter
 * @description Набор типов и интерфейсов соответствующей части приложения.
 */

/**
 * Контактная информация футера.
 */
export interface Contact {
    /** Тип контактного значения. */
    type: 'email' | 'phone';
    /** Отображаемое значение контакта. */
    value: string;
    /** Идентификатор иконки Material Icons. */
    icon: string;
}

/**
 * Навигационная ссылка футера.
 */
export interface NavigationLink {
    /** Внутренний маршрут приложения. */
    path: string;
    /** Подпись ссылки. */
    label: string;
    /** Идентификатор иконки Material Icons. */
    icon: string;
}

/**
 * Документ для скачивания из футера.
 */
export interface Document {
    /** Путь к документу. */
    path: string;
    /** Подпись документа. */
    label: string;
    /** Идентификатор иконки Material Icons. */
    icon: string;
}

/**
 * Поддерживаемые типы секций футера.
 */
export type FooterSectionType = 'navigation' | 'contacts' | 'documents';

/**
 * Секция футера.
 */
export interface FooterSection {
    /** Заголовок секции. */
    title: string;
    /** Идентификатор иконки Material Icons. */
    icon: string;
    /** Тип рендеримого содержимого секции. */
    type: FooterSectionType;
}
