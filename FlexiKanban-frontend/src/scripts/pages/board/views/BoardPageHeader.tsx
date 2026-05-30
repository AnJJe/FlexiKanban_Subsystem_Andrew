/**
 * @module ViewsBoardPageHeader
 * @description Шапка страницы доски: кнопка «назад», заголовок, серверный поиск задач
 * и переключатель режимов поиска (level / deep).
 */

import {
    IconButton,
    ToggleButton,
    ToggleButtonGroup,
    Tooltip,
    Typography,
} from '@mui/material';
import ArrowBackIcon from '@mui/icons-material/ArrowBack';
import AccountTreeIcon from '@mui/icons-material/AccountTree';
import ViewColumnIcon from '@mui/icons-material/ViewColumn';
import { SearchSuggestionsField } from '../../../components/SearchSuggestionsField';
import styles from './board-page-header.module.scss';

/** Пропсы шапки страницы доски */
interface BoardPageHeaderProps {
    /** Название доски */
    boardTitle?: string;
    /** Подсказки для поля поиска */
    searchOptions: string[];
    /** Текущая строка поиска */
    searchQuery: string;
    /** Режим поиска: level (текущая доска) или deep (рекурсивный) */
    searchMode: 'level' | 'deep';
    /** Завершена ли анимация перехода страницы */
    isTransitionComplete: boolean;
    /** Колбэк изменения строки поиска */
    onSearchQueryChange: (query: string) => void;
    /** Колбэк изменения режима поиска */
    onSearchModeChange: (mode: 'level' | 'deep') => void;
    /** Колбэк навигации назад */
    onGoBack: () => void;
}

/**
 * Шапка страницы доски с поиском задач и переключателем режимов.
 */
export function BoardPageHeader({
    boardTitle,
    searchOptions,
    searchQuery,
    searchMode,
    isTransitionComplete,
    onSearchQueryChange,
    onSearchModeChange,
    onGoBack,
}: BoardPageHeaderProps) {
    return (
        <div className={styles.header}>
            <div className={styles.titleTile}>
                <IconButton
                    onClick={onGoBack}
                    className={styles.backButton}
                >
                    <ArrowBackIcon className={styles.backIcon} />
                </IconButton>
                <div>
                    <Typography
                        variant="h5"
                        component="h1"
                        className={`${styles.title} ${isTransitionComplete ? styles.titleAnimate : ''}`}
                    >
                        {boardTitle ? `Доска «${boardTitle}»` : 'Доска'}
                    </Typography>
                </div>
            </div>

            <div className={styles.controls}>
                <div className={styles.searchRow}>
                    <SearchSuggestionsField
                        options={searchOptions}
                        className={styles.searchInput}
                        value={searchQuery}
                        placeholder="Поиск задач..."
                        onChange={onSearchQueryChange}
                    />

                    {/* Переключатель режимов поиска */}
                    <ToggleButtonGroup
                        value={searchMode}
                        exclusive
                        onChange={(_e, val) => {
                            if (val) onSearchModeChange(val as 'level' | 'deep');
                        }}
                        size="small"
                        className={styles.searchMode}
                    >
                        <ToggleButton value="level">
                            <Tooltip title="Поиск на текущей доске" disableInteractive>
                                <ViewColumnIcon className={styles.modeIcon} />
                            </Tooltip>
                        </ToggleButton>
                        <ToggleButton value="deep">
                            <Tooltip title="Рекурсивный поиск в подпроектах" disableInteractive>
                                <AccountTreeIcon className={styles.modeIcon} />
                            </Tooltip>
                        </ToggleButton>
                    </ToggleButtonGroup>
                </div>
            </div>
        </div>
    );
}
