/**
 * @module ViewsBoardpage
 * @description Компонент представления и UI-структура соответствующей части приложения.
 */

import React, { useState, useMemo, useCallback, useRef } from 'react';
import { useIsPresent } from 'framer-motion';
import {
    CollisionDetection,
    DragStartEvent,
    closestCenter,
    closestCorners,
} from '@dnd-kit/core';
import { Alert } from '@mui/material';
import { BoardPageViewProps, KanbanTask } from '../types/board';
import { QuickAddTaskModal } from '../components/QuickAddTaskModal';
import { AddColumnModal } from '../components/AddColumnModal';
import { TaskDetailModal } from '../components/TaskDetailModal';
import { ChatPanel } from '../../../components/chat/ChatPanel';
import { BoardColumnsSection } from './BoardColumnsSection';
import { BoardFilesWidget } from './BoardFilesWidget';
import { BoardPageHeader } from './BoardPageHeader';
import { BoardPageSkeleton } from './BoardPageSkeleton';
import { DeepSearchResults } from '../components/DeepSearchResults';
import { usePageTransition } from '../../../components/layouts/page-transition/usePageTransition';
import { useDelayedFlag } from '../../../hooks/useDelayedFlag';
import styles from './board-page.module.scss';

// Геометрия витрины колонок: шаг трека всегда кратен полной ширине колонки с отступом.
const KANBAN_COLUMN_WIDTH = 290;
const KANBAN_COLUMN_GAP = 24;
const KANBAN_VIEWPORT_BLEED_X = 16;
const KANBAN_VIEWPORT_BLEED_Y = 20;
const MOBILE_STACK_BREAKPOINT = 599;

/** Длительность подсветки задачи (мс) */
const HIGHLIGHT_DURATION = 5000;

/**
 * Компонент BoardPageView.
 */
export function BoardPageView({
    board,
    columns,
    tasks,
    loading,
    error,
    projectId,
    boardId,
    sensors,
    activeTask,
    activeColumn,
    recentlyDroppedColumnId,
    handleDragStart,
    handleDragOver,
    handleDragEnd,
    handleCreateColumn,
    handleDeleteColumn,
    handleUpdateColumn,
    handleUpdateColumnColor,
    isAddColumnOpen,
    setIsAddColumnOpen,
    getTasksForColumn,
    handleCreateTask,
    handleUpdateTask,
    handleDeleteTask,
    handleSplitTask,
    addTaskColumnId,
    setAddTaskColumnId,
    detailTask,
    detailTaskLoading,
    projectUsers,
    projectUsersLoading,
    setDetailTask,
    searchQuery,
    setSearchQuery,
    searchMode,
    setSearchMode,
    searchedTasks,
    searchTotal,
    searchLoading,
    isServerSearchActive,
    routeHighlightTaskId,
    clearRouteHighlightTask,
    files,
    handleUploadFile,
    handleDeleteFile,
    handleDownloadFile,
    handleGoBack,
    handleCreateSubProject,
    handleNavigateToSubProject,
    handleNavigateToDeepSearchTask,
}: BoardPageViewProps) {
    const isRoutePresent = useIsPresent();
    const { isTransitionComplete } = usePageTransition();
    const shouldRenderFloatingChat = isRoutePresent && isTransitionComplete;
    // Отложенный loading: на быстрой сети скелетон не успевает появиться и не мигает при page-transition
    const showLoadingShell = useDelayedFlag(loading);
    const [taskChatTask, setTaskChatTask] = useState<KanbanTask | null>(null);
    const [startIndex, setStartIndex] = useState(0);
    const [visibleCount, setVisibleCount] = useState(1);
    const [isStackedColumnsLayout, setIsStackedColumnsLayout] = useState(
        () => window.innerWidth <= MOBILE_STACK_BREAKPOINT
    );
    const [highlightedTaskId, setHighlightedTaskId] = useState<string | null>(null);
    const highlightTimerRef = useRef<ReturnType<typeof setTimeout> | null>(null);
    const stageRef = React.useRef<HTMLDivElement>(null);
    const viewportRef = React.useRef<HTMLDivElement>(null);
    const mouseXRef = React.useRef<number>(-1);

    const totalColumns = columns.length;
    const resolvedVisibleCount = isStackedColumnsLayout
        ? Math.max(1, totalColumns)
        : Math.max(1, Math.min(visibleCount, totalColumns || 1));
    const maxStartIndex = Math.max(0, totalColumns - resolvedVisibleCount);
    const visibleRangeStart = totalColumns === 0 ? 0 : Math.min(startIndex + 1, totalColumns);
    const visibleRangeEnd = totalColumns === 0 ? 0 : Math.min(startIndex + resolvedVisibleCount, totalColumns);
    const viewportWidth = resolvedVisibleCount * KANBAN_COLUMN_WIDTH
        + Math.max(0, resolvedVisibleCount - 1) * KANBAN_COLUMN_GAP
        + (KANBAN_VIEWPORT_BLEED_X * 2);
    const hasHiddenColumns = !isStackedColumnsLayout && totalColumns > resolvedVisibleCount;
    const collisionDetectionStrategy = React.useCallback<CollisionDetection>((args) => {
        if (args.active.data.current?.type === 'column') {
            const columnContainers = args.droppableContainers.filter(
                (container) => container.data.current?.type === 'column'
            );

            return closestCenter({
                ...args,
                droppableContainers: columnContainers,
            });
        }

        return closestCorners(args);
    }, []);

    const columnsStageStyle = useMemo(() => ({
        '--kanban-column-width': `${KANBAN_COLUMN_WIDTH}px`,
        '--kanban-column-gap': `${KANBAN_COLUMN_GAP}px`,
        '--kanban-track-offset': `${startIndex * (KANBAN_COLUMN_WIDTH + KANBAN_COLUMN_GAP)}px`,
        '--kanban-viewport-width': `${viewportWidth}px`,
        '--kanban-viewport-bleed-x': `${KANBAN_VIEWPORT_BLEED_X}px`,
        '--kanban-viewport-bleed-y': `${KANBAN_VIEWPORT_BLEED_Y}px`,
    } as React.CSSProperties), [startIndex, viewportWidth]);

    // Множество ID задач текущей доски — для DeepSearchResults
    const localTaskIds = useMemo(
        () => new Set(tasks.map(t => t.id)),
        [tasks]
    );
    const searchOptions = useMemo(
        () => [...new Set(columns.flatMap((column) => getTasksForColumn(column.id).map((task) => task.title)))],
        [columns, getTasksForColumn]
    );

    // useCallback с пустым списком зависимостей: prop onOpenTaskChat проходит
    // через KanbanColumn.memo → TaskCard.memo. Инлайн-стрелка ломала мемоизацию
    // на каждом тике drag-over и вызывала лавинный ре-рендер всех карточек.
    const handleOpenTaskChat = useCallback((task: KanbanTask) => {
        setTaskChatTask(task);
    }, []);

    const handleNext = useCallback(() => {
        setStartIndex((prev) => (prev < maxStartIndex ? prev + 1 : prev));
    }, [maxStartIndex]);

    const handlePrev = useCallback(() => {
        setStartIndex((prev) => (prev > 0 ? prev - 1 : prev));
    }, []);

    const handleOpenAddColumn = useCallback(() => {
        setIsAddColumnOpen(true);
    }, [setIsAddColumnOpen]);

    /**
     * Прокручивает доску к нужной колонке, подсвечивает карточку задачи и скроллит к ней.
     * Используется как для локального deep-поиска, так и после перехода на другую доску.
     * @param task - Задача, которую нужно показать пользователю
     */
    const highlightTaskOnBoard = useCallback((task: KanbanTask) => {
        const colIndex = columns.findIndex(c => c.id === task.column_id);
        if (colIndex >= 0) {
            const maxStart = Math.max(0, totalColumns - resolvedVisibleCount);
            const targetStart = Math.min(colIndex, maxStart);
            setStartIndex(targetStart);
        }

        if (highlightTimerRef.current) {
            clearTimeout(highlightTimerRef.current);
        }

        setHighlightedTaskId(task.id);

        requestAnimationFrame(() => {
            setTimeout(() => {
                const element = document.getElementById(`task-card-${task.id}`);
                if (element) {
                    element.scrollIntoView({ behavior: 'smooth', block: 'center' });
                }
            }, 350);
        });

        highlightTimerRef.current = setTimeout(() => {
            setHighlightedTaskId(null);
            highlightTimerRef.current = null;
        }, HIGHLIGHT_DURATION);
    }, [columns, resolvedVisibleCount, totalColumns]);

    /**
     * Клик по задаче из deep-поиска, которая находится на текущей доске:
     * 1) закрываем deep search (сбрасываем поиск)
     * 2) прокручиваем карусель к колонке задачи
     * 3) подсвечиваем задачу и прокручиваем к ней
     */
    const handleDeepSearchLocalTask = useCallback((task: KanbanTask) => {
        // Сбрасываем deep search
        setSearchQuery('');
        setSearchMode('level');
        highlightTaskOnBoard(task);
    }, [highlightTaskOnBoard, setSearchQuery, setSearchMode]);

    // Показывать deep-поиск
    const showDeepSearch = isServerSearchActive && searchMode === 'deep';

    React.useLayoutEffect(() => {
        if (loading) return;

        const updateVisibleCount = (width: number) => {
            const effectiveWidth = width > 0 ? width : (window.innerWidth - 64);
            const availableWidth = Math.max(0, effectiveWidth - (KANBAN_VIEWPORT_BLEED_X * 2));
            const nextVisibleCount = Math.floor((availableWidth + KANBAN_COLUMN_GAP) / (KANBAN_COLUMN_WIDTH + KANBAN_COLUMN_GAP));

            setVisibleCount(Math.max(1, nextVisibleCount));
            setIsStackedColumnsLayout(window.innerWidth <= MOBILE_STACK_BREAKPOINT);
        };

        const observer = new ResizeObserver((entries) => {
            if (entries[0]) {
                const width = entries[0].contentRect.width || entries[0].target.clientWidth;
                updateVisibleCount(width);
            }
        });

        if (stageRef.current) {
            observer.observe(stageRef.current);
            updateVisibleCount(stageRef.current.getBoundingClientRect().width);
        }

        return () => observer.disconnect();
    }, [loading]);

    React.useEffect(() => {
        if (startIndex > maxStartIndex) {
            setStartIndex(maxStartIndex);
        }
    }, [maxStartIndex, startIndex]);

    React.useEffect(() => {
        if (!routeHighlightTaskId) {
            return;
        }

        const targetTask = tasks.find(task => task.id === routeHighlightTaskId);
        if (!targetTask) {
            return;
        }

        highlightTaskOnBoard(targetTask);
        clearRouteHighlightTask();
    }, [clearRouteHighlightTask, highlightTaskOnBoard, routeHighlightTaskId, tasks]);

    React.useEffect(() => () => {
        if (highlightTimerRef.current) {
            clearTimeout(highlightTimerRef.current);
            highlightTimerRef.current = null;
        }
    }, []);

    const onDragStartWrapped = useCallback((event: DragStartEvent) => {
        if (event.activatorEvent instanceof MouseEvent) {
            mouseXRef.current = event.activatorEvent.clientX;
        } else if (event.activatorEvent instanceof TouchEvent && event.activatorEvent.touches.length > 0) {
            mouseXRef.current = event.activatorEvent.touches[0].clientX;
        }

        handleDragStart(event);
    }, [handleDragStart]);

    React.useEffect(() => {
        const isDraggingBoardItem = Boolean(activeTask || activeColumn);
        if (!isDraggingBoardItem || isStackedColumnsLayout || !hasHiddenColumns) return;

        const scrollZoneWidth = 100;
        const scrollSpeed = 180;
        let scrollInterval: ReturnType<typeof setInterval> | null = null;

        const handleMouseMove = (event: MouseEvent) => {
            mouseXRef.current = event.clientX;
        };

        window.addEventListener('mousemove', handleMouseMove);

        scrollInterval = setInterval(() => {
            if (!viewportRef.current || mouseXRef.current === -1) return;

            const rect = viewportRef.current.getBoundingClientRect();
            const currentX = mouseXRef.current;

            if (currentX < rect.left + scrollZoneWidth) {
                setStartIndex((prev) => Math.max(0, prev - 1));
            } else if (currentX > rect.right - scrollZoneWidth) {
                setStartIndex((prev) => Math.min(maxStartIndex, prev + 1));
            }
        }, scrollSpeed);

        return () => {
            window.removeEventListener('mousemove', handleMouseMove);
            if (scrollInterval) {
                clearInterval(scrollInterval);
            }
            mouseXRef.current = -1;
        };
    }, [activeColumn, activeTask, hasHiddenColumns, isStackedColumnsLayout, maxStartIndex]);

    if (loading) {
        return showLoadingShell ? <BoardPageSkeleton /> : null;
    }

    return (
        <div className={styles.page}>
            <BoardPageHeader
                boardTitle={board?.title}
                searchOptions={searchOptions}
                searchQuery={searchQuery}
                searchMode={searchMode}
                isTransitionComplete={isTransitionComplete}
                onSearchQueryChange={setSearchQuery}
                onSearchModeChange={setSearchMode}
                onGoBack={handleGoBack}
            />

            {error && (
                <Alert severity="error" className={styles.errorAlert}>
                    {error}
                </Alert>
            )}

            {/* Deep mode: секция результатов — всегда в DOM, раскрывается через CSS grid */}
            <div className={`${styles.deepResultsWrapper} ${showDeepSearch ? styles.deepResultsWrapperOpen : ''}`}>
                <div className={styles.deepResultsWrapperClip}>
                    <DeepSearchResults
                        tasks={searchedTasks}
                        total={searchTotal}
                        loading={searchLoading}
                        localTaskIds={localTaskIds}
                        onLocalTaskClick={handleDeepSearchLocalTask}
                        onRemoteTaskClick={handleNavigateToDeepSearchTask}
                    />
                </div>
            </div>

            <BoardColumnsSection
                columns={columns}
                sensors={sensors}
                isTransitionComplete={isTransitionComplete}
                activeTask={activeTask}
                recentlyDroppedColumnId={recentlyDroppedColumnId}
                collisionDetectionStrategy={collisionDetectionStrategy}
                columnsStageStyle={columnsStageStyle}
                stageRef={stageRef}
                viewportRef={viewportRef}
                isStackedColumnsLayout={isStackedColumnsLayout}
                hasHiddenColumns={hasHiddenColumns}
                startIndex={startIndex}
                maxStartIndex={maxStartIndex}
                visibleRangeStart={visibleRangeStart}
                visibleRangeEnd={visibleRangeEnd}
                totalColumns={totalColumns}
                getTasksForColumn={getTasksForColumn}
                onDragStart={onDragStartWrapped}
                onDragOver={handleDragOver}
                onDragEnd={handleDragEnd}
                onTaskClick={setDetailTask}
                onOpenTaskChat={handleOpenTaskChat}
                onNavigateToSubProject={handleNavigateToSubProject}
                onAddTask={setAddTaskColumnId}
                onDeleteColumn={handleDeleteColumn}
                onRenameColumn={handleUpdateColumn}
                onUpdateColumnColor={handleUpdateColumnColor}
                onOpenAddColumn={handleOpenAddColumn}
                onNextColumns={handleNext}
                onPrevColumns={handlePrev}
                highlightedTaskId={highlightedTaskId}
            />

            <div
                className={isTransitionComplete ? styles.filesSectionAnimate : styles.filesSectionPending}
            >
                <BoardFilesWidget
                    files={files}
                    onUpload={handleUploadFile}
                    onDelete={handleDeleteFile}
                    onDownload={handleDownloadFile}
                    loading={loading}
                />
            </div>

            <AddColumnModal
                open={isAddColumnOpen}
                onClose={() => setIsAddColumnOpen(false)}
                onCreate={handleCreateColumn}
            />

            <QuickAddTaskModal
                open={addTaskColumnId !== null}
                columnId={addTaskColumnId || ''}
                onClose={() => setAddTaskColumnId(null)}
                onCreate={handleCreateTask}
            />

            <TaskDetailModal
                task={detailTask}
                detailTaskLoading={detailTaskLoading}
                allTasks={tasks}
                projectUsers={projectUsers}
                projectUsersLoading={projectUsersLoading}
                open={detailTask !== null}
                onClose={() => setDetailTask(null)}
                onUpdate={handleUpdateTask}
                onDelete={handleDeleteTask}
                onSplitTask={handleSplitTask}
                onCreateSubProject={handleCreateSubProject}
                onNavigateToSubProject={handleNavigateToSubProject}
                projectId={projectId}
                boardId={boardId}
            />

            {!taskChatTask && shouldRenderFloatingChat && (
                <ChatPanel
                    chatType="kanban"
                    chatId={boardId}
                    projectId={projectId}
                    title="Чат доски"
                />
            )}

            {taskChatTask && shouldRenderFloatingChat && (
                <ChatPanel
                    chatType="task"
                    chatId={taskChatTask.id}
                    projectId={projectId}
                    title={`Чат: ${taskChatTask.title}`}
                    isOpen={true}
                    hideToggle
                    onClose={() => setTaskChatTask(null)}
                    onBack={() => setTaskChatTask(null)}
                />
            )}
        </div>
    );
}
