/**
 * @module UseDelayedFlag
 * @description Хук для отложенного включения булевого флага.
 * Используется, чтобы не показывать loading-шелл на быстром интернете,
 * когда данные приходят за несколько десятков миллисекунд.
 */

import { useEffect, useState } from 'react';

/**
 * Возвращает `true` только если исходный флаг удерживается в положении `true`
 * дольше указанной задержки. При сбросе исходного флага в `false` результат
 * немедленно становится `false`.
 * @param flag - Исходный булевый флаг (например, `loading`)
 * @param delayMs - Задержка включения в миллисекундах (по умолчанию 250)
 * @returns Отложенный флаг
 */
export function useDelayedFlag(flag: boolean, delayMs = 250): boolean {
    const [delayed, setDelayed] = useState(false);

    useEffect(() => {
        if (!flag) {
            setDelayed(false);
            return;
        }

        const timer = setTimeout(() => {
            setDelayed(true);
        }, delayMs);

        return () => clearTimeout(timer);
    }, [flag, delayMs]);

    return delayed;
}
