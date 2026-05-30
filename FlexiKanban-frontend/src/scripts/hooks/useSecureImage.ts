/**
 * @module useSecureImage
 * @description Хук для безопасной загрузки изображений через авторизованный API-клиент.
 * Обрабатывает случаи: публичный URL, защищённый URL (через apiClient),
 * заглушка 1×1 пиксель (маркер «нет аватара»), ошибка загрузки.
 *
 * Загруженные blob-URL кэшируются на уровне модуля: повторный маунт компонента
 * с тем же src не вызывает повторного сетевого запроса. Object URL освобождается
 * только когда ни один компонент больше не ссылается на данный src.
 */
import { useState, useEffect } from 'react';
import { apiClient } from '../api/apiClient';
import {
    isDefaultAvatarUrl,
    isDirectMediaUrl,
    normalizeMediaUrl,
    stripApiPrefix,
} from '../utils/mediaUrl';

// ─── Модульный кэш blob-URL ─────────────────────────────────────────────────

interface CacheEntry {
    /** Готовый object-URL (blob:…) или обычный URL для публичных изображений */
    objectUrl: string;
    /** Количество компонентов, использующих этот URL прямо сейчас */
    refCount: number;
}

/** Кэш: нормализованный src → CacheEntry */
const cache = new Map<string, CacheEntry>();

/** Промисы незавершённых загрузок — предотвращает дублирование параллельных запросов */
const pending = new Map<string, Promise<string>>();

/** Результат предварительной проверки доступности изображения. */
interface ImageProbeResult {
    /** Удалось ли браузеру загрузить изображение. */
    loaded: boolean;
    /** Является ли изображение служебным пикселем 1x1. */
    isTinyPixel: boolean;
}

/**
 * Увеличивает счётчик ссылок для кэшированного URL.
 * @param key - Нормализованный src
 */
const retain = (key: string) => {
    const entry = cache.get(key);
    if (entry) entry.refCount += 1;
};

/**
 * Уменьшает счётчик ссылок; при обнулении — освобождает object URL и удаляет запись.
 * @param key - Нормализованный src
 */
const release = (key: string) => {
    const entry = cache.get(key);
    if (!entry) return;
    entry.refCount -= 1;
    if (entry.refCount <= 0) {
        // Освобождаем blob-URL, только если это действительно blob (не обычный http-URL)
        if (entry.objectUrl.startsWith('blob:')) {
            URL.revokeObjectURL(entry.objectUrl);
        }
        cache.delete(key);
    }
};

// ─── Вспомогательные функции ─────────────────────────────────────────────────

/**
 * Проверяет, является ли изображение маркерным пикселем 1×1 (заглушка «нет аватара»).
 * @param src - URL изображения для проверки
 * @returns Promise<boolean>
 */
const probeImageSource = (src: string): Promise<ImageProbeResult> =>
    new Promise((resolve) => {
        const img = new Image();
        img.onload = () => resolve({
            loaded: true,
            isTinyPixel: img.width === 1 && img.height === 1,
        });
        img.onerror = () => resolve({
            loaded: false,
            isTinyPixel: false,
        });
        img.src = src;
    });

/**
 * Уменьшает blob изображения до указанного максимального размера.
 * Снижает потребление GPU-памяти для превью-картинок, которые конкурируют
 * за ресурсы GPU с Three.js-фоном (LiquidEther).
 * @param blob - Исходный blob
 * @param maxSize - Максимальная сторона в пикселях
 * @returns Уменьшенный blob (или исходный, если не удалось или не нужно)
 */
const downscaleImageBlob = (blob: Blob, maxSize: number): Promise<Blob> =>
    new Promise((resolve) => {
        const img = new Image();
        const tempUrl = URL.createObjectURL(blob);

        img.onload = () => {
            URL.revokeObjectURL(tempUrl);

            // Изображение уже достаточно маленькое — не трогаем
            if (img.width <= maxSize && img.height <= maxSize) {
                resolve(blob);
                return;
            }

            const scale = maxSize / Math.max(img.width, img.height);
            const w = Math.round(img.width * scale);
            const h = Math.round(img.height * scale);

            const canvas = document.createElement('canvas');
            canvas.width = w;
            canvas.height = h;
            const ctx = canvas.getContext('2d');

            if (!ctx) {
                resolve(blob);
                return;
            }

            ctx.drawImage(img, 0, 0, w, h);
            canvas.toBlob(
                (result) => {
                    // Освобождаем ресурсы canvas
                    canvas.width = 0;
                    canvas.height = 0;
                    resolve(result || blob);
                },
                'image/jpeg',
                0.8
            );
        };

        // Не изображение или повреждённый файл — возвращаем как есть
        img.onerror = () => {
            URL.revokeObjectURL(tempUrl);
            resolve(blob);
        };

        img.src = tempUrl;
    });

/**
 * Загружает защищённое изображение через apiClient и возвращает object URL.
 * При указании maxSize — уменьшает blob на canvas перед созданием URL.
 * @param normalizedSrc - Нормализованный URL
 * @param maxSize - Максимальная сторона миниатюры (опционально)
 * @returns object URL блоба
 */
const fetchSecureBlob = async (normalizedSrc: string, maxSize?: number): Promise<string> => {
    const cleanSrc = stripApiPrefix(normalizedSrc);
    const response = await apiClient.get(cleanSrc, { responseType: 'blob' });
    let blob: Blob = response.data;

    // Уменьшаем изображение для экономии GPU-памяти
    if (maxSize) {
        blob = await downscaleImageBlob(blob, maxSize);
    }

    return URL.createObjectURL(blob);
};

// ─── Хук ─────────────────────────────────────────────────────────────────────

/**
 * Загружает изображение с учётом авторизации и кэширует результат.
 * @param src - URL изображения (может быть публичным или требующим JWT)
 * @param fallback - Запасное значение src, если загрузка не удалась
 * @returns Актуальный src для тега img (blob-URL, обычный URL или fallback)
 */
export const useSecureImage = (src: string | undefined, fallback: string = '', maxSize?: number) => {
    const [imageSrc, setImageSrc] = useState<string>(() => {
        // Если в кэше уже есть готовый URL — используем сразу (синхронно)
        if (src && !isDefaultAvatarUrl(src)) {
            const key = normalizeMediaUrl(src);
            const cacheKey = maxSize ? `${key}@thumb${maxSize}` : key;
            const cached = cache.get(cacheKey);
            if (cached) return cached.objectUrl;
        }
        return fallback;
    });

    useEffect(() => {
        // Если URL отсутствует или является заглушкой бэкенда — используем fallback
        if (!src || isDefaultAvatarUrl(src)) {
            setImageSrc(fallback);
            return;
        }

        const key = normalizeMediaUrl(src);
        const cacheKey = maxSize ? `${key}@thumb${maxSize}` : key;
        let isMounted = true;

        // Попадание в кэш — просто retain и отдаём
        const cached = cache.get(cacheKey);
        if (cached) {
            retain(cacheKey);
            setImageSrc(cached.objectUrl);
            return () => {
                isMounted = false;
                release(cacheKey);
            };
        }

        // ─── Публичные URL — проверяем 1×1 и кэшируем ───

        if (isDirectMediaUrl(key)) {
            let loadPromise = pending.get(cacheKey);
            if (!loadPromise) {
                loadPromise = probeImageSource(key).then(({ loaded, isTinyPixel }) => {
                    const result = !loaded || isTinyPixel ? fallback : key;
                    cache.set(cacheKey, { objectUrl: result, refCount: 0 });
                    pending.delete(cacheKey);
                    return result;
                });
                pending.set(cacheKey, loadPromise);
            }

            loadPromise.then((url) => {
                retain(cacheKey);
                if (isMounted) setImageSrc(url);
            }).catch(() => {
                if (isMounted) setImageSrc(fallback);
            });

            return () => {
                isMounted = false;
                if (cache.has(cacheKey)) release(cacheKey);
            };
        }

        // ─── Защищённые URL — загружаем blob через apiClient ───

        let loadPromise = pending.get(cacheKey);
        if (!loadPromise) {
            loadPromise = fetchSecureBlob(key, maxSize)
                .then(async (objectUrl) => {
                    const { loaded, isTinyPixel } = await probeImageSource(objectUrl);
                    if (!loaded || isTinyPixel) {
                        URL.revokeObjectURL(objectUrl);
                        cache.set(cacheKey, { objectUrl: fallback, refCount: 0 });
                        pending.delete(cacheKey);
                        return fallback;
                    }
                    cache.set(cacheKey, { objectUrl, refCount: 0 });
                    pending.delete(cacheKey);
                    return objectUrl;
                })
                .catch((error) => {
                    console.error('Не удалось загрузить защищённое изображение:', error);
                    pending.delete(cacheKey);
                    return fallback;
                });
            pending.set(cacheKey, loadPromise);
        }

        loadPromise.then((url) => {
            retain(cacheKey);
            if (isMounted) setImageSrc(url);
        });

        return () => {
            isMounted = false;
            if (cache.has(cacheKey)) release(cacheKey);
        };
    }, [src, fallback, maxSize]);

    return imageSrc;
};
