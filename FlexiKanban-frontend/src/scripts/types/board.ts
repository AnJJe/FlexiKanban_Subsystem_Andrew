/**
 * @module board
 * @description Типы для работы с досками (boards) в рамках проекта.
 */

/** Доска — основная единица организации задач внутри проекта */
export interface Board {
    /** Уникальный идентификатор сущности. */
    id: string;
    /** Заголовок или название сущности. */
    title: string;
    /** ID проекта, которому принадлежит доска */
    project_id: string;
    /** Порядковый номер доски в списке (для drag-and-drop сортировки) */
    position: number;
    /** Помечена ли доска как удалённая (soft delete) */
    is_deleted: boolean;
    /** Тип доски: kanban, scrum и др. */
    board_type?: string;
    /** ID владельца доски */
    user_id?: string;
    /** Стиль отображения доски (произвольные CSS-параметры) */
    board_style?: Record<string, unknown>;
    /** Текстовый комментарий или пояснение. */
    comment?: string;
    /** ID родительской доски (для вложенных досок) */
    parent_id?: string;
    /** Идентификатор используемого шаблона. */
    template_id?: string;
    /** Текущее состояние или статус сущности. */
    status?: Record<string, unknown>;
    /** Персональные настройки отображения. */
    personal_style?: Record<string, unknown>;
}

/** Структура шаблона доски, возвращаемая backend-сервисом. */
export interface BoardTemplateStructure {
    /** Заголовок доски по умолчанию. */
    title?: string;
    /** Описание доски по умолчанию. */
    comment?: string;
    /** Базовый стиль доски. */
    board_style?: Record<string, unknown>;
    /** Персональный стиль доски. */
    personal_style?: Record<string, unknown>;
    /** Набор статусных полей, который будет применён к новой доске. */
    status?: Record<string, unknown>;
    /** Идентификатор родительской доски, если он зашит в шаблоне. */
    parent_id?: string;
    /** Тип доски по умолчанию. */
    board_type?: string;
    /** Архитектурные слои проекта, сохранённые в шаблоне. */
    project_architecture_layers?: string[];
    /** Типы архитектурных источников проекта, сохранённые в шаблоне. */
    project_architecture_source_types?: string[];
    /** Прочие backend-поля структуры шаблона. */
    [key: string]: unknown;
}

/** Шаблон доски, доступный пользователю. */
export interface BoardTemplate {
    /** Уникальный идентификатор шаблона. */
    id: string;
    /** Идентификатор автора шаблона. */
    author_id: string;
    /** Название шаблона. */
    name: string;
    /** Пользователи, которым разрешено использовать шаблон. */
    who_can_use?: string[];
    /** Описание шаблона. */
    description?: string;
    /** Комментарий к шаблону. */
    comment?: string;
    /** Структура доски, которая будет использоваться при создании. */
    structure?: BoardTemplateStructure;
    /** Служебный статус шаблона. */
    status?: Record<string, unknown>;
}

/** Результат рекомендации шаблона доски для текущего черновика. */
export interface RecommendedBoardTemplate {
    /** Сам шаблон доски. */
    template: BoardTemplate | null;
    /** Оценка релевантности от 0 до 100. */
    score: number;
    /** Совпавшие типы досок. */
    matched_board_types?: string[];
    /** Совпавшие ключи статуса. */
    matched_status_keys?: string[];
    /** Совпавшие ключи стиля доски. */
    matched_board_style_keys?: string[];
    /** Совпавшие ключи персонального стиля. */
    matched_personal_style_keys?: string[];
    /** Совпавшие архитектурные сигналы проекта. */
    matched_project_signals?: string[];
}

/** Ответ backend-сервиса со списком доступных шаблонов досок. */
export interface BoardTemplateListResponse {
    /** Список шаблонов. */
    templates: BoardTemplate[];
    /** Общее количество шаблонов. */
    total: number;
}

/** Запрос на рекомендацию шаблонов доски по черновику. */
export interface RecommendBoardTemplatesPayload {
    /** Планируемый заголовок доски. */
    title?: string;
    /** Планируемое описание доски. */
    comment?: string;
    /** Черновой статус доски. */
    status?: Record<string, unknown>;
    /** Черновой стиль доски. */
    board_style?: Record<string, unknown>;
    /** Черновой персональный стиль доски. */
    personal_style?: Record<string, unknown>;
    /** Предполагаемый тип доски. */
    board_type?: string;
    /** Максимальное число рекомендаций. */
    limit?: number;
}

/** Ответ backend-сервиса с рекомендованными шаблонами досок. */
export interface RecommendedBoardTemplateListResponse {
    /** Список рекомендаций. */
    templates: RecommendedBoardTemplate[];
    /** Общее количество рекомендаций. */
    total: number;
}

/** Допустимые типы досок. Backend также поддерживает пользовательские строковые значения. */
export type BoardType = 'kanban' | 'scrum' | (string & {});
