/**
 * @module task
 * @description Общие доменные типы задач и task-related API-контрактов.
 */

/** Алерт задачи, который возвращает backend. */
export interface TaskAlert {
    /** Текст сообщения или уведомления. */
    message?: string;
    /** Идентификатор родительской задачи. */
    parent_task_id?: string;
    /** Значение поля `suggested_sprint`. */
    suggested_sprint?: Record<string, unknown>;
    /** Тип сущности или события. */
    type?: string;
}

/** Метаданные файла, прикрепленного к задаче. */
export interface TaskFile {
    /** Уникальный идентификатор сущности. */
    id: string;
    /** Идентификатор связанной задачи. */
    task_id: string;
    /** URL загруженного файла. */
    file_url: string;
    /** MIME-тип или общий тип файла. */
    file_type: string;
    /** Дата и время загрузки файла. */
    uploaded_at: string;
    /** Нужно ли скрывать изображение до подтверждения пользователя. */
    needs_blur?: boolean;
    /** Ожидает ли изображение завершения модерации. */
    moderation_pending?: boolean;
}

/** Узел иерархического пути задачи. */
export interface TaskPathNode {
    /** Уникальный идентификатор сущности. */
    id?: string;
    /** Тип узла: task, board, project. */
    kind?: string;
    /** Заголовок или название сущности. */
    title?: string;
}

/** Задача канбан-доски. */
export interface KanbanTask {
    /** Уникальный идентификатор сущности. */
    id: string;
    /** Идентификатор связанной доски. */
    board_id: string;
    /** Идентификатор связанной колонки. */
    column_id: string;
    /** Заголовок или название сущности. */
    title: string;
    /** Текстовое описание сущности. */
    description?: string;
    /** Позиция в колонке (для drag-and-drop сортировки). */
    position: number;
    /** Приоритет сущности. */
    priority?: 'low' | 'medium' | 'high' | 'critical';
    /** Оценка сложности. */
    difficulty?: string;
    /** Флаг завершенности сущности. */
    done: boolean;
    /** Флаг добавления в избранное. */
    favorite: boolean;
    /** Значение поля `is_deleted`. */
    is_deleted?: boolean;
    /** Значение поля `color_indication`. */
    color_indication?: string;
    /** Список назначенных исполнителей. */
    assignees?: string[];
    /** Список изображений или аватаров исполнителей. */
    assignees_img?: string[];
    /** Список ревьюеров. */
    reviewers?: string[];
    /** Дата начала. */
    start_date?: string;
    /** Дата окончания. */
    end_date?: string;
    /** Текстовый комментарий или пояснение. */
    comment?: string;
    /** Список связанных ссылок. */
    links?: string[];
    /** Список идентификаторов родительских задач. */
    parent_task_ids?: string[];
    /** ID подпроекта, связанного с задачей. */
    sub_project_id?: string;
    /** Текущее состояние или статус сущности. */
    status?: Record<string, unknown>;
    /** Произвольные настройки отображения сущности. */
    style?: Record<string, unknown>;
    /** Данные связанного спринта. */
    sprint?: Record<string, unknown>;
    /** Список ролей, которым доступна сущность. */
    visible_for_roles?: string[];
    /** Вложенные файлы задачи. */
    files?: TaskFile[];
    /** Иерархический путь к задаче (breadcrumbs). */
    path?: TaskPathNode[];
    /** Алерты задачи. */
    alerts?: TaskAlert[];
    /** Идентификатор пользователя, связанного с сущностью. */
    user_id?: string;
    /** Дата и время создания сущности. */
    created_at?: string;
    /** Дата и время последнего обновления сущности. */
    updated_at?: string;
}

/** Ответ при получении списка задач. */
export interface ListTasksResponse {
    /** Список задач. */
    tasks: KanbanTask[];
    /** Общее количество элементов в выборке. */
    total: number;
}

/** Запрос на создание задачи. */
export interface CreateTaskRequest {
    /** Заголовок или название сущности. */
    title: string;
    /** Идентификатор связанной колонки. */
    column_id: string;
    /** Текстовое описание сущности. */
    description?: string;
    /** Приоритет сущности. */
    priority?: string;
    /** Оценка сложности. */
    difficulty?: string;
    /** Флаг завершенности сущности. */
    done?: boolean;
    /** Флаг добавления в избранное. */
    favorite?: boolean;
    /** Значение поля `color_indication`. */
    color_indication?: string;
    /** Список назначенных исполнителей. */
    assignees?: string[];
    /** Список изображений или аватаров исполнителей. */
    assignees_img?: string[];
    /** Список ревьюеров. */
    reviewers?: string[];
    /** Дата начала. */
    start_date?: string;
    /** Дата окончания. */
    end_date?: string;
    /** Текстовый комментарий или пояснение. */
    comment?: string;
    /** Список связанных ссылок. */
    links?: string[];
    /** Список идентификаторов родительских задач. */
    parent_task_ids?: string[];
    /** Идентификатор связанного подпроекта. */
    sub_project_id?: string;
    /** Текущее состояние или статус сущности. */
    status?: Record<string, unknown>;
    /** Произвольные настройки отображения сущности. */
    style?: Record<string, unknown>;
    /** Данные связанного спринта. */
    sprint?: Record<string, unknown>;
    /** Идентификатор пользователя, связанного с сущностью. */
    user_id?: string;
    /** Список ролей, которым доступна сущность. */
    visible_for_roles?: string[];
}

/** Запрос на обновление задачи. */
export interface UpdateTaskRequest {
    /** Заголовок или название сущности. */
    title?: string;
    /** Текстовое описание сущности. */
    description?: string;
    /** Приоритет сущности. */
    priority?: string;
    /** Оценка сложности. */
    difficulty?: string;
    /** Флаг завершенности сущности. */
    done?: boolean;
    /** Флаг добавления в избранное. */
    favorite?: boolean;
    /** Значение поля `color_indication`. */
    color_indication?: string;
    /** Список назначенных исполнителей. */
    assignees?: string[];
    /** Список изображений или аватаров исполнителей. */
    assignees_img?: string[];
    /** Список ревьюеров. */
    reviewers?: string[];
    /** Дата начала. */
    start_date?: string;
    /** Дата окончания. */
    end_date?: string;
    /** Текстовый комментарий или пояснение. */
    comment?: string;
    /** Список связанных ссылок. */
    links?: string[];
    /** Список идентификаторов родительских задач. */
    parent_task_ids?: string[];
    /** Идентификатор связанного подпроекта. */
    sub_project_id?: string;
    /** Текущее состояние или статус сущности. */
    status?: Record<string, unknown>;
    /** Произвольные настройки отображения сущности. */
    style?: Record<string, unknown>;
    /** Данные связанного спринта. */
    sprint?: Record<string, unknown>;
    /** Идентификатор пользователя, связанного с сущностью. */
    user_id?: string;
    /** Список ролей, которым доступна сущность. */
    visible_for_roles?: string[];
}

/** Запрос на перемещение задачи в другую колонку или позицию. */
export interface MoveTaskRequest {
    /** Идентификатор колонки назначения. */
    to_column_id: string;
    /** Позиция элемента в отсортированном списке. */
    position: number;
    /** Список идентификаторов, связанный с полем `ordered_ids`. */
    ordered_ids?: string[];
    /** Идентификатор пользователя, связанного с сущностью. */
    user_id?: string;
}

/** Запрос на создание подпроекта для задачи. */
export interface CreateTaskSubProjectRequest {
    /** Заголовок или название сущности. */
    title?: string;
    /** Текстовый комментарий или пояснение. */
    comment?: string;
    /** Произвольные настройки стиля доски. */
    board_style?: Record<string, unknown>;
    /** Список ролей, которым доступна сущность. */
    visible_for_roles?: string[];
}

/** Параметры поиска и фильтрации задач. */
export interface SearchTasksRequest {
    /** Поисковая строка или фильтрующее значение. */
    query?: string;
    /** Идентификатор связанной колонки. */
    column_id?: string;
    /** Список идентификаторов колонок. */
    column_ids?: string[];
    /** Идентификатор, связанный с полем `assignee_id`. */
    assignee_id?: string;
    /** Идентификатор, связанный с полем `reviewer_id`. */
    reviewer_id?: string;
    /** Приоритет сущности. */
    priority?: string;
    /** Флаг завершенности сущности. */
    done?: boolean;
    /** Флаг добавления в избранное. */
    favorite?: boolean;
    /** Идентификатор, связанный с полем `sprint_id`. */
    sprint_id?: string;
    /** Значение поля `mode`. */
    mode?: string;
    /** Идентификатор пользователя, связанного с сущностью. */
    user_id?: string;
    /** Максимальное количество элементов в ответе. */
    limit?: number;
    /** Смещение для пагинации. */
    offset?: number;
}
