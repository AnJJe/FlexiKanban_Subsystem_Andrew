/**
 * @module DeepSearchResults
 * @description Список результатов deep-поиска задач (рекурсивный по подпроектам).
 * Показывает breadcrumbs из task.path для навигации к исходной доске.
 */

import React from 'react';
import { motion, AnimatePresence } from 'framer-motion';
import {
    Chip,
    CircularProgress,
    Typography,
} from '@mui/material';
import FolderIcon from '@mui/icons-material/Folder';
import DashboardIcon from '@mui/icons-material/Dashboard';
import AssignmentIcon from '@mui/icons-material/Assignment';
import AccountTreeIcon from '@mui/icons-material/AccountTree';
import { KanbanTask, TaskPathNode } from '../types/board';
import styles from './deep-search-results.module.scss';

/** Пропсы компонента результатов deep-поиска */
interface DeepSearchResultsProps {
    /** Найденные задачи */
    tasks: KanbanTask[];
    /** Общее количество найденных задач */
    total: number;
    /** Флаг загрузки */
    loading: boolean;
    /** ID задач текущей доски — для определения локальных vs подпроектных */
    localTaskIds: Set<string>;
    /** Клик по задаче, которая находится на текущей доске */
    onLocalTaskClick: (task: KanbanTask) => void;
    /** Клик по задаче с другой доски: presenter сам определяет точный route */
    onRemoteTaskClick: (task: KanbanTask) => void;
}

/** Русские названия приоритетов */
const priorityLabels: Record<string, string> = {
    critical: 'Критический',
    high: 'Высокий',
    medium: 'Средний',
    low: 'Низкий',
};

const priorityChipClassNames: Record<string, string> = {
    critical: styles.priorityCritical,
    high: styles.priorityHigh,
    medium: styles.priorityMedium,
    low: styles.priorityLow,
};

/** Иконка для узла breadcrumb по его kind */
function PathNodeIcon({ kind }: { kind?: string }) {
    switch (kind) {
        case 'project':
            return <FolderIcon className={styles.pathNodeIcon} />;
        case 'board':
            return <DashboardIcon className={styles.pathNodeIcon} />;
        default:
            return <AssignmentIcon className={styles.pathNodeIcon} />;
    }
}

/**
 * Рендерит breadcrumb-цепочку из path задачи.
 * @param path - Массив узлов пути
 */
const renderBreadcrumbs = (path?: TaskPathNode[]) => {
    if (!path || path.length === 0) return null;

    return (
        <div className={styles.breadcrumbs}>
            {path.map((node, i) => (
                <React.Fragment key={node.id || i}>
                    {i > 0 && <span className={styles.breadcrumbSeparator}>/</span>}
                    <span className={styles.breadcrumbNode}>
                        <PathNodeIcon kind={node.kind} />
                        <span>{node.title || node.id}</span>
                    </span>
                </React.Fragment>
            ))}
        </div>
    );
};
/**
 * Отображает список результатов рекурсивного deep-поиска.
 * @param props - Результаты поиска и обработчики перехода
 * @returns JSX списка результатов
 */
export function DeepSearchResults({
    tasks,
    total,
    loading,
    localTaskIds,
    onLocalTaskClick,
    onRemoteTaskClick,
}: DeepSearchResultsProps) {
    /**
     * Обработка клика по задаче:
     * — если задача есть на текущей доске → закрываем поиск, подсвечиваем
     * — иначе → отдаём задачу presenter-слою, чтобы он вычислил точную доску
     */
    const handleItemClick = (task: KanbanTask) => {
        if (localTaskIds.has(task.id)) {
            onLocalTaskClick(task);
            return;
        }

        onRemoteTaskClick(task);
    };

    const renderContent = () => {
        if (loading) {
            return (
                <div className={styles.loading}>
                    <CircularProgress size={28} className={styles.spinner} />
                    <Typography variant="body2" className={styles.loadingText}>
                        Поиск в подпроектах...
                    </Typography>
                </div>
            );
        }

        if (tasks.length === 0) {
            return (
                <div className={styles.empty}>
                    <Typography variant="body2" className={styles.emptyText}>
                        Ничего не найдено в подпроектах
                    </Typography>
                </div>
            );
        }

        return (
            <div className={styles.list}>
                <AnimatePresence>
                    {tasks.map(task => (
                        <motion.div
                            key={task.id}
                            className={styles.item}
                            initial={{ opacity: 0, y: 8 }}
                            animate={{ opacity: 1, y: 0 }}
                            exit={{ opacity: 0, y: -8 }}
                            transition={{ duration: 0.2 }}
                            onClick={() => handleItemClick(task)}
                        >
                            <div className={styles.itemMain}>
                                <Typography
                                    variant="body2"
                                    className={`${styles.itemTitle} ${task.done ? styles.itemTitleDone : ''}`}
                                >
                                    {task.title}
                                </Typography>
                                <div className={styles.itemMeta}>
                                    {task.priority && (
                                        <Chip
                                            label={priorityLabels[task.priority] ?? task.priority}
                                            size="small"
                                            className={`${styles.chip} ${priorityChipClassNames[task.priority] ?? ''}`}
                                        />
                                    )}
                                    {task.done && (
                                        <Chip
                                            label="Готово"
                                            size="small"
                                            className={`${styles.chip} ${styles.doneChip}`}
                                        />
                                    )}
                                </div>
                            </div>
                            {renderBreadcrumbs(task.path)}
                            {task.description && (
                                <Typography
                                    variant="caption"
                                    className={styles.itemDesc}
                                >
                                    {task.description.length > 120
                                        ? `${task.description.slice(0, 120)}...`
                                        : task.description}
                                </Typography>
                            )}
                        </motion.div>
                    ))}
                </AnimatePresence>
            </div>
        );
    };

    return (
        <div className={styles.results}>
            <div className={styles.header}>
                <div className={styles.headerLeft}>
                    <div className={styles.headerIcon}>
                        <AccountTreeIcon />
                    </div>
                    <Typography className={styles.headerTitle} variant="h6">
                        Результаты поиска
                    </Typography>
                </div>
                <span className={styles.counter}>
                    {total} задач
                </span>
            </div>

            <div className={styles.content}>
                {renderContent()}
            </div>
        </div>
    );
}
