/**
 * @module ViewsThemes
 * @description Компонент представления и UI-структура соответствующей части приложения.
 */

import { useEffect, useState } from "react";

import {THEMES} from "../hooks/themes";

/** Инициализирует тему из localStorage перед первым рендером */
export const initializeTheme = () => {
    const savedTheme = localStorage.getItem('theme');
    const themeFromDom = document.documentElement.getAttribute('data-theme');
    const initialTheme = savedTheme || themeFromDom || THEMES.LIGHT;
    document.documentElement.setAttribute('data-theme', initialTheme);
    return initialTheme;
};

/** Хук для управления темой приложения */
export const useTheme = (initialTheme: string) => {
    const [theme, setTheme] = useState(initialTheme);

    useEffect(() => {
        const handleStorageChange = (e: StorageEvent) => {
            if (e.key === 'theme') {
                setTheme(e.newValue || THEMES.LIGHT);
            }
        };

        window.addEventListener('storage', handleStorageChange);
        return () => window.removeEventListener('storage', handleStorageChange);
    }, []);

    /** Переключает тему и сохраняет в localStorage */
    const toggleTheme = () => {
        const newTheme = theme === THEMES.LIGHT ? THEMES.DARK : THEMES.LIGHT;
        document.documentElement.setAttribute('data-theme', newTheme);
        localStorage.setItem('theme', newTheme);
        setTheme(newTheme);
    };

    return { theme, toggleTheme };
};
