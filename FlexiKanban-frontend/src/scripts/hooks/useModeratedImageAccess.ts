/**
 * @module useModeratedImageAccess
 * @description Хук и вспомогательные функции для локального подтверждения просмотра изображений,
 * скрытых флагами модерации.
 */
import { useCallback, useRef, useState } from 'react';

/** Параметры изображения, которое может требовать подтверждения просмотра. */
export interface ModeratedImageAccessSubject {
    /** Уникальный идентификатор файла или вложения. */
    id?: string;
    /** Требует ли изображение ручного подтверждения перед открытым показом. */
    needsBlur?: boolean;
    /** Ожидает ли изображение завершения модерации. */
    moderationPending?: boolean;
}

/** Результат работы хука доступа к модерируемому изображению. */
export interface ModeratedImageAccessResult {
    /** Можно ли прямо сейчас показывать реальное изображение. */
    canShowImage: boolean;
    /** Открыта ли модалка подтверждения просмотра. */
    confirmationOpen: boolean;
    /** Запрашивает доступ и выполняет действие сразу либо после подтверждения. */
    requestAccess: (action?: () => void) => boolean;
    /** Закрывает модалку подтверждения без открытия изображения. */
    closeConfirmation: () => void;
    /** Подтверждает просмотр изображения и выполняет отложенное действие. */
    confirmAccess: () => void;
}

const confirmedModeratedImageIds = new Set<string>();

/**
 * Проверяет, подтверждал ли пользователь просмотр изображения в текущей сессии страницы.
 * @param id - Идентификатор файла или вложения
 * @returns `true`, если подтверждение уже сохранено локально
 */
export const isModeratedImageConfirmed = (id?: string): boolean => (
    Boolean(id && confirmedModeratedImageIds.has(id))
);

/**
 * Сохраняет подтверждение просмотра изображения до перезагрузки страницы.
 * @param id - Идентификатор файла или вложения
 */
export const confirmModeratedImage = (id?: string) => {
    if (id) {
        confirmedModeratedImageIds.add(id);
    }
};

/**
 * Проверяет, можно ли показывать или скачивать изображение без дополнительного подтверждения.
 * @param subject - Метаданные модерируемого изображения
 * @returns `true`, если доступ разрешен
 */
export const canAccessModeratedImage = (subject: ModeratedImageAccessSubject): boolean => {
    if (subject.moderationPending) {
        return false;
    }

    return !subject.needsBlur || isModeratedImageConfirmed(subject.id);
};

/**
 * Управляет локальным подтверждением доступа к изображению с moderation-флагами.
 * @param subject - Метаданные модерируемого изображения
 * @returns Состояние доступа и обработчики подтверждения
 */
export const useModeratedImageAccess = (
    subject: ModeratedImageAccessSubject,
): ModeratedImageAccessResult => {
    const [confirmed, setConfirmed] = useState(() => isModeratedImageConfirmed(subject.id));
    const [confirmationOpen, setConfirmationOpen] = useState(false);
    const pendingActionRef = useRef<(() => void) | null>(null);

    const canShowImage = !subject.moderationPending && (!subject.needsBlur || confirmed);

    const requestAccess = useCallback((action?: () => void): boolean => {
        if (subject.moderationPending) {
            return false;
        }

        if (subject.needsBlur && !isModeratedImageConfirmed(subject.id)) {
            pendingActionRef.current = action ?? null;
            setConfirmationOpen(true);
            return false;
        }

        action?.();
        return true;
    }, [subject.id, subject.moderationPending, subject.needsBlur]);

    const closeConfirmation = useCallback(() => {
        pendingActionRef.current = null;
        setConfirmationOpen(false);
    }, []);

    const confirmAccess = useCallback(() => {
        confirmModeratedImage(subject.id);
        setConfirmed(true);
        setConfirmationOpen(false);

        const pendingAction = pendingActionRef.current;
        pendingActionRef.current = null;
        pendingAction?.();
    }, [subject.id]);

    return {
        canShowImage,
        confirmationOpen,
        requestAccess,
        closeConfirmation,
        confirmAccess,
    };
};
