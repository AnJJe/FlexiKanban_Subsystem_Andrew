/**
 * @module SecureImage
 * @description Компонент изображения поверх единой secure-image логики.
 * Используется для отображения как публичных, так и защищённых изображений.
 */
import React from 'react';
import { useSecureImage } from '../hooks/useSecureImage';

/** Пропсы SecureImage (расширяют стандартные атрибуты тега img) */
interface SecureImageProps extends React.ImgHTMLAttributes<HTMLImageElement> {
    src: string;
    /** Запасной src, если загрузка не удалась */
    fallback?: string;
    /** Максимальная сторона миниатюры в пикселях (для экономии GPU-памяти) */
    maxSize?: number;
}

/**
 * Минимальный валидный SVG — прозрачный 1×1 пиксель.
 * Используется как последний рубеж, если все URL недоступны,
 * чтобы браузер не показывал иконку «сломанного изображения».
 */
const BLANK_SVG_SRC = "data:image/svg+xml,%3Csvg xmlns='http://www.w3.org/2000/svg'/%3E";

/**
 * Изображение, загружаемое через авторизованный запрос (JWT из localStorage).
 * Поддерживает как публичные URL, так и защищённые пути бэкенда.
 * Если все источники (src и fallback) недоступны — показывает прозрачный пиксель
 * вместо браузерной иконки сломанного изображения.
 */
export const SecureImage: React.FC<SecureImageProps> = ({ src, fallback, maxSize, ...props }) => {
    const imageSrc = useSecureImage(src, fallback || '', maxSize);

    /**
     * Последний рубеж: если даже итоговый src не загрузился,
     * заменяем на прозрачный SVG, чтобы не показывать иконку ошибки браузера.
     */
    const handleError = (e: React.SyntheticEvent<HTMLImageElement>) => {
        if (e.currentTarget.src !== BLANK_SVG_SRC) {
            e.currentTarget.src = BLANK_SVG_SRC;
        }
    };

    return <img src={imageSrc} decoding="async" onError={handleError} {...props} />;
};
