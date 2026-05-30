/**
 * @module board/hooks/useTaskAnalysis
 * @description Хук-презентер для Kano/MoSCoW аналитики задачи.
 * Управляет формой аналитики, выбором scope и загрузкой отчёта с бэкенда.
 */
import { useEffect, useMemo, useRef, useState } from 'react';
import { analysisApi } from '../api/analysisApi';
import {
    KanbanTask,
    TaskAnalysisAspect,
    TaskAnalysisReport,
    TaskAnalysisSnapshot,
    UpsertTaskAnalysisRequest,
} from '../types/board';

/** Опция статуса аналитики для select-поля */
export interface TaskAnalysisStatusOption {
    /** Каноническое значение статуса для API */
    value: string;
    /** Человекочитаемая подпись в интерфейсе */
    label: string;
}

/** Параметры хука аналитики задачи */
export interface UseTaskAnalysisParams {
    /** Текущая задача, для которой открыта модалка */
    task: KanbanTask | null;
    /** Полный список задач доски для построения scope */
    allTasks: KanbanTask[];
    /** Признак открытого модального окна */
    open: boolean;
    /** ID проекта */
    projectId: string;
    /** ID доски */
    boardId: string;
}

/** Результат работы хука аналитики задачи */
export interface UseTaskAnalysisResult {
    /** Флаг загрузки отчёта аналитики */
    analysisLoading: boolean;
    /** Текущий отчёт аналитики по выбранному scope */
    analysisReport: TaskAnalysisReport | null;
    /** Снимок аналитики корневой задачи */
    rootSnapshot: TaskAnalysisSnapshot | null;
    /** Признак наличия ранее сохранённого анализа у корневой задачи */
    hasPersistedRootAnalysis: boolean;
    /** Выбраны ли рекурсивные подзадачи в scope */
    includeSubtasks: boolean;
    /** Обновляет флаг включения подзадач */
    setIncludeSubtasks: (value: boolean) => void;
    /** Выбранные дополнительные задачи для scope */
    selectedExtraTasks: KanbanTask[];
    /** Обновляет список дополнительных задач в scope */
    setSelectedExtraTasks: (tasks: KanbanTask[]) => void;
    /** Доступные дополнительные задачи для выбора */
    availableExtraTasks: KanbanTask[];
    /** Задачи, которые сейчас входят в scope */
    scopeTasks: KanbanTask[];
    /** Текущий статус Kano */
    kanoStatus: string;
    /** Обновляет статус Kano */
    setKanoStatus: (value: string) => void;
    /** Текущий рейтинг Kano */
    kanoRating: number | null;
    /** Обновляет рейтинг Kano */
    setKanoRating: (value: number | null) => void;
    /** Текущий комментарий Kano */
    kanoComment: string;
    /** Обновляет комментарий Kano */
    setKanoComment: (value: string) => void;
    /** Текущий статус MoSCoW */
    moscowStatus: string;
    /** Обновляет статус MoSCoW */
    setMoscowStatus: (value: string) => void;
    /** Текущий рейтинг MoSCoW */
    moscowRating: number | null;
    /** Обновляет рейтинг MoSCoW */
    setMoscowRating: (value: number | null) => void;
    /** Текущий комментарий MoSCoW */
    moscowComment: string;
    /** Обновляет комментарий MoSCoW */
    setMoscowComment: (value: string) => void;
    /** Проверяет корректность формы перед сохранением */
    validateAnalysis: () => void;
    /** Сохраняет аналитику и возвращает обновлённый отчёт */
    saveAnalysis: () => Promise<TaskAnalysisReport | null>;
}

/** Канонические статусы Kano-анализа */
export const KANO_OPTIONS: TaskAnalysisStatusOption[] = [
    { value: 'must_be', label: 'Обязательные (Must-be)' },
    { value: 'performance', label: 'Линейные (Performance)' },
    { value: 'attractive', label: 'Привлекательные (Attractive)' },
    { value: 'indifferent', label: 'Безразличные (Indifferent)' },
    { value: 'reverse', label: 'Обратные (Reverse)' },
    { value: 'questionable', label: 'Сомнительные (Questionable)' },
];

/** Канонические статусы MoSCoW-анализа */
export const MOSCOW_OPTIONS: TaskAnalysisStatusOption[] = [
    { value: 'must_have', label: 'Must Have' },
    { value: 'should_have', label: 'Should Have' },
    { value: 'could_have', label: 'Could Have' },
    { value: 'wont_have', label: "Won't Have" },
];

/**
 * Возвращает человекочитаемую подпись статуса Kano.
 * @param status - Канонический статус Kano
 * @returns Подпись для отображения в интерфейсе
 */
export function getKanoStatusLabel(status?: string): string {
    const option = KANO_OPTIONS.find(item => item.value === status);
    return option?.label ?? status ?? 'Не задано';
}

/**
 * Возвращает человекочитаемую подпись статуса MoSCoW.
 * @param status - Канонический статус MoSCoW
 * @returns Подпись для отображения в интерфейсе
 */
export function getMoscowStatusLabel(status?: string): string {
    const option = MOSCOW_OPTIONS.find(item => item.value === status);
    return option?.label ?? status ?? 'Не задано';
}

/**
 * Управляет состоянием Kano/MoSCoW аналитики в модалке задачи.
 * @param params - Параметры текущей задачи и контекста доски
 * @returns Объект с данными формы, scope и методами загрузки/сохранения
 * @throws {Error} Когда форма аналитики содержит невалидные данные перед сохранением
 */
export function useTaskAnalysis({
    task,
    allTasks,
    open,
    projectId,
    boardId,
}: UseTaskAnalysisParams): UseTaskAnalysisResult {
    const initializedTaskIdRef = useRef<string | null>(null);

    const [analysisLoading, setAnalysisLoading] = useState(false);
    const [analysisReport, setAnalysisReport] = useState<TaskAnalysisReport | null>(null);
    const [rootSnapshot, setRootSnapshot] = useState<TaskAnalysisSnapshot | null>(null);
    const [includeSubtasks, setIncludeSubtasks] = useState(false);
    const [selectedTaskIds, setSelectedTaskIds] = useState<string[]>([]);

    const [kanoStatus, setKanoStatus] = useState('');
    const [kanoRating, setKanoRating] = useState<number | null>(null);
    const [kanoComment, setKanoComment] = useState('');
    const [moscowStatus, setMoscowStatus] = useState('');
    const [moscowRating, setMoscowRating] = useState<number | null>(null);
    const [moscowComment, setMoscowComment] = useState('');

    const taskMap = useMemo(
        () => new Map(allTasks.map(item => [item.id, item])),
        [allTasks]
    );

    const availableExtraTasks = useMemo(
        () => allTasks.filter(item => item.id !== task?.id),
        [allTasks, task?.id]
    );

    const selectedExtraTasks = useMemo(
        () => selectedTaskIds
            .map(taskId => taskMap.get(taskId))
            .filter((item): item is KanbanTask => Boolean(item)),
        [selectedTaskIds, taskMap]
    );

    const scopeTaskIds = useMemo(() => {
        if (!task) return [];
        return resolveScopeTaskIds(task.id, selectedTaskIds, includeSubtasks, allTasks);
    }, [task, selectedTaskIds, includeSubtasks, allTasks]);

    const scopeTasks = useMemo(
        () => scopeTaskIds
            .map(taskId => taskMap.get(taskId))
            .filter((item): item is KanbanTask => Boolean(item)),
        [scopeTaskIds, taskMap]
    );

    const hasPersistedRootAnalysis = useMemo(
        () => hasPersistedAspect(rootSnapshot?.kano) || hasPersistedAspect(rootSnapshot?.moscow),
        [rootSnapshot]
    );

    useEffect(() => {
        if (!open || !task) return;

        initializedTaskIdRef.current = null;
        setIncludeSubtasks(false);
        setSelectedTaskIds([]);
    }, [open, task, task?.id]);

    useEffect(() => {
        if (!open || !task || !projectId || !boardId) return;

        let cancelled = false;
        setAnalysisLoading(true);

        analysisApi.getTaskAnalysis(projectId, boardId, task.id, {
            include_subtasks: includeSubtasks,
            task_ids: selectedTaskIds,
        })
            .then(report => {
                if (cancelled) return;

                setAnalysisReport(report);

                // Инициализируем форму только при первом чтении новой корневой задачи,
                // чтобы смена scope не затирала незавершённые правки пользователя.
                if (initializedTaskIdRef.current !== task.id) {
                    const snapshot = findTaskSnapshot(report, task.id);
                    initializedTaskIdRef.current = task.id;
                    setRootSnapshot(snapshot);
                    syncFormFromSnapshot(
                        snapshot,
                        setKanoStatus,
                        setKanoRating,
                        setKanoComment,
                        setMoscowStatus,
                        setMoscowRating,
                        setMoscowComment
                    );
                }
            })
            .catch(() => {
                if (cancelled) return;

                setAnalysisReport(null);

                if (initializedTaskIdRef.current !== task.id) {
                    initializedTaskIdRef.current = task.id;
                    setRootSnapshot(null);
                    syncFormFromSnapshot(
                        null,
                        setKanoStatus,
                        setKanoRating,
                        setKanoComment,
                        setMoscowStatus,
                        setMoscowRating,
                        setMoscowComment
                    );
                }
            })
            .finally(() => {
                if (!cancelled) {
                    setAnalysisLoading(false);
                }
            });

        return () => {
            cancelled = true;
        };
    }, [open, task, task?.id, projectId, boardId, includeSubtasks, selectedTaskIds]);

    const validateAnalysis = () => {
        buildAnalysisPayload(
            task,
            selectedTaskIds,
            includeSubtasks,
            rootSnapshot,
            kanoStatus,
            kanoRating,
            kanoComment,
            moscowStatus,
            moscowRating,
            moscowComment
        );
    };

    const saveAnalysis = async () => {
        if (!task || !projectId || !boardId) return null;

        const payload = buildAnalysisPayload(
            task,
            selectedTaskIds,
            includeSubtasks,
            rootSnapshot,
            kanoStatus,
            kanoRating,
            kanoComment,
            moscowStatus,
            moscowRating,
            moscowComment
        );

        if (!payload) {
            return null;
        }

        const report = await analysisApi.saveTaskAnalysis(projectId, boardId, task.id, payload);
        setAnalysisReport(report);

        const snapshot = findTaskSnapshot(report, task.id);
        setRootSnapshot(snapshot);
        initializedTaskIdRef.current = task.id;

        return report;
    };

    return {
        analysisLoading,
        analysisReport,
        rootSnapshot,
        hasPersistedRootAnalysis,
        includeSubtasks,
        setIncludeSubtasks,
        selectedExtraTasks,
        setSelectedExtraTasks: (tasksToSet) => {
            setSelectedTaskIds(uniqueTaskIds(tasksToSet.map(item => item.id)));
        },
        availableExtraTasks,
        scopeTasks,
        kanoStatus,
        setKanoStatus,
        kanoRating,
        setKanoRating,
        kanoComment,
        setKanoComment,
        moscowStatus,
        setMoscowStatus,
        moscowRating,
        setMoscowRating,
        moscowComment,
        setMoscowComment,
        validateAnalysis,
        saveAnalysis,
    };
}

function findTaskSnapshot(report: TaskAnalysisReport | null, taskId: string): TaskAnalysisSnapshot | null {
    return report?.tasks?.find(snapshot => snapshot.task_id === taskId) ?? null;
}

function syncFormFromSnapshot(
    snapshot: TaskAnalysisSnapshot | null,
    setKanoStatus: (value: string) => void,
    setKanoRating: (value: number | null) => void,
    setKanoComment: (value: string) => void,
    setMoscowStatus: (value: string) => void,
    setMoscowRating: (value: number | null) => void,
    setMoscowComment: (value: string) => void
) {
    setKanoStatus(snapshot?.kano?.status ?? '');
    setKanoRating(readAspectRating(snapshot?.kano));
    setKanoComment(snapshot?.kano?.comment ?? '');
    setMoscowStatus(snapshot?.moscow?.status ?? '');
    setMoscowRating(readAspectRating(snapshot?.moscow));
    setMoscowComment(snapshot?.moscow?.comment ?? '');
}

function readAspectRating(aspect?: TaskAnalysisAspect): number | null {
    if (typeof aspect?.rating_average === 'number') {
        return Math.round(aspect.rating_average);
    }
    return null;
}

function hasPersistedAspect(aspect?: TaskAnalysisAspect): boolean {
    return Boolean(
        aspect?.status ||
        aspect?.comment ||
        (typeof aspect?.rating_quantity === 'number' && aspect.rating_quantity > 0) ||
        (typeof aspect?.rating_sum === 'number' && aspect.rating_sum > 0)
    );
}

function resolveScopeTaskIds(
    rootTaskId: string,
    extraTaskIds: string[],
    includeSubtasks: boolean,
    tasks: KanbanTask[]
): string[] {
    const ids = uniqueTaskIds([rootTaskId, ...extraTaskIds]);

    if (!includeSubtasks) {
        return ids;
    }

    const childrenMap = new Map<string, string[]>();
    for (const task of tasks) {
        for (const parentTaskId of task.parent_task_ids ?? []) {
            const currentChildren = childrenMap.get(parentTaskId) ?? [];
            currentChildren.push(task.id);
            childrenMap.set(parentTaskId, currentChildren);
        }
    }

    const queue = [...ids];
    const seen = new Set(ids);

    while (queue.length > 0) {
        const currentTaskId = queue.shift();
        if (!currentTaskId) continue;

        for (const childTaskId of childrenMap.get(currentTaskId) ?? []) {
            if (seen.has(childTaskId)) {
                continue;
            }
            seen.add(childTaskId);
            ids.push(childTaskId);
            queue.push(childTaskId);
        }
    }

    return ids;
}

function uniqueTaskIds(taskIds: string[]): string[] {
    return Array.from(new Set(taskIds.filter(Boolean)));
}

function buildAnalysisPayload(
    task: KanbanTask | null,
    selectedTaskIds: string[],
    includeSubtasks: boolean,
    rootSnapshot: TaskAnalysisSnapshot | null,
    kanoStatus: string,
    kanoRating: number | null,
    kanoComment: string,
    moscowStatus: string,
    moscowRating: number | null,
    moscowComment: string
): UpsertTaskAnalysisRequest | null {
    if (!task) {
        return null;
    }

    const payload: UpsertTaskAnalysisRequest = {};

    const kano = buildAspectPayload(
        'Kano',
        kanoStatus,
        kanoRating,
        kanoComment,
        hasPersistedAspect(rootSnapshot?.kano)
    );
    const moscow = buildAspectPayload(
        'MoSCoW',
        moscowStatus,
        moscowRating,
        moscowComment,
        hasPersistedAspect(rootSnapshot?.moscow)
    );

    if (kano) {
        payload.kano = kano;
    }
    if (moscow) {
        payload.moscow = moscow;
    }
    if (includeSubtasks) {
        payload.include_subtasks = true;
    }
    if (selectedTaskIds.length > 0) {
        payload.task_ids = selectedTaskIds;
    }

    if (!payload.kano && !payload.moscow) {
        return null;
    }

    return payload;
}

function buildAspectPayload(
    aspectName: string,
    status: string,
    rating: number | null,
    comment: string,
    hasPersistedValue: boolean
) {
    const trimmedComment = normalizeComment(comment);
    const hasValue = Boolean(status) || rating !== null || Boolean(trimmedComment);

    if (!hasValue) {
        if (hasPersistedValue) {
            throw new Error(`Очистка сохранённого ${aspectName}-анализа пока не поддерживается backend.`);
        }
        return null;
    }

    if (!status) {
        throw new Error(`Выберите категорию ${aspectName}, чтобы сохранить рейтинг или комментарий.`);
    }

    if (rating !== null && (!Number.isInteger(rating) || rating < 0 || rating > 100)) {
        throw new Error(`Рейтинг ${aspectName} должен быть целым числом от 0 до 100.`);
    }

    if (trimmedComment.length > 2000) {
        throw new Error(`Комментарий ${aspectName} не должен превышать 2000 символов.`);
    }

    return {
        status,
        rating: rating ?? undefined,
        comment: trimmedComment || undefined,
    };
}

function normalizeComment(value: string): string {
    return value.trim();
}
