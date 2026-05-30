/**
 * @module board/components/task-detail-modal.utils
 * @description Вспомогательные типы и функции для модального окна деталей задачи.
 */

import { KanbanTask, TaskAlert, TaskPathNode } from '../types/board';
import type { UserChatParticipant } from '../../../types/userChat';

/**
 * Опция выбора родительской задачи в пользовательской форме.
 */
export interface ParentTaskOption {
    /** Идентификатор задачи. */
    id: string;
    /** Заголовок задачи для отображения в интерфейсе. */
    title: string;
    /** Признак внешней задачи, которой нет среди карточек текущей доски. */
    isExternal?: boolean;
}

/**
 * Опция участника проекта для выбора исполнителей и ревьюеров.
 */
export interface TeamMemberOption {
    /** UUID пользователя. */
    id: string;
    /** Человекочитаемая подпись. */
    label: string;
    /** Email пользователя для поиска и отображения. */
    email?: string;
}

/**
 * Преобразует профиль участника проекта в опцию для Autocomplete.
 * @param participant - Профиль участника проекта
 * @returns Опция выбора для UI
 */
export const buildTeamMemberOption = (participant: UserChatParticipant): TeamMemberOption => {
    const resolvedEmail = participant.email?.trim() || undefined;
    const resolvedLabel = participant.display_name.trim() || resolvedEmail || participant.user_id;

    return {
        id: participant.user_id,
        label: resolvedLabel,
        email: resolvedEmail,
    };
};

/**
 * Создаёт временную опцию, если в задаче уже сохранён UUID, но профиль из справочника ещё не загружен.
 * @param userId - UUID участника
 * @returns Резервная опция для отображения
 */
export const buildFallbackTeamMemberOption = (userId: string): TeamMemberOption => ({
    id: userId,
    label: userId,
});

/**
 * Формирует полный набор опций участников проекта, не теряя уже выбранные UUID.
 * @param projectUsers - Участники проекта
 * @param selectedUserIds - UUID, которые уже стоят в форме
 * @returns Список опций для dropdown
 */
export const buildAvailableTeamMemberOptions = (
    projectUsers: readonly UserChatParticipant[],
    selectedUserIds: readonly string[],
): TeamMemberOption[] => {
    const optionsById = new Map<string, TeamMemberOption>();

    for (const participant of projectUsers) {
        const option = buildTeamMemberOption(participant);
        optionsById.set(option.id, option);
    }

    for (const userId of selectedUserIds) {
        if (!optionsById.has(userId)) {
            optionsById.set(userId, buildFallbackTeamMemberOption(userId));
        }
    }

    return Array.from(optionsById.values());
};

/**
 * Сопоставляет UUID из формы с опциями Autocomplete.
 * @param selectedUserIds - UUID выбранных участников
 * @param availableOptions - Набор доступных опций
 * @returns Список выбранных объектов для value
 */
export const resolveSelectedTeamMemberOptions = (
    selectedUserIds: readonly string[],
    availableOptions: readonly TeamMemberOption[],
): TeamMemberOption[] =>
    selectedUserIds.map((userId) =>
        availableOptions.find((option) => option.id === userId)
        ?? buildFallbackTeamMemberOption(userId)
    );

/**
 * Нормализует список строковых значений перед сохранением на сервер.
 * @param values - Исходный список строк
 * @returns Очищенный список без пустых и дублирующихся значений
 */
export const normalizeStringList = (values: readonly string[]): string[] => {
    const uniqueValues = new Set<string>();

    for (const value of values) {
        const normalizedValue = value.trim();
        if (normalizedValue.length === 0) {
            continue;
        }

        uniqueValues.add(normalizedValue);
    }

    return Array.from(uniqueValues);
};

/**
 * Приводит значение даты из API к формату `input[type="date"]`.
 * @param value - Дата из бэкенда
 * @returns Значение в формате `YYYY-MM-DD`
 */
export const formatDateForInput = (value?: string): string => {
    if (!value) {
        return '';
    }

    return value.slice(0, 10);
};

/**
 * Преобразует значение из `input[type="date"]` в строку для backend-контракта.
 * @param value - Значение из поля ввода даты
 * @returns RFC3339-строка либо пустая строка для очистки значения
 */
export const serializeDateForRequest = (value: string): string => {
    const normalizedValue = value.trim();

    return normalizedValue.length > 0
        ? `${normalizedValue}T00:00:00Z`
        : '';
};

/**
 * Нормализует ссылку задачи для безопасного открытия в новой вкладке.
 * @param value - Исходное значение ссылки из задачи
 * @returns Ссылка с протоколом, пригодная для `href`
 */
export const normalizeTaskLinkHref = (value: string): string =>
    /^[a-z][a-z0-9+.-]*:/i.test(value) ? value : `https://${value}`;

/**
 * Собирает опцию выбора родительской задачи из карточки доски.
 * @param task - Задача доски
 * @returns Опция для автодополнения
 */
export const buildParentTaskOption = (task: KanbanTask): ParentTaskOption => ({
    id: task.id,
    title: task.title?.trim() || 'Без названия',
});

/**
 * Возвращает человекочитаемую подпись связанной задачи.
 * @param taskId - Идентификатор задачи
 * @param allTasks - Все задачи текущей доски
 * @returns Опция для выбранной связанной задачи
 */
export const resolveParentTaskOption = (
    taskId: string,
    allTasks: KanbanTask[]
): ParentTaskOption => {
    const relatedTask = allTasks.find((item) => item.id === taskId);

    if (relatedTask) {
        return buildParentTaskOption(relatedTask);
    }

    return {
        id: taskId,
        title: 'Связанная задача вне текущей доски',
        isExternal: true,
    };
};

/**
 * Возвращает подпись родительской задачи для пользовательского интерфейса.
 * @param option - Опция родительской задачи
 * @returns Человекочитаемое название задачи
 */
export const formatParentTaskOptionLabel = (option: ParentTaskOption): string =>
    option.isExternal
        ? `${option.title} (вне текущей доски)`
        : option.title;

/**
 * Возвращает локализованное название типа узла в пути задачи.
 * @param kind - Тип узла из контракта бэкенда
 * @returns Человекочитаемое название узла
 */
const getPathNodeKindLabel = (kind?: string): string => {
    switch (kind) {
        case 'project':
            return 'Проект';
        case 'board':
            return 'Доска';
        case 'task':
            return 'Задача';
        default:
            return 'Узел';
    }
};

/**
 * Формирует подпись breadcrumb-узла задачи.
 * @param node - Узел пути задачи
 * @returns Подпись для отображения в виде chip
 */
export const formatPathNodeLabel = (node: TaskPathNode): string => {
    const resolvedTitle = node.title?.trim() || 'Без названия';
    return `${getPathNodeKindLabel(node.kind)}: ${resolvedTitle}`;
};

/**
 * Подбирает короткий заголовок для backend alert'а задачи.
 * @param alert - Предупреждение задачи
 * @returns Локализованный заголовок предупреждения
 */
export const getTaskAlertTitle = (alert: TaskAlert): string => {
    switch (alert.type) {
        case 'sprint_outside_parent':
            return 'Конфликт спринта';
        default:
            return 'Предупреждение';
    }
};

/**
 * Сравнивает два массива строк по содержимому без учёта порядка.
 * @param a - Первый массив
 * @param b - Второй массив
 * @returns true, если массивы содержат одинаковые элементы
 */
export const arraysEqual = (a: readonly string[], b: readonly string[]): boolean => {
    if (a.length !== b.length) return false;
    const sortedA = [...a].sort();
    const sortedB = [...b].sort();
    return sortedA.every((value, index) => value === sortedB[index]);
};

/**
 * Форматирует ISO-дату в человекочитаемый вид для отображения метаданных.
 * @param value - ISO-строка даты из бэкенда
 * @returns Отформатированная строка или прочерк при отсутствии
 */
export const formatTimestamp = (value?: string): string => {
    if (!value) return '—';

    const date = new Date(value);

    return date.toLocaleString('ru-RU', {
        day: 'numeric',
        month: 'short',
        year: 'numeric',
        hour: '2-digit',
        minute: '2-digit',
    });
};
