/**
 * @module UseLocationFlashToast
 * @description Хук для одноразового показа toast-сообщения из `location.state.message`.
 */

import { useEffect } from 'react';
import { useLocation, useNavigate } from 'react-router-dom';
import { useToast } from '../context/useToast';
import { ToastSeverity } from '../context/toast-context';

/** Максимальное число ключей уже обработанных flash-сообщений. */
const MAX_PROCESSED_FLASH_MESSAGES = 100;

/** Набор уже показанных flash-сообщений, переживающий StrictMode remount в dev-режиме. */
const processedFlashMessageKeys = new Set<string>();

/** Допустимые значения severity для flash-сообщений. */
const VALID_SEVERITIES: readonly ToastSeverity[] = ['success', 'error', 'info'];

/** Состояние маршрута, которое может содержать одноразовое toast-сообщение. */
interface FlashMessageLocationState {
    /** Текст flash-сообщения. */
    message?: unknown;
    /** Уровень важности, переопределяющий значение по умолчанию из хука. */
    flashSeverity?: unknown;
    /** Прочие данные состояния маршрута. */
    [key: string]: unknown;
}

/**
 * Показывает одноразовый toast из `location.state.message` и затем удаляет только это поле из state.
 * @param severity - Уровень важности toast-сообщения
 */
export function useLocationFlashToast(severity: ToastSeverity = 'success') {
    const location = useLocation();
    const navigate = useNavigate();
    const { addToast } = useToast();

    useEffect(() => {
        if (!isFlashMessageLocationState(location.state)) {
            return;
        }

        const message = typeof location.state.message === 'string'
            ? location.state.message.trim()
            : '';

        if (!message) {
            return;
        }

        const flashMessageKey = `${location.key}:${message}`;

        if (processedFlashMessageKeys.has(flashMessageKey)) {
            return;
        }

        rememberProcessedFlashMessage(flashMessageKey);

        // Severity из state имеет приоритет над значением по умолчанию
        const effectiveSeverity = isValidSeverity(location.state.flashSeverity)
            ? location.state.flashSeverity
            : severity;

        addToast(message, effectiveSeverity);

        navigate(
            {
                pathname: location.pathname,
                search: location.search,
                hash: location.hash,
            },
            {
                replace: true,
                state: removeFlashMessage(location.state),
            },
        );
    }, [location, navigate, addToast, severity]);
}

/**
 * Проверяет, что значение является объектом состояния маршрута.
 * @param value - Проверяемое значение
 * @returns `true`, если значение похоже на state маршрута
 */
function isFlashMessageLocationState(value: unknown): value is FlashMessageLocationState {
    return typeof value === 'object' && value !== null;
}

/**
 * Проверяет, что значение является допустимым уровнем важности toast.
 * @param value - Проверяемое значение
 * @returns `true`, если значение входит в список допустимых severity
 */
function isValidSeverity(value: unknown): value is ToastSeverity {
    return typeof value === 'string' && VALID_SEVERITIES.includes(value as ToastSeverity);
}

/**
 * Удаляет из state поля flash-сообщения, сохраняя остальные данные маршрута.
 * @param state - Текущее состояние маршрута
 * @returns Новое состояние без flash-сообщения
 */
function removeFlashMessage(state: FlashMessageLocationState): FlashMessageLocationState | null {
    const restState = { ...state };
    delete restState.message;
    delete restState.flashSeverity;
    return Object.keys(restState).length > 0 ? restState : null;
}

/**
 * Запоминает уже показанное сообщение и ограничивает размер кэша.
 * @param key - Уникальный ключ обработанного сообщения
 */
function rememberProcessedFlashMessage(key: string) {
    if (processedFlashMessageKeys.size >= MAX_PROCESSED_FLASH_MESSAGES) {
        const oldestKey = processedFlashMessageKeys.values().next().value;

        if (oldestKey) {
            processedFlashMessageKeys.delete(oldestKey);
        }
    }

    processedFlashMessageKeys.add(key);
}
