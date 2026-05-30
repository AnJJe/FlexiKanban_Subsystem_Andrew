/**
 * @module ComponentsSearchSuggestionsField
 * @description Поле поиска с выпадающим списком подсказок на базе MUI Menu.
 */

import React, { useMemo, useRef, useState } from 'react';
import type { SxProps, Theme } from '@mui/material/styles';
import {
    Fade,
    IconButton,
    InputAdornment,
    Menu,
    MenuItem,
    TextField,
} from '@mui/material';
import ClearIcon from '@mui/icons-material/Clear';
import SearchIcon from '@mui/icons-material/Search';

/**
 * Z-index для локальных выпадающих списков, которые должны оставаться ниже sticky-хедера.
 */
export const HEADER_SAFE_DROPDOWN_Z_INDEX = 99;

/**
 * Стили панели выпадающего списка подсказок.
 */
const SEARCH_SUGGESTIONS_PAPER_SX: SxProps<Theme> = {
    mt: 2.5,
    borderRadius: '16px',
    background: 'var(--card-bg)',
    backdropFilter: 'blur(12px)',
    border: '1px solid var(--border-color)',
    boxShadow: '0 8px 32px rgba(0,0,0,0.12)',
};

/**
 * Стили элемента списка подсказок.
 */
const SEARCH_SUGGESTION_ITEM_SX: SxProps<Theme> = {
    borderRadius: '8px',
    m: 0.5,
    color: 'var(--text-color)',
    transition: 'all 0.2s',
    '&:hover': {
        background: 'rgba(var(--accent-color-rgb), 0.1) !important',
    },
    '&.Mui-focusVisible': {
        background: 'rgba(var(--accent-color-rgb), 0.1) !important',
    },
};

/** Пропсы поля поиска с подсказками. */
interface SearchSuggestionsFieldProps {
    /** Набор возможных подсказок. */
    options: string[];
    /** Текущее значение поля поиска. */
    value: string;
    /** Плейсхолдер поля. */
    placeholder: string;
    /** Дополнительный CSS-класс корневой обёртки. */
    className?: string;
    /** Обработчик изменения значения. */
    onChange: (value: string) => void;
}

/**
 * Поле поиска с подсказками, реализованными через Menu и Fade.
 * @param props - Пропсы компонента
 * @returns JSX-элемент поля поиска
 */
export const SearchSuggestionsField: React.FC<SearchSuggestionsFieldProps> = ({
    options,
    value,
    placeholder,
    className,
    onChange,
}) => {
    const [isMenuRequestedOpen, setIsMenuRequestedOpen] = useState(false);
    const anchorRef = useRef<HTMLDivElement | null>(null);
    const inputRef = useRef<HTMLInputElement | null>(null);

    /**
     * Нормализованный уникальный набор подсказок без пустых значений.
     */
    const normalizedOptions = useMemo(
        () => Array.from(new Set(
            options
                .map(option => option.trim())
                .filter(Boolean)
        )),
        [options]
    );

    /**
     * Подсказки, подходящие под текущую строку поиска.
     */
    const filteredOptions = useMemo(() => {
        const normalizedQuery = value.trim().toLowerCase();

        return normalizedOptions.filter(option =>
            normalizedQuery.length === 0
                ? true
                : option.toLowerCase().includes(normalizedQuery)
        );
    }, [normalizedOptions, value]);

    const isMenuOpen = isMenuRequestedOpen && filteredOptions.length > 0;
    const anchorWidth = anchorRef.current?.clientWidth;

    /**
     * Открывает список подсказок при взаимодействии с полем.
     */
    const handleOpenMenu = () => {
        setIsMenuRequestedOpen(true);
    };

    /**
     * Закрывает список подсказок.
     */
    const handleCloseMenu = () => {
        setIsMenuRequestedOpen(false);
    };

    /**
     * Обрабатывает ввод в строке поиска и повторно открывает список подсказок.
     * @param event - Событие изменения значения поля
     */
    const handleInputChange = (event: React.ChangeEvent<HTMLInputElement>) => {
        onChange(event.target.value);
        setIsMenuRequestedOpen(true);
    };

    /**
     * Закрывает список после потери фокуса, если пользователь действительно ушёл из поля.
     */
    const handleInputBlur = () => {
        requestAnimationFrame(() => {
            if (document.activeElement !== inputRef.current) {
                setIsMenuRequestedOpen(false);
            }
        });
    };

    /**
     * Выбирает подсказку и возвращает фокус в строку поиска.
     * @param option - Выбранное значение
     */
    const handleSelectOption = (option: string) => {
        onChange(option);
        setIsMenuRequestedOpen(false);
        requestAnimationFrame(() => {
            inputRef.current?.focus();
        });
    };

    /**
     * Очищает поле поиска и, при наличии подсказок, оставляет список доступным.
     */
    const handleClearValue = () => {
        onChange('');
        setIsMenuRequestedOpen(true);
        requestAnimationFrame(() => {
            inputRef.current?.focus();
        });
    };

    return (
        <>
            <div ref={anchorRef} className={className}>
                <TextField
                    fullWidth
                    size="small"
                    sx={{
                        // Делаем поле поиска по высоте и вертикальному выравниванию идентичным кнопке фильтра.
                        '& .MuiOutlinedInput-root': {
                            height: {
                                xs: 50,
                                sm: 54,
                            },
                            minHeight: {
                                xs: 50,
                                sm: 54,
                            },
                            display: 'flex',
                            alignItems: 'center',
                        },
                        '& .MuiInputBase-input': {
                            height: 'auto',
                            paddingTop: '0 !important',
                            paddingBottom: '0 !important',
                        },
                        '& .MuiInputAdornment-root': {
                            display: 'flex',
                            alignItems: 'center',
                            alignSelf: 'center',
                        },
                    }}
                    value={value}
                    placeholder={placeholder}
                    inputRef={inputRef}
                    onFocus={handleOpenMenu}
                    onBlur={handleInputBlur}
                    onChange={handleInputChange}
                    onKeyDown={(event) => {
                        if (event.key === 'Escape') {
                            handleCloseMenu();
                        }
                    }}
                    InputProps={{
                        startAdornment: (
                            <InputAdornment position="start">
                                <SearchIcon sx={{ color: 'var(--text-color-2)' }} />
                            </InputAdornment>
                        ),
                        endAdornment: value && (
                            <InputAdornment position="end">
                                <IconButton
                                    size="small"
                                    onClick={handleClearValue}
                                    sx={{ color: 'var(--text-color-2)' }}
                                >
                                    <ClearIcon fontSize="small" />
                                </IconButton>
                            </InputAdornment>
                        ),
                    }}
                />
            </div>

            <Menu
                anchorEl={anchorRef.current}
                open={isMenuOpen}
                onClose={handleCloseMenu}
                disableScrollLock
                autoFocus={false}
                disableAutoFocusItem
                disableAutoFocus
                disableEnforceFocus
                disableRestoreFocus
                TransitionComponent={Fade}
                transitionDuration={300}
                anchorOrigin={{
                    vertical: 'bottom',
                    horizontal: 'left',
                }}
                transformOrigin={{
                    vertical: 'top',
                    horizontal: 'left',
                }}
                slotProps={{
                    root: {
                        style: {
                            zIndex: HEADER_SAFE_DROPDOWN_Z_INDEX,
                        },
                    },
                    paper: {
                        sx: {
                            ...SEARCH_SUGGESTIONS_PAPER_SX,
                            width: anchorWidth,
                            minWidth: anchorWidth,
                        },
                    },
                    list: {
                        sx: {
                            p: 1,
                        },
                    },
                }}
            >
                {filteredOptions.map(option => (
                    <MenuItem
                        key={option}
                        onMouseDown={(event) => {
                            // Не даём Menu увести фокус с поля до обработки выбора пункта.
                            event.preventDefault();
                        }}
                        onClick={() => handleSelectOption(option)}
                        sx={SEARCH_SUGGESTION_ITEM_SX}
                    >
                        {option}
                    </MenuItem>
                ))}
            </Menu>
        </>
    );
};
