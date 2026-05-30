/**
 * @module board/types
 * @description Типы данных для страницы канбан-доски.
 * Основаны на Swagger-схемах project-service и chat-service.
 */

// ─── Тип чата (из project-service-swagger.json / chat-service-swagger.json) ───
/**
 * Тип ChatType.
 */
import type { UserChatParticipant } from '../../../types/userChat';

export type ChatType = 'task' | 'kanban' | 'project' | 'user';

// ─── Алерт задачи (из domain.TaskAlert в project-service-swagger.json) ───
/**
 * Интерфейс TaskAlert.
 */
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

// ─── Файл задачи (из domain.TaskFile в project-service-swagger.json) ───
/**
 * Интерфейс TaskFile.
 */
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

// ─── Узел иерархического пути задачи (из domain.TaskPathNode в project-service-swagger.json) ───
/**
 * Интерфейс TaskPathNode.
 */
export interface TaskPathNode {
    /** Уникальный идентификатор сущности. */
    id?: string;
    /** Тип узла: task, board, project */
    kind?: string;
    /** Заголовок или название сущности. */
    title?: string;
}

// ─── Типы аналитики (из project-service-swagger.json) ───

/** Результат аналитики по одному аспекту задачи (Kano или MoSCoW) */
export interface TaskAnalysisAspect {
    /** Текстовый комментарий или пояснение. */
    comment?: string;
    /** Среднее значение оценок. */
    rating_average?: number;
    /** Количество полученных оценок. */
    rating_quantity?: number;
    /** Сумма всех оценок. */
    rating_sum?: number;
    /** Текущее состояние или статус сущности. */
    status?: string;
}

/** Запрос на оценку аспекта задачи */
export interface TaskAnalysisAspectRequest {
    /** Текстовый комментарий или пояснение. */
    comment?: string;
    /** Числовая оценка. */
    rating?: number;
    /** Текущее состояние или статус сущности. */
    status: string;
}

/** Параметры запроса отчёта по аналитике задач */
export interface TaskAnalysisQuery {
    /** Нужно ли учитывать вложенные подзадачи. */
    include_subtasks?: boolean;
    /** Список идентификаторов задач. */
    task_ids?: string[];
}

/** Снимок аналитики по задаче (Kano + MoSCoW) */
export interface TaskAnalysisSnapshot {
    /** Данные или оценка по модели Kano. */
    kano?: TaskAnalysisAspect;
    /** Данные или оценка по модели MoSCoW. */
    moscow?: TaskAnalysisAspect;
    /** Идентификатор связанной задачи. */
    task_id?: string;
}

/** Сводная статистика по анализу набора задач */
export interface TaskAnalysisSummary {
    /** Распределение значений по категориям. */
    distribution?: Record<string, number>;
    /** Количество задач, у которых есть оценки. */
    rated_tasks?: number;
    /** Среднее значение оценок. */
    rating_average?: number;
    /** Количество полученных оценок. */
    rating_quantity?: number;
    /** Сумма всех оценок. */
    rating_sum?: number;
}

/** Полный отчёт об анализе задач доски */
export interface TaskAnalysisReport {
    /** Нужно ли учитывать вложенные подзадачи. */
    include_subtasks?: boolean;
    /** Сводная статистика по Kano. */
    kano_summary?: TaskAnalysisSummary;
    /** Сводная статистика по MoSCoW. */
    moscow_summary?: TaskAnalysisSummary;
    /** Идентификатор корневой задачи. */
    root_task_id?: string;
    /** Список идентификаторов задач, вошедших в область отчета. */
    scope_task_ids?: string[];
    /** Значение поля `tasks`. */
    tasks?: TaskAnalysisSnapshot[];
}

/** Запрос на создание/обновление аналитики задачи */
export interface UpsertTaskAnalysisRequest {
    /** Нужно ли учитывать вложенные подзадачи. */
    include_subtasks?: boolean;
    /** Данные или оценка по модели Kano. */
    kano?: TaskAnalysisAspectRequest;
    /** Данные или оценка по модели MoSCoW. */
    moscow?: TaskAnalysisAspectRequest;
    /** Список идентификаторов задач. */
    task_ids?: string[];
}

/** Колонка канбан-доски */
export interface KanbanColumn {
    /** Уникальный идентификатор сущности. */
    id: string;
    /** Идентификатор связанной доски. */
    board_id: string;
    /** Заголовок или название сущности. */
    title: string;
    /** Цвет колонки в произвольном формате */
    color?: Record<string, unknown>;
    /** Позиция в списке колонок (для сортировки) */
    position: number;
    /** Значение поля `is_deleted`. */
    is_deleted?: boolean;
    /** Текстовый комментарий или пояснение. */
    comment?: string;
    /** Текущее состояние или статус сущности. */
    status?: Record<string, unknown>;
    /** Ключ группировки сущности. */
    group_key?: string;
    /** Список ролей, которым доступна сущность. */
    visible_for_roles?: string[];
    /** Дата и время создания сущности. */
    created_at?: string;
    /** Дата и время последнего обновления сущности. */
    updated_at?: string;
}

/** Задача канбан-доски */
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
    /** Позиция в колонке (для drag-and-drop сортировки) */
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
    /** ID подпроекта, связанного с задачей */
    sub_project_id?: string;
    /** Текущее состояние или статус сущности. */
    status?: Record<string, unknown>;
    /** Произвольные настройки отображения сущности. */
    style?: Record<string, unknown>;
    /** Данные связанного спринта. */
    sprint?: Record<string, unknown>;
    /** Список ролей, которым доступна сущность. */
    visible_for_roles?: string[];
    /** Вложенные файлы задачи */
    files?: TaskFile[];
    /** Иерархический путь к задаче (breadcrumbs) */
    path?: TaskPathNode[];
    /** Алерты задачи */
    alerts?: TaskAlert[];
    /** Идентификатор пользователя, связанного с сущностью. */
    user_id?: string;
    /** Дата и время создания сущности. */
    created_at?: string;
    /** Дата и время последнего обновления сущности. */
    updated_at?: string;
}

/** Ответ при получении списка колонок */
export interface ListColumnsResponse {
    /** Список колонок. */
    columns: KanbanColumn[];
    /** Общее количество элементов в выборке. */
    total: number;
}

/** Ответ при получении списка задач */
export interface ListTasksResponse {
    /** Значение поля `tasks`. */
    tasks: KanbanTask[];
    /** Общее количество элементов в выборке. */
    total: number;
}

/** Запрос на создание колонки */
export interface CreateColumnRequest {
    /** Заголовок или название сущности. */
    title: string;
    /** Цветовое представление сущности. */
    color?: Record<string, unknown>;
    /** Текстовый комментарий или пояснение. */
    comment?: string;
    /** Текущее состояние или статус сущности. */
    status?: Record<string, unknown>;
    /** Ключ группировки сущности. */
    group_key?: string;
    /** Идентификатор используемого шаблона. */
    template_id?: string;
    /** Идентификатор пользователя, связанного с сущностью. */
    user_id?: string;
    /** Список ролей, которым доступна сущность. */
    visible_for_roles?: string[];
}

/** Запрос на обновление колонки */
export interface UpdateColumnRequest {
    /** Заголовок или название сущности. */
    title?: string;
    /** Цветовое представление сущности. */
    color?: Record<string, unknown>;
    /** Текстовый комментарий или пояснение. */
    comment?: string;
    /** Текущее состояние или статус сущности. */
    status?: Record<string, unknown>;
    /** Идентификатор пользователя, связанного с сущностью. */
    user_id?: string;
    /** Список ролей, которым доступна сущность. */
    visible_for_roles?: string[];
}

/** Запрос на создание задачи */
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

/** Запрос на обновление задачи */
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

/** Черновик новой задачи, подготовленный после разделения описания. */
export interface TaskSplitDraft {
    /** Локальный идентификатор элемента для React-списков. */
    id: string;
    /** Заголовок новой задачи. */
    title: string;
    /** Описание новой задачи. */
    description: string;
}

/** Полный payload для применения разделения задачи на несколько карточек. */
export interface ApplyTaskSplitPayload {
    /** Исходная задача, которую пользователь решил разделить. */
    sourceTask: KanbanTask;
    /** Базовые изменения текущей формы, которые нужно применить к первой части и скопировать в новые задачи. */
    baseUpdate: UpdateTaskRequest;
    /** Подготовленные части после разделения. */
    drafts: TaskSplitDraft[];
}

/** Запрос на перемещение задачи в другую колонку/позицию */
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

/** Запрос на создание подпроекта для задачи */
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

/** Параметры поиска/фильтрации задач */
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

/** Запрос на изменение порядка колонок */
export interface ReorderColumnsRequest {
    /** Список идентификаторов колонок. */
    column_ids: string[];
    /** Ключ группировки сущности. */
    group_key?: string;
    /** Идентификатор пользователя, связанного с сущностью. */
    user_id?: string;
}

// ─── Типы чата (реэкспорт из общих типов) ───
export type {
    MessageSenderPayload,
    ChatMessageResponse,
    ListMessagesResponse,
    WSTokenResponse,
} from '../../../types/chat';

// ─── Пропсы view-компонента ───
import { DragStartEvent, DragOverEvent, DragEndEvent, SensorDescriptor, SensorOptions } from '@dnd-kit/core';
import { Board } from '../../../types/board';
import { BoardFile } from '../../../types/boardFile';

/** Пропсы view-компонента страницы доски (принимает все данные и коллбэки от presenter) */
export interface BoardPageViewProps {
    // Данные
    /** Значение поля `board`. */
    board: Board | null;
    /** Список колонок. */
    columns: KanbanColumn[];
    /** Значение поля `tasks`. */
    tasks: KanbanTask[];
    /** Список связанных файлов. */
    files: BoardFile[];
    /** Флаг выполняющейся загрузки. */
    loading: boolean;
    /** Текст ошибки или объект ошибки. */
    error: string | null;
    /** Значение поля `projectId`. */
    projectId: string;
    /** Значение поля `boardId`. */
    boardId: string;

    // Перетаскивание (DnD)
    /** Значение поля `sensors`. */
    sensors: SensorDescriptor<SensorOptions>[];
    /** Значение поля `activeTask`. */
    activeTask: KanbanTask | null;
    /** Активная (перетаскиваемая) колонка — для DragOverlay */
    activeColumn: KanbanColumn | null;
    /** Значение поля `recentlyDroppedColumnId`. */
    recentlyDroppedColumnId: string | null;
    /** Значение поля `handleDragStart`. */
    handleDragStart: (event: DragStartEvent) => void;
    /** Значение поля `handleDragOver`. */
    handleDragOver: (event: DragOverEvent) => void;
    /** Значение поля `handleDragEnd`. */
    handleDragEnd: (event: DragEndEvent) => void;

    // Колонки
    /** Значение поля `handleCreateColumn`. */
    handleCreateColumn: (data: CreateColumnRequest) => Promise<void>;
    /** Значение поля `handleDeleteColumn`. */
    handleDeleteColumn: (columnId: string) => Promise<void>;
    /** Значение поля `handleUpdateColumn`. */
    handleUpdateColumn: (columnId: string, title: string) => Promise<void>;
    /** Значение поля `handleUpdateColumnColor`. */
    handleUpdateColumnColor: (columnId: string, color: Record<string, unknown>) => Promise<void>;
    /** Значение поля `isAddColumnOpen`. */
    isAddColumnOpen: boolean;
    /** Значение поля `setIsAddColumnOpen`. */
    setIsAddColumnOpen: (open: boolean) => void;

    // Задачи
    /** Значение поля `getTasksForColumn`. */
    getTasksForColumn: (columnId: string) => KanbanTask[];
    /** Значение поля `handleCreateTask`. */
    handleCreateTask: (data: CreateTaskRequest) => Promise<void>;
    /** Значение поля `handleUpdateTask`. */
    handleUpdateTask: (taskId: string, data: UpdateTaskRequest) => Promise<void>;
    /** Значение поля `handleDeleteTask`. */
    handleDeleteTask: (taskId: string) => Promise<void>;
    /** Значение поля `handleSplitTask`. */
    handleSplitTask: (payload: ApplyTaskSplitPayload) => Promise<void>;
    /** Значение поля `addTaskColumnId`. */
    addTaskColumnId: string | null;
    /** Значение поля `setAddTaskColumnId`. */
    setAddTaskColumnId: (columnId: string | null) => void;
    /** Значение поля `detailTask`. */
    detailTask: KanbanTask | null;
    /** Признак догрузки расширенных данных задачи отдельным GET-запросом. */
    detailTaskLoading: boolean;
    /** РЎРїСЂР°РІРѕС‡РЅРёРє СѓС‡Р°СЃС‚РЅРёРєРѕРІ РїСЂРѕРµРєС‚Р° РґР»СЏ РІС‹Р±РѕСЂР° РёСЃРїРѕР»РЅРёС‚РµР»РµР№ Рё СЂРµРІСЊСЋРµСЂРѕРІ. */
    projectUsers: UserChatParticipant[];
    /** Р¤Р»Р°Рі Р·Р°РіСЂСѓР·РєРё СЃРїСЂР°РІРѕС‡РЅРёРєР° СѓС‡Р°СЃС‚РЅРёРєРѕРІ РїСЂРѕРµРєС‚Р°. */
    projectUsersLoading: boolean;
    /** Значение поля `setDetailTask`. */
    setDetailTask: (task: KanbanTask | null) => void;

    // Файлы
    /** Значение поля `handleUploadFile`. */
    handleUploadFile: (file: File) => Promise<void>;
    /** Значение поля `handleDeleteFile`. */
    handleDeleteFile: (fileId: string) => Promise<void>;
    /** Значение поля `handleDownloadFile`. */
    handleDownloadFile: (fileId: string) => Promise<void>;

    // Поиск
    /** Значение поля `searchQuery`. */
    searchQuery: string;
    /** Значение поля `setSearchQuery`. */
    setSearchQuery: (query: string) => void;
    /** Режим поиска: level (текущая доска) или deep (рекурсивный) */
    searchMode: 'level' | 'deep';
    /** Установить режим поиска */
    setSearchMode: (mode: 'level' | 'deep') => void;
    /** Результаты серверного поиска */
    searchedTasks: KanbanTask[];
    /** Общее количество найденных задач */
    searchTotal: number;
    /** Флаг загрузки серверного поиска */
    searchLoading: boolean;
    /** Активен ли серверный поиск (есть непустые фильтры) */
    isServerSearchActive: boolean;
    /** Идентификатор задачи, которую нужно подсветить после перехода на доску. */
    routeHighlightTaskId: string | null;
    /** Удаляет одноразовый route-параметр подсветки после применения эффекта. */
    clearRouteHighlightTask: () => void;

    // Навигация
    /** Значение поля `handleGoBack`. */
    handleGoBack: () => void;

    // Подпроект
    /** Значение поля `handleCreateSubProject`. */
    handleCreateSubProject: (taskId: string, title: string) => Promise<void>;
    /** Значение поля `handleNavigateToSubProject`. */
    handleNavigateToSubProject: (subProjectId: string) => void;
    /** Навигация к точной доске задачи из deep-поиска. */
    handleNavigateToDeepSearchTask: (task: KanbanTask) => Promise<void>;
}
