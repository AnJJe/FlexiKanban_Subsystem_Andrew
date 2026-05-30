/**
 * @module ViewsKanbancolumn
 * @description Компонент представления и UI-структура соответствующей части приложения.
 */

import React, { useCallback, useState } from 'react';
import {
    SortableContext,
    useSortable,
    verticalListSortingStrategy,
    defaultAnimateLayoutChanges,
} from '@dnd-kit/sortable';
import type { AnimateLayoutChanges } from '@dnd-kit/sortable';
import { CSS } from '@dnd-kit/utilities';
import { IconButton, Menu, MenuItem, Fade, Tooltip } from '@mui/material';
import MoreVertIcon from '@mui/icons-material/MoreVert';
import { KanbanColumn as ColumnType, KanbanTask } from '../types/board';
import { TaskCard } from './TaskCard';
import { DeleteConfirmationModal } from '../../../components/modals';
import styles from './kanban-column.module.scss';

const PRESET_COLORS = [
    '#6366f1', '#8b5cf6', '#ec4899', '#ef4444',
    '#f59e0b', '#10b981', '#06b6d4', '#3b82f6',
];

interface KanbanColumnProps {
    column: ColumnType;
    tasks: KanbanTask[];
    isRecentlyDropped?: boolean;
    /** ID подсвечиваемой задачи */
    highlightedTaskId?: string | null;
    onTaskClick: (task: KanbanTask) => void;
    onOpenTaskChat?: (task: KanbanTask) => void;
    onNavigateToSubProject?: (subProjectId: string) => void;
    onAddTask: (columnId: string) => void;
    onDeleteColumn: (columnId: string) => Promise<void> | void;
    onRenameColumn: (columnId: string, title: string) => void;
    onUpdateColumnColor: (columnId: string, color: { hex: string }) => void;
}

/**
 * Компонент KanbanColumn.
 * Обёрнут в React.memo — перерисовывается только при изменении column, tasks или isRecentlyDropped.
 */
export const KanbanColumn: React.FC<KanbanColumnProps> = React.memo(({
    column,
    tasks,
    isRecentlyDropped = false,
    highlightedTaskId,
    onTaskClick,
    onOpenTaskChat,
    onNavigateToSubProject,
    onAddTask,
    onDeleteColumn,
    onRenameColumn,
    onUpdateColumnColor,
}) => {
    const [menuAnchor, setMenuAnchor] = useState<null | HTMLElement>(null);
    const [isEditing, setIsEditing] = useState(false);
    const [editTitle, setEditTitle] = useState(column.title);
    const [showDeleteConfirm, setShowDeleteConfirm] = useState(false);
    const [showColorPicker, setShowColorPicker] = useState(false);
    const animateColumnLayoutChanges = useCallback<AnimateLayoutChanges>((args) => {
        if (args.wasDragging && !args.isSorting) {
            return false;
        }

        return defaultAnimateLayoutChanges(args);
    }, []);

    // useSortable делает колонку одновременно перетаскиваемой и дроп-зоной для задач
    const {
        attributes,
        listeners,
        setNodeRef,
        transform,
        transition,
        isDragging,
    } = useSortable({
        id: column.id,
        data: { type: 'column', column },
        animateLayoutChanges: animateColumnLayoutChanges,
    });

    // Стили трансформации для DnD-перестановки колонок
    const sortableStyle: React.CSSProperties = {
        transform: CSS.Translate.toString(transform),
        transition: transition
            ? `${transition}, opacity 180ms ease-out`
            : 'opacity 180ms ease-out',
        zIndex: isDragging ? 999 : 1,
        opacity: isDragging ? 0.42 : 1,
    };

    const colorHex = (column.color as Record<string, string>)?.hex || '#6366f1';

    const handleRename = () => {
        if (editTitle.trim() && editTitle !== column.title) {
            onRenameColumn(column.id, editTitle.trim());
        }
        setIsEditing(false);
    };

    return (
        <>
            {/* Обёртка useSortable: управляет позицией колонки при DnD-перестановке */}
            <div
                ref={setNodeRef}
                style={sortableStyle}
                {...attributes}
                className={styles.slot}
            >
                <div
                    className={`${styles.column} ${isDragging ? styles.columnDragging : ''} ${isRecentlyDropped ? styles.columnSettling : ''}`}
                >
                    {/* Шапка колонки с цветной заливкой */}
                    <div
                        className={styles.header}
                        style={{ backgroundColor: colorHex }}
                    >
                        <Tooltip title="Меню колонки" disableInteractive>
                            <IconButton
                                size="small"
                                className={styles.menuButtonTile}
                                onClick={(e) => setMenuAnchor(e.currentTarget)}
                            >
                                <MoreVertIcon fontSize="small" />
                            </IconButton>
                        </Tooltip>

                        {isEditing ? (
                            <div className={styles.titleTile}>
                                <input
                                    value={editTitle}
                                    onChange={(e) => setEditTitle(e.target.value)}
                                    onBlur={handleRename}
                                    onKeyDown={(e) => { if (e.key === 'Enter') handleRename(); if (e.key === 'Escape') setIsEditing(false); }}
                                    autoFocus
                                    className={styles.titleInput}
                                />
                            </div>
                        ) : (
                            <div
                                className={styles.titleTile}
                                onDoubleClick={() => { setEditTitle(column.title); setIsEditing(true); }}
                            >
                                <span className={styles.title}>
                                    {column.title}
                                </span>
                            </div>
                        )}

                        <span className={styles.countTile}>{tasks.length}</span>


                        {/* Ручка перетаскивания колонки */}
                        <div
                            className={styles.dragHandle}
                            {...listeners}
                        >
                            <span className={`material-icons ${styles.dragHandleIcon}`}>drag_indicator</span>
                        </div>
                    </div>

                    {/* Список задач */}
                    <div className={styles.body}>
                        <SortableContext
                            items={tasks.map(t => t.id)}
                            strategy={verticalListSortingStrategy}
                        >
                            {tasks.map((task) => (
                                <TaskCard
                                    key={task.id}
                                    task={task}
                                    isHighlighted={highlightedTaskId === task.id}
                                    onClick={onTaskClick}
                                    onOpenChat={onOpenTaskChat}
                                    onNavigateToSubProject={onNavigateToSubProject}
                                />
                            ))}
                        </SortableContext>

                        {tasks.length === 0 && (
                            <div className={styles.placeholder}>
                                {/* Пустая зона сброса */}
                            </div>
                        )}
                    </div>

                    {/* Кнопка добавления задачи */}
                    <button
                        className={styles.addTaskButton}
                        onClick={() => onAddTask(column.id)}
                    >
                        <span className={`material-icons ${styles.addTaskIcon}`}>add</span>
                        Задача
                    </button>

                    {/* Меню колонки */}
                    <Menu
                        anchorEl={menuAnchor}
                        open={Boolean(menuAnchor)}
                        onClose={() => setMenuAnchor(null)}
                        TransitionComponent={Fade}
                        disableScrollLock
                        slotProps={{
                            paper: {
                                className: styles.menuPaper,
                            },
                        }}
                    >
                        <MenuItem
                            onClick={() => {
                                setMenuAnchor(null);
                                // Задержка позволяет анимации закрытия Menu завершиться до появления инпута,
                                // иначе удаление backdrop немедленно вызывает blur на поле ввода
                                setTimeout(() => {
                                    setEditTitle(column.title);
                                    setIsEditing(true);
                                }, 150);
                            }}
                            className={styles.menuItem}
                        >
                            <span className={`material-icons ${styles.menuItemIcon}`}>edit</span>
                            Переименовать
                        </MenuItem>
                        <MenuItem
                            onClick={() => { setShowColorPicker(true); setMenuAnchor(null); }}
                            className={styles.menuItem}
                        >
                            <span className={`material-icons ${styles.menuItemIcon}`}>palette</span>
                            Изменить цвет
                        </MenuItem>
                        <MenuItem
                            onClick={() => { setShowDeleteConfirm(true); setMenuAnchor(null); }}
                            className={`${styles.menuItem} ${styles.menuItemDanger}`}
                        >
                            <span className={`material-icons ${styles.menuItemIcon}`}>delete</span>
                            Удалить
                        </MenuItem>
                    </Menu>

                    {/* Панель выбора цвета */}
                    {showColorPicker && (
                        <div className={styles.colorPicker}>
                            <div className={styles.colorSwatches}>
                                {PRESET_COLORS.map((c) => (
                                    <button
                                        key={c}
                                        type="button"
                                        onClick={() => {
                                            onUpdateColumnColor(column.id, { hex: c });
                                            setShowColorPicker(false);
                                        }}
                                        className={`${styles.colorSwatch} ${colorHex === c ? styles.colorSwatchSelected : ''}`}
                                        style={{ backgroundColor: c }}
                                    />
                                ))}
                            </div>
                            <button
                                type="button"
                                onClick={() => setShowColorPicker(false)}
                                className={styles.colorPickerClose}
                            >
                                Закрыть
                            </button>
                        </div>
                    )}
                </div>
            </div>

            {/* Подтверждение удаления */}
            <DeleteConfirmationModal
                open={showDeleteConfirm}
                onClose={() => setShowDeleteConfirm(false)}
                onConfirm={async () => { await onDeleteColumn(column.id); }}
                itemName={`колонку «${column.title}»`}
            />
        </>
    );
});

KanbanColumn.displayName = 'KanbanColumn';
