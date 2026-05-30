/**
 * @module ViewsBoardcolumnssection
 * @description Компонент представления и UI-структура соответствующей части приложения.
 */

import { createPortal } from 'react-dom';
import {
    CollisionDetection,
    DndContext,
    DragEndEvent,
    DragOverEvent,
    DragStartEvent,
    DragOverlay,
} from '@dnd-kit/core';
import { SortableContext, rectSortingStrategy } from '@dnd-kit/sortable';
import { Typography } from '@mui/material';
import AddIcon from '@mui/icons-material/Add';
import ChevronLeftIcon from '@mui/icons-material/ChevronLeft';
import ChevronRightIcon from '@mui/icons-material/ChevronRight';
import ViewColumnIcon from '@mui/icons-material/ViewColumn';
import { SensorDescriptor, SensorOptions } from '@dnd-kit/core';
import { KanbanColumn, KanbanTask } from '../types/board';
import { KanbanColumn as KanbanColumnView } from './KanbanColumn';
import { TaskCard } from './TaskCard';
import styles from './board-columns-section.module.scss';

interface BoardColumnsSectionProps {
    columns: KanbanColumn[];
    sensors: SensorDescriptor<SensorOptions>[];
    isTransitionComplete: boolean;
    activeTask: KanbanTask | null;
    recentlyDroppedColumnId: string | null;
    collisionDetectionStrategy: CollisionDetection;
    columnsStageStyle: React.CSSProperties;
    stageRef: React.Ref<HTMLDivElement>;
    viewportRef: React.Ref<HTMLDivElement>;
    isStackedColumnsLayout: boolean;
    hasHiddenColumns: boolean;
    startIndex: number;
    maxStartIndex: number;
    visibleRangeStart: number;
    visibleRangeEnd: number;
    totalColumns: number;
    getTasksForColumn: (columnId: string) => KanbanTask[];
    onDragStart: (event: DragStartEvent) => void;
    onDragOver: (event: DragOverEvent) => void;
    onDragEnd: (event: DragEndEvent) => void;
    onTaskClick: (task: KanbanTask) => void;
    onOpenTaskChat: (task: KanbanTask) => void;
    onNavigateToSubProject: (subProjectId: string) => void;
    onAddTask: (columnId: string) => void;
    onDeleteColumn: (columnId: string) => void;
    onRenameColumn: (columnId: string, title: string) => void;
    onUpdateColumnColor: (columnId: string, color: Record<string, unknown>) => void;
    onOpenAddColumn: () => void;
    onNextColumns: () => void;
    onPrevColumns: () => void;
    /** ID подсвечиваемой задачи (после перехода из deep search) */
    highlightedTaskId?: string | null;
}

/**
 * Компонент BoardColumnsSection.
 */
export function BoardColumnsSection({
    columns,
    sensors,
    isTransitionComplete,
    activeTask,
    recentlyDroppedColumnId,
    collisionDetectionStrategy,
    columnsStageStyle,
    stageRef,
    viewportRef,
    isStackedColumnsLayout,
    hasHiddenColumns,
    startIndex,
    maxStartIndex,
    visibleRangeStart,
    visibleRangeEnd,
    totalColumns,
    getTasksForColumn,
    onDragStart,
    onDragOver,
    onDragEnd,
    onTaskClick,
    onOpenTaskChat,
    onNavigateToSubProject,
    onAddTask,
    onDeleteColumn,
    onRenameColumn,
    onUpdateColumnColor,
    onOpenAddColumn,
    onNextColumns,
    onPrevColumns,
    highlightedTaskId,
}: BoardColumnsSectionProps) {
    const sectionClassName = `${styles.section} ${isTransitionComplete ? styles.sectionAnimate : styles.sectionPending}`;
    const viewportClassName = `${styles.viewport} ${hasHiddenColumns ? styles.viewportFramed : ''}`;
    const trackClassName = `${styles.track} ${isStackedColumnsLayout ? styles.trackStacked : ''}`;

    return (
    <div
        className={sectionClassName}
    >
        <div className={styles.header}>
            <div className={styles.titleWrapper}>
                <div className={styles.iconWrapper}>
                    <ViewColumnIcon />
                </div>
                <Typography variant="h6" className={styles.title}>
                    Колонки
                </Typography>
            </div>

            <div className={styles.actions}>
                <button
                    className={styles.addButton}
                    onClick={onOpenAddColumn}
                    type="button"
                >
                    <AddIcon className={styles.addButtonIcon} />
                    Новая колонка
                </button>

                {hasHiddenColumns && (
                    <div className={styles.carouselControls}>
                        <button
                            className={styles.navButton}
                            onClick={onPrevColumns}
                            disabled={startIndex === 0}
                            type="button"
                        >
                            <ChevronLeftIcon />
                        </button>
                        <button
                            className={styles.navButton}
                            onClick={onNextColumns}
                            disabled={startIndex >= maxStartIndex}
                            type="button"
                        >
                            <ChevronRightIcon />
                        </button>
                    </div>
                )}

                <div className={styles.counter}>
                    {hasHiddenColumns ? `${visibleRangeStart}-${visibleRangeEnd} из ${totalColumns}` : totalColumns}
                </div>
            </div>
        </div>

        <div className={styles.content} style={columnsStageStyle}>
            <DndContext
                sensors={sensors}
                collisionDetection={collisionDetectionStrategy}
                onDragStart={onDragStart}
                onDragOver={onDragOver}
                onDragEnd={onDragEnd}
            >
                <div className={styles.stage} ref={stageRef}>
                    <div className={styles.viewportShell}>
                        <div
                            className={viewportClassName}
                            ref={viewportRef}
                        >
                            <SortableContext
                                items={columns.map((column) => column.id)}
                                strategy={rectSortingStrategy}
                            >
                                <div className={trackClassName}>
                                    {columns.map((column) => (
                                        <KanbanColumnView
                                            key={column.id}
                                            column={column}
                                            tasks={getTasksForColumn(column.id)}
                                            isRecentlyDropped={recentlyDroppedColumnId === column.id}
                                            highlightedTaskId={highlightedTaskId}
                                            onTaskClick={onTaskClick}
                                            onOpenTaskChat={onOpenTaskChat}
                                            onNavigateToSubProject={onNavigateToSubProject}
                                            onAddTask={onAddTask}
                                            onDeleteColumn={onDeleteColumn}
                                            onRenameColumn={onRenameColumn}
                                            onUpdateColumnColor={onUpdateColumnColor}
                                        />
                                    ))}
                                </div>
                            </SortableContext>
                        </div>
                    </div>
                </div>

                {createPortal(
                    <DragOverlay>
                        {activeTask ? (
                            <TaskCard task={activeTask} onClick={() => { }} isDragOverlay />
                        ) : null}
                    </DragOverlay>,
                    document.body
                )}
            </DndContext>
        </div>
    </div>
    );
}
