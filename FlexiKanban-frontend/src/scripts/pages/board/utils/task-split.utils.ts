/**
 * @module TaskSplitUtils
 * @description Утилиты подготовки данных для разделения задачи на несколько карточек.
 */

import type {
    ApplyTaskSplitPayload,
    CreateTaskRequest,
    KanbanTask,
    UpdateTaskRequest,
} from '../types/board';

/**
 * Нормализует черновики после редактирования пользователем.
 * @param drafts - Черновики разделенных задач
 * @returns Очищенный список непустых частей
 */
export function normalizeSplitDrafts(drafts: ApplyTaskSplitPayload['drafts']) {
    return drafts
        .map((draft) => ({
            ...draft,
            title: draft.title.trim(),
            description: draft.description.trim(),
        }))
        .filter((draft) => draft.title.length > 0 && draft.description.length > 0);
}

/**
 * Подготавливает payload обновления для исходной задачи.
 * @param baseUpdate - Изменения текущей формы модального окна
 * @param firstDraft - Первая часть разделения, остающаяся у исходной карточки
 * @returns Payload для `PUT /tasks/{taskId}`
 */
export function buildSplitUpdatePayload(
    baseUpdate: UpdateTaskRequest,
    firstDraft: ApplyTaskSplitPayload['drafts'][number]
): UpdateTaskRequest {
    return {
        ...baseUpdate,
        title: firstDraft.title,
        description: firstDraft.description,
    };
}

/**
 * Подготавливает payload создания новой задачи из очередной части разделения.
 * @param sourceTask - Исходная задача до разделения
 * @param baseUpdate - Базовые изменения текущей формы
 * @param draft - Черновик новой задачи
 * @returns Payload для `POST /tasks`
 */
export function buildSplitCreatePayload(
    sourceTask: KanbanTask,
    baseUpdate: UpdateTaskRequest,
    draft: ApplyTaskSplitPayload['drafts'][number]
): CreateTaskRequest {
    // Не копируем sub_project_id в новые части, чтобы одна вложенная доска
    // не оказалась привязана сразу к нескольким карточкам после разделения.
    return {
        title: draft.title,
        column_id: sourceTask.column_id,
        description: draft.description,
        priority: baseUpdate.priority ?? sourceTask.priority,
        difficulty: baseUpdate.difficulty ?? sourceTask.difficulty,
        done: baseUpdate.done ?? sourceTask.done,
        favorite: baseUpdate.favorite ?? sourceTask.favorite,
        color_indication: baseUpdate.color_indication ?? sourceTask.color_indication,
        assignees: baseUpdate.assignees ?? sourceTask.assignees,
        assignees_img: sourceTask.assignees_img,
        reviewers: baseUpdate.reviewers ?? sourceTask.reviewers,
        start_date: baseUpdate.start_date ?? sourceTask.start_date,
        end_date: baseUpdate.end_date ?? sourceTask.end_date,
        comment: baseUpdate.comment ?? sourceTask.comment,
        links: baseUpdate.links ?? sourceTask.links,
        parent_task_ids: baseUpdate.parent_task_ids ?? sourceTask.parent_task_ids,
        status: baseUpdate.status ?? sourceTask.status,
        style: baseUpdate.style ?? sourceTask.style,
        sprint: baseUpdate.sprint ?? sourceTask.sprint,
        visible_for_roles: baseUpdate.visible_for_roles ?? sourceTask.visible_for_roles,
    };
}

/**
 * Формирует итоговый порядок задач в колонке так, чтобы новые части шли сразу после исходной карточки.
 * @param tasks - Текущий список задач доски
 * @param columnId - Колонка, в которой находится исходная задача
 * @param sourceTaskId - Идентификатор исходной задачи
 * @param createdTaskIds - Идентификаторы новых задач после разделения
 * @returns Полный порядок задач для `ordered_ids`
 */
export function buildSplitOrderedIds(
    tasks: KanbanTask[],
    columnId: string,
    sourceTaskId: string,
    createdTaskIds: string[]
): string[] {
    const orderedIds: string[] = [];
    const columnTaskIds = tasks
        .filter((task) => task.column_id === columnId)
        .sort((left, right) => left.position - right.position)
        .map((task) => task.id);

    for (const taskId of columnTaskIds) {
        orderedIds.push(taskId);

        if (taskId === sourceTaskId) {
            orderedIds.push(...createdTaskIds);
        }
    }

    if (!orderedIds.includes(sourceTaskId)) {
        return [...columnTaskIds, ...createdTaskIds];
    }

    return orderedIds;
}
