/**
 * @module board/hooks/useTaskSplit
 * @description Хук для взаимодействия с локальным сервисом разделения задачи и подтверждения результата на фронтенде.
 */

import { useCallback, useEffect, useRef, useState } from 'react';
import { taskSplitApi, type TaskSplitStatusResponse } from '../api/taskSplitApi';
import { KanbanTask, TaskSplitDraft } from '../types/board';

const SPLIT_POLL_INTERVAL_MS = 1200;
const SPLIT_MAX_POLL_ATTEMPTS = 75;
const SPLIT_POLL_FALLBACK_DELAY_MS = 2500;
const SPLIT_WS_TIMEOUT_MS = 95_000;

/** Параметры хука useTaskSplit. */
export interface UseTaskSplitParams {
    /** Текущая задача, открытая в модальном окне. */
    task: KanbanTask | null;
    /** Флаг открытого модального окна. */
    open: boolean;
    /** Текущее значение поля заголовка. */
    title: string;
    /** Текущее значение поля описания. */
    description: string;
    /** Колбэк применения финального результата разделения. */
    onApplySplit: (drafts: TaskSplitDraft[]) => Promise<void>;
}

/** Результат хука useTaskSplit. */
export interface UseTaskSplitResult {
    /** Подготовленные части после ответа сервиса. */
    splitDrafts: TaskSplitDraft[];
    /** Флаг активного запроса к split-сервису. */
    splitLoading: boolean;
    /** Флаг применения финального результата разделения. */
    splitApplying: boolean;
    /** Ошибка сервиса либо локальной валидации. */
    splitError: string | null;
    /** Есть ли готовый результат, который пользователь может принять или отклонить. */
    hasSplitDrafts: boolean;
    /** Запускает разделение текущего описания. */
    requestSplit: () => Promise<void>;
    /** Отклоняет предложенное разделение и очищает секцию. */
    rejectSplit: () => void;
    /** Обновляет одно из полей черновика разделённой задачи. */
    updateSplitDraft: (draftId: string, field: 'title' | 'description', value: string) => void;
    /** Подтверждает разделение и передаёт результат наружу. */
    applySplit: () => Promise<void>;
}

/**
 * Управляет жизненным циклом разделения задачи через локальный ML-сервис.
 * @param params - Параметры текущей задачи и колбэк применения результата
 * @returns Состояние секции разделения и набор обработчиков
 */
export function useTaskSplit({
    task,
    open,
    title,
    description,
    onApplySplit,
}: UseTaskSplitParams): UseTaskSplitResult {
    const requestVersionRef = useRef(0);
    const abortControllerRef = useRef<AbortController | null>(null);

    const [splitDrafts, setSplitDrafts] = useState<TaskSplitDraft[]>([]);
    const [splitLoading, setSplitLoading] = useState(false);
    const [splitApplying, setSplitApplying] = useState(false);
    const [splitError, setSplitError] = useState<string | null>(null);

    /**
     * Отменяет активное ожидание split-сервиса и закрывает связанный WebSocket.
     */
    const abortActiveSplitRequest = useCallback(() => {
        abortControllerRef.current?.abort();
        abortControllerRef.current = null;
    }, []);

    const waitForSplitResult = async (
        taskId: string,
        requestVersion: number,
        signal: AbortSignal
    ): Promise<TaskSplitStatusResponse | null> => {
        const webSocketResult = taskSplitApi
            .waitForSplitTaskResult(taskId, {
                signal,
                timeoutMs: SPLIT_WS_TIMEOUT_MS,
            })
            .catch((error: unknown) => {
                if (isAbortError(error) || signal.aborted) {
                    throw error;
                }

                return waitForSplitResultByPolling(taskId, requestVersion, signal);
            });

        const pollingFallbackResult = delay(SPLIT_POLL_FALLBACK_DELAY_MS, signal)
            .then(() => waitForSplitResultByPolling(taskId, requestVersion, signal));

        return Promise.race([webSocketResult, pollingFallbackResult]);
    };

    const waitForSplitResultByPolling = async (
        taskId: string,
        requestVersion: number,
        signal: AbortSignal
    ): Promise<TaskSplitStatusResponse | null> => {
        for (let attempt = 0; attempt < SPLIT_MAX_POLL_ATTEMPTS; attempt += 1) {
            throwIfAborted(signal);

            const status = await taskSplitApi.getSplitTaskStatus(taskId);

            if (requestVersionRef.current !== requestVersion) {
                return null;
            }

            if (status.status === 'DONE') {
                return status;
            }

            if (status.status === 'ERROR') {
                throw new Error(status.error || 'Сервис разделения вернул ошибку обработки.');
            }

            await delay(SPLIT_POLL_INTERVAL_MS, signal);
        }

        throw new Error('Сервис разделения не ответил вовремя. Попробуйте ещё раз.');
    };

    // При смене задачи или закрытии модалки сбрасываем устаревший результат.
    useEffect(() => {
        requestVersionRef.current += 1;
        abortActiveSplitRequest();
        setSplitDrafts([]);
        setSplitLoading(false);
        setSplitApplying(false);
        setSplitError(null);

        return () => {
            abortActiveSplitRequest();
        };
    }, [abortActiveSplitRequest, open, task?.id]);

    const requestSplit = async () => {
        if (!task) {
            return;
        }

        const normalizedDescription = description.trim();
        if (!normalizedDescription) {
            setSplitError('Добавьте описание задачи, чтобы сервис смог разделить его на части.');
            return;
        }

        const requestVersion = requestVersionRef.current + 1;
        requestVersionRef.current = requestVersion;
        abortActiveSplitRequest();

        const abortController = new AbortController();
        abortControllerRef.current = abortController;

        setSplitError(null);
        setSplitDrafts([]);
        setSplitLoading(true);

        try {
            const createdTask = await taskSplitApi.createSplitTask(normalizedDescription);
            const result = await waitForSplitResult(
                createdTask.task_id,
                requestVersion,
                abortController.signal
            );

            if (!result) {
                return;
            }

            if (!Array.isArray(result.parts) || result.parts.length < 2) {
                throw new Error('Сервис не смог подготовить минимум две части для разделения задачи.');
            }

            setSplitDrafts(buildSplitDrafts(title, result.parts));
        } catch (error) {
            if (requestVersionRef.current !== requestVersion) {
                return;
            }

            if (isAbortError(error)) {
                return;
            }

            setSplitError(
                error instanceof Error
                    ? error.message
                    : 'Не удалось получить результат разделения задачи.'
            );
        } finally {
            if (abortControllerRef.current === abortController) {
                abortControllerRef.current = null;
            }

            if (requestVersionRef.current === requestVersion) {
                setSplitLoading(false);
            }
        }
    };

    const rejectSplit = () => {
        requestVersionRef.current += 1;
        abortActiveSplitRequest();
        setSplitDrafts([]);
        setSplitLoading(false);
        setSplitApplying(false);
        setSplitError(null);
    };

    const updateSplitDraft = (
        draftId: string,
        field: 'title' | 'description',
        value: string
    ) => {
        setSplitDrafts((previousDrafts) => previousDrafts.map((draft) => (
            draft.id === draftId
                ? { ...draft, [field]: value }
                : draft
        )));
    };

    const applySplit = async () => {
        const normalizedDrafts = normalizeSplitDrafts(splitDrafts);

        if (normalizedDrafts.length < 2) {
            setSplitError('Для подтверждения нужны как минимум две непустые задачи.');
            return;
        }

        setSplitApplying(true);
        setSplitError(null);

        try {
            await onApplySplit(normalizedDrafts);
            requestVersionRef.current += 1;
            setSplitDrafts([]);
        } catch (error) {
            setSplitError(
                error instanceof Error
                    ? error.message
                    : 'Не удалось применить разделение задачи.'
            );
        } finally {
            setSplitApplying(false);
        }
    };

    return {
        splitDrafts,
        splitLoading,
        splitApplying,
        splitError,
        hasSplitDrafts: splitDrafts.length > 0,
        requestSplit,
        rejectSplit,
        updateSplitDraft,
        applySplit,
    };
}

/**
 * Создаёт редактируемые черновики новых задач из ответа split-сервиса.
 * @param rawTitle - Текущий заголовок исходной задачи
 * @param parts - Части описания, полученные от сервиса
 * @returns Подготовленные черновики новых задач
 */
function buildSplitDrafts(rawTitle: string, parts: string[]): TaskSplitDraft[] {
    const baseTitle = rawTitle.trim() || 'Задача';

    return parts.map((part, index) => ({
        id: createDraftId(index),
        title: index === 0 ? baseTitle : `${baseTitle} (часть ${index + 1})`,
        description: part.trim(),
    }));
}

/**
 * Нормализует пользовательские правки и отбрасывает пустые элементы.
 * @param drafts - Текущий набор черновиков
 * @returns Подготовленные к отправке части задачи
 */
function normalizeSplitDrafts(drafts: TaskSplitDraft[]): TaskSplitDraft[] {
    return drafts
        .map((draft) => ({
            ...draft,
            title: draft.title.trim(),
            description: draft.description.trim(),
        }))
        .filter((draft) => draft.title.length > 0 && draft.description.length > 0);
}

/**
 * Бросает ошибку, если ожидание split-сервиса уже отменено.
 * @param signal - Сигнал отмены текущего запроса
 * @throws {Error} Когда ожидание было отменено
 */
function throwIfAborted(signal: AbortSignal): void {
    if (signal.aborted) {
        throw createAbortError();
    }
}

/**
 * Проверяет, что ошибка относится к штатной отмене ожидания.
 * @param error - Значение из catch-блока
 * @returns true, если это AbortError
 */
function isAbortError(error: unknown): boolean {
    return error instanceof Error && error.name === 'AbortError';
}

/**
 * Создаёт ошибку отмены для асинхронных ожиданий.
 * @returns Ошибка с именем AbortError
 */
function createAbortError(): Error {
    const error = new Error('Ожидание результата разделения отменено.');
    error.name = 'AbortError';
    return error;
}

/**
 * Создаёт стабильный локальный идентификатор черновика.
 * @param index - Индекс части в списке
 * @returns Локальный id для React-списков
 */
function createDraftId(index: number): string {
    if (typeof crypto !== 'undefined' && typeof crypto.randomUUID === 'function') {
        return crypto.randomUUID();
    }

    return `task-split-draft-${Date.now()}-${index}`;
}

/**
 * Возвращает промис, который завершается через указанное количество миллисекунд.
 * @param timeoutMs - Длительность ожидания
 * @returns Промис задержки
 */
function delay(timeoutMs: number, signal?: AbortSignal): Promise<void> {
    return new Promise((resolve, reject) => {
        if (signal?.aborted) {
            reject(createAbortError());
            return;
        }

        const timeoutId = window.setTimeout(() => {
            signal?.removeEventListener('abort', handleAbort);
            resolve();
        }, timeoutMs);

        /**
         * Отменяет таймер, когда пользователь закрывает модальное окно или запускает новый запрос.
         */
        function handleAbort() {
            window.clearTimeout(timeoutId);
            signal?.removeEventListener('abort', handleAbort);
            reject(createAbortError());
        }

        signal?.addEventListener('abort', handleAbort, { once: true });
    });
}
