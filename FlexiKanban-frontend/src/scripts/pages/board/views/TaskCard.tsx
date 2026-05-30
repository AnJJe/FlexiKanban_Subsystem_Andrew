/**
 * @module ViewsTaskcard
 * @description Компонент представления и UI-структура соответствующей части приложения.
 */

import React, { useMemo } from 'react';
import { useSortable } from '@dnd-kit/sortable';
import { CSS } from '@dnd-kit/utilities';
import DragIndicatorIcon from '@mui/icons-material/DragIndicator';
import ChatBubbleOutlineIcon from '@mui/icons-material/ChatBubbleOutline';
import AccountTreeIcon from '@mui/icons-material/AccountTree';
import StarIcon from '@mui/icons-material/Star';
import { Tooltip } from '@mui/material';
import { KanbanTask } from '../types/board';
import styles from './task-card.module.scss';

interface TaskCardProps {
    task: KanbanTask;
    /** Задача подсвечена (переход из deep search) */
    isHighlighted?: boolean;
    onClick: (task: KanbanTask) => void;
    onOpenChat?: (task: KanbanTask) => void;
    onNavigateToSubProject?: (subProjectId: string) => void;
    isDragOverlay?: boolean;
}

const priorityLabels: Record<string, string> = {
    critical: 'Критический',
    high: 'Высокий',
    medium: 'Средний',
    low: 'Низкий',
};

const difficultyLabels: Record<string, string> = {
    easy: 'Лёгкая',
    medium: 'Средняя',
    hard: 'Сложная',
};

const priorityClassNames: Record<string, string> = {
    critical: styles.priorityCritical,
    high: styles.priorityHigh,
    medium: styles.priorityMedium,
    low: styles.priorityLow,
};

function isOverdue(endDate?: string): boolean {
    if (!endDate) return false;
    return new Date(endDate) < new Date();
}

// Плавная анимация смягчает hover-эффект и перестроение позиции карточки при сортировке
const TASK_CARD_INTERACTION_TRANSITION =
    'transform 280ms cubic-bezier(0.22, 1, 0.36, 1), box-shadow 280ms cubic-bezier(0.22, 1, 0.36, 1), border-color 280ms cubic-bezier(0.22, 1, 0.36, 1), opacity 220ms ease-out';

function formatDate(date?: string): string {
    if (!date) return '';
    return new Date(date).toLocaleDateString('ru-RU', { day: 'numeric', month: 'short' });
}

/**
 * Компонент TaskCard.
 * Обёрнут в React.memo — перерисовывается только при изменении task или isDragOverlay.
 */
export const TaskCard: React.FC<TaskCardProps> = React.memo(({ task, isHighlighted, onClick, onOpenChat, onNavigateToSubProject, isDragOverlay }) => {
    const {
        attributes,
        listeners,
        setNodeRef,
        transform,
        transition,
        isDragging,
    } = useSortable({
        id: task.id,
        data: { type: 'task', task },
        disabled: Boolean(isDragOverlay),
    });

    // useMemo на стилях: сам стиль переисчислять нет смысла, пока не изменились
    // transform / transition / isDragging / isDragOverlay — это помогает React
    // пропускать коммит в DOM при стабильных позициях.
    const overlayStyle = useMemo<React.CSSProperties>(() => {
        if (isDragOverlay) {
            return {
                opacity: 1,
                cursor: 'grabbing',
                pointerEvents: 'none',
            };
        }
        return {
            transform: CSS.Transform.toString(transform),
            transition: isDragging ? transition : TASK_CARD_INTERACTION_TRANSITION,
            pointerEvents: isDragging ? 'none' : undefined,
        };
    }, [isDragOverlay, transform, transition, isDragging]);

    const overdue = !task.done && isOverdue(task.end_date);
    const hasChatButton = Boolean(onOpenChat);
    const hasSubprojectButton = Boolean(task.sub_project_id && onNavigateToSubProject);
    const titleClassName = `${styles.title} ${hasSubprojectButton ? styles.titleWithSubproject : hasChatButton ? styles.titleWithChat : ''}`;

    return (
        <div
            id={`task-card-${task.id}`}
            ref={setNodeRef}
            style={overlayStyle}
            className={`${styles.card} ${isDragging ? styles.cardDragging : ''} ${isDragOverlay ? styles.cardOverlay : ''} ${isHighlighted ? styles.cardHighlighted : ''}`}
            onClick={(e) => { e.stopPropagation(); onClick(task); }}
        >
            {/* Цветовая полоска */}
            {task.color_indication && (
                <div
                    className={styles.colorStrip}
                    style={{ backgroundColor: task.color_indication }}
                />
            )}

            {/* Ручка перетаскивания */}
            <div
                className={styles.dragHandle}
                {...attributes}
                {...listeners}
                onClick={(e) => e.stopPropagation()}
            >
                <DragIndicatorIcon className={styles.dragHandleIcon} />
            </div>

            {/* Кнопка чата */}
            {onOpenChat && (
                <Tooltip title="Чат задачи"  disableInteractive placement="left">
                    <button
                        className={styles.chatButton}
                        type="button"
                        onClick={(e) => {
                            e.stopPropagation();
                            onOpenChat(task);
                        }}
                    >
                        <ChatBubbleOutlineIcon className={styles.chatIcon} />
                    </button>
                </Tooltip>
            )}

            {/* Индикатор подпроекта */}
            {task.sub_project_id && onNavigateToSubProject && (
                <Tooltip title="Открыть подпроект" disableInteractive placement="left">
                    <button
                        className={styles.subprojectButton}
                        type="button"
                        onClick={(e) => {
                            e.stopPropagation();
                            onNavigateToSubProject(task.sub_project_id!);
                        }}
                    >
                        <AccountTreeIcon className={styles.subprojectIcon} />
                    </button>
                </Tooltip>
            )}

            <div className={titleClassName}>
                {/* Индикатор избранного */}
                {task.favorite && (
                    <StarIcon className={styles.favoriteIcon} />
                )}
                <span className={styles.titleText}>{task.title}</span>
            </div>

            {task.description && (
                <div className={styles.description}>{task.description}</div>
            )}

            <div className={styles.footer}>
                <div className={styles.meta}>
                    {task.priority && (
                        <div className={`${styles.priority} ${priorityClassNames[task.priority] ?? ''}`}>
                            Приоритет: {priorityLabels[task.priority] || task.priority}
                        </div>
                    )}
                    {task.difficulty && (
                        <div className={styles.difficulty}>
                            Сложность: {difficultyLabels[task.difficulty] || task.difficulty}
                        </div>
                    )}
                    {task.done && (
                        <div className={styles.doneBadge}>Готово</div>
                    )}
                </div>

                {task.end_date && (
                    <span className={`${styles.date} ${overdue ? styles.dateOverdue : ''}`}>
                        <span className={`material-icons ${styles.scheduleIcon}`}>schedule</span>
                        {formatDate(task.end_date)}
                    </span>
                )}
            </div>
        </div>
    );
});

TaskCard.displayName = 'TaskCard';
