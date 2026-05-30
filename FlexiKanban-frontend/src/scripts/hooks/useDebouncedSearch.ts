/**
 * @module UseDebouncedSearch
 * @description Хук для дебаунса поисковых запросов с отменой устаревших ответов.
 * Универсальный — не привязан к конкретному API.
 */

import { useState, useEffect, useRef, useCallback } from 'react';

/** Параметры хука */
interface UseDebouncedSearchOptions<T> {
    /** Функция-запрос, принимающая строку поиска */
    fetcher: (query: string) => Promise<T[]>;
    /** Задержка дебаунса в мс (по умолчанию 300) */
    delay?: number;
    /** Минимальная длина строки для отправки запроса (по умолчанию 2) */
    minLength?: number;
}

/** Результат хука */
interface UseDebouncedSearchResult<T> {
    /** Текущие результаты поиска */
    results: T[];
    /** Флаг загрузки */
    loading: boolean;
    /** Текст ошибки */
    error: string | null;
    /** Сбросить результаты вручную */
    reset: () => void;
}

/**
 * Хук для поиска с дебаунсом и защитой от гонок запросов.
 * @param query - Строка поиска
 * @param options - Параметры хука
 * @returns Результаты поиска, состояние загрузки и ошибки
 */
export function useDebouncedSearch<T>(
    query: string,
    options: UseDebouncedSearchOptions<T>,
): UseDebouncedSearchResult<T> {
    const { fetcher, delay = 300, minLength = 2 } = options;
    const [results, setResults] = useState<T[]>([]);
    const [loading, setLoading] = useState(false);
    const [error, setError] = useState<string | null>(null);

    // Счётчик версий запросов для игнорирования устаревших ответов
    const requestVersionRef = useRef(0);

    useEffect(() => {
        const trimmed = query.trim();

        // Если строка слишком короткая — сбрасываем результаты
        if (trimmed.length < minLength) {
            setResults([]);
            setLoading(false);
            setError(null);
            return;
        }

        setLoading(true);
        requestVersionRef.current += 1;
        const version = requestVersionRef.current;

        const timer = setTimeout(async () => {
            try {
                const data = await fetcher(trimmed);
                // Игнорируем устаревший ответ
                if (requestVersionRef.current !== version) return;
                setResults(data);
                setError(null);
            } catch {
                if (requestVersionRef.current !== version) return;
                setResults([]);
                setError('Ошибка поиска');
            } finally {
                if (requestVersionRef.current === version) {
                    setLoading(false);
                }
            }
        }, delay);

        return () => clearTimeout(timer);
    }, [query, fetcher, delay, minLength]);

    const reset = useCallback(() => {
        requestVersionRef.current += 1;
        setResults([]);
        setLoading(false);
        setError(null);
    }, []);

    return { results, loading, error, reset };
}
