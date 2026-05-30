/**
 * @module ModeratedImage
 * @description Обертка над SecureImage, учитывающая moderation-флаги изображений.
 */
import type { KeyboardEvent, MouseEvent } from 'react';
import ImageNotSupportedRoundedIcon from '@mui/icons-material/ImageNotSupportedRounded';
import { SecureImage } from '../SecureImage';
import styles from './moderated-image.module.scss';

type ModeratedImageRootElement = 'button' | 'div';

/** Пропсы изображения с учетом moderation-флагов. */
export interface ModeratedImageProps {
    /** URL изображения. */
    src: string;
    /** Альтернативный текст изображения. */
    alt: string;
    /** Ожидает ли изображение завершения модерации. */
    moderationPending?: boolean;
    /** Нужно ли скрывать изображение до подтверждения пользователя. */
    needsBlur?: boolean;
    /** Подтвердил ли пользователь просмотр изображения. */
    revealed?: boolean;
    /** Тип корневого элемента: кнопка для самостоятельного превью или div для вложения в другую карточку. */
    as?: ModeratedImageRootElement;
    /** CSS-класс корневого контейнера. */
    className?: string;
    /** CSS-класс реального img-элемента. */
    imageClassName?: string;
    /** Максимальная сторона миниатюры для SecureImage. */
    maxSize?: number;
    /** Обработчик клика по уже доступному изображению. */
    onClick?: () => void;
    /** Запрашивает подтверждение просмотра скрытого изображения. */
    onRevealRequest?: () => void;
    /** Текст placeholder-а для изображения на проверке. */
    pendingLabel?: string;
    /** Текст оверлея для скрытого изображения. */
    revealLabel?: string;
}

/**
 * Отрисовывает изображение, pending-placeholder или заблюренное превью с запросом подтверждения.
 * @param props - Метаданные изображения и обработчики доступа
 * @returns JSX-разметка модерируемого изображения
 */
export const ModeratedImage = ({
    src,
    alt,
    moderationPending,
    needsBlur,
    revealed,
    as = 'div',
    className,
    imageClassName,
    maxSize,
    onClick,
    onRevealRequest,
    pendingLabel = 'Изображение проверяется',
    revealLabel = 'Показать',
}: ModeratedImageProps) => {
    const isPending = moderationPending === true;
    const shouldBlur = needsBlur === true && !revealed && !isPending;
    const canShowImage = !isPending && !shouldBlur;
    const rootClassName = [
        styles.root,
        isPending ? styles['root--pending'] : '',
        shouldBlur ? styles['root--blurred'] : '',
        className ?? '',
    ].filter(Boolean).join(' ');
    const imageClassNames = [
        styles.image,
        shouldBlur ? styles['image--blurred'] : '',
        imageClassName ?? '',
    ].filter(Boolean).join(' ');

    /**
     * Перехватывает клик, чтобы заблокированные изображения не открывали preview/download до подтверждения.
     * @param event - Событие мыши корневого элемента
     */
    const handleClick = (event: MouseEvent<HTMLButtonElement | HTMLDivElement>) => {
        if (isPending) {
            event.preventDefault();
            event.stopPropagation();
            return;
        }

        if (shouldBlur) {
            event.preventDefault();
            event.stopPropagation();
            onRevealRequest?.();
            return;
        }

        onClick?.();
    };

    /**
     * Дает div-варианту доступное клавиатурное управление, когда он сам отвечает за раскрытие.
     * @param event - Событие клавиатуры корневого элемента
     */
    const handleKeyDown = (event: KeyboardEvent<HTMLDivElement>) => {
        if (as !== 'div' || (!shouldBlur && !onClick)) {
            return;
        }

        if (event.key !== 'Enter' && event.key !== ' ') {
            return;
        }

        event.preventDefault();

        if (shouldBlur) {
            event.stopPropagation();
            onRevealRequest?.();
            return;
        }

        onClick?.();
    };

    const content = (
        <>
            {canShowImage || shouldBlur ? (
                <SecureImage
                    src={src}
                    alt={alt}
                    className={imageClassNames}
                    maxSize={maxSize}
                />
            ) : (
                <ImageNotSupportedRoundedIcon className={styles.placeholderIcon} aria-hidden="true" />
            )}

            {(isPending || shouldBlur) && (
                <span className={styles.overlay}>
                    <span className={styles.overlayText}>
                        {isPending ? pendingLabel : revealLabel}
                    </span>
                </span>
            )}
        </>
    );

    if (as === 'button') {
        return (
            <button
                type="button"
                className={rootClassName}
                onClick={handleClick}
                aria-label={isPending ? pendingLabel : alt}
                disabled={isPending}
            >
                {content}
            </button>
        );
    }

    return (
        <div
            className={rootClassName}
            onClick={handleClick}
            onKeyDown={handleKeyDown}
            role={shouldBlur || onClick ? 'button' : undefined}
            tabIndex={shouldBlur || onClick ? 0 : undefined}
            aria-label={isPending ? pendingLabel : alt}
        >
            {content}
        </div>
    );
};
