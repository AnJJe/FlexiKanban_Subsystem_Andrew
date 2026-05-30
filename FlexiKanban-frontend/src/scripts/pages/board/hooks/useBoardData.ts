/**
 * @module UseBoardData
 * @description Локальный хук загрузки данных и realtime-синхронизации страницы доски.
 */

import { useCallback, useEffect, useRef, useState } from 'react';
import type { Dispatch, SetStateAction } from 'react';
import type { NavigateFunction } from 'react-router-dom';
import { boardsApi as globalBoardsApi } from '../../../api/boards';
import { tasksApi as globalTasksApi } from '../../../api/tasks';
import { listProjectUsers } from '../../../api/userChats';
import { useWebSocket } from '../../../hooks/useWebSocket';
import type { Board } from '../../../types/board';
import type { BoardFile } from '../../../types/boardFile';
import type { WSEvent } from '../../../types/wsEvents';
import type { UserChatParticipant } from '../../../types/userChat';
import type { ToastContextValue } from '../../../context/toast-context';
import { columnsApi } from '../api/columnsApi';
import { boardFilesApi } from '../api/boardFilesApi';
import type { KanbanColumn, KanbanTask } from '../types/board';
import { sortColumnsByPosition } from '../utils/boardDnd';
import { buildBoardDocumentTitle } from '../utils/board-presenter.utils';

/** Параметры локального data/realtime-хука страницы доски. */
export interface UseBoardDataParams {
    /** Идентификатор проекта текущей доски. */
    projectId?: string;
    /** Идентификатор текущей доски. */
    boardId?: string;
    /** Идентификатор текущего авторизованного пользователя. */
    userId?: string;
    /** Функция показа глобальных toast-уведомлений. */
    addToast: ToastContextValue['addToast'];
    /** Функция навигации роутера. */
    navigate: NavigateFunction;
    /** Закрывает detail-task, если удалили именно открытую задачу. */
    clearDetailTaskById: (taskId: string) => void;
}

/** Результат локального data/realtime-хука страницы доски. */
export interface UseBoardDataResult {
    /** Загруженная доска. */
    board: Board | null;
    /** Устанавливает следующее состояние доски. */
    setBoard: Dispatch<SetStateAction<Board | null>>;
    /** Загруженные колонки доски. */
    columns: KanbanColumn[];
    /** Устанавливает следующее состояние колонок. */
    setColumns: Dispatch<SetStateAction<KanbanColumn[]>>;
    /** Загруженные задачи доски. */
    tasks: KanbanTask[];
    /** Устанавливает следующее состояние задач. */
    setTasks: Dispatch<SetStateAction<KanbanTask[]>>;
    /** Загруженные файлы доски. */
    files: BoardFile[];
    /** Устанавливает следующее состояние файлов. */
    setFiles: Dispatch<SetStateAction<BoardFile[]>>;
    /** Список участников проекта текущей доски. */
    projectUsers: UserChatParticipant[];
    /** Флаг загрузки участников проекта. */
    projectUsersLoading: boolean;
    /** Глобальный флаг первоначальной загрузки экрана. */
    loading: boolean;
    /** Текст ошибки загрузки доски. */
    error: string | null;
    /** Полная перезагрузка всех данных страницы доски. */
    loadData: () => Promise<void>;
    /** Перезагрузка только метаданных доски. */
    reloadBoard: () => Promise<void>;
    /** Перезагрузка только колонок и задач. */
    reloadColumnsAndTasks: () => Promise<void>;
}

/**
 * Управляет загрузкой доски, realtime-событиями и справочными данными проекта.
 * @param params - Параметры маршрута доски, toast API и callback очистки detail-task
 * @returns Состояние данных доски, setters и методы перезагрузки
 */
export function useBoardData({
    projectId,
    boardId,
    userId,
    addToast,
    navigate,
    clearDetailTaskById,
}: UseBoardDataParams): UseBoardDataResult {
    const [board, setBoard] = useState<Board | null>(null);
    const [columns, setColumns] = useState<KanbanColumn[]>([]);
    const [tasks, setTasks] = useState<KanbanTask[]>([]);
    const [files, setFiles] = useState<BoardFile[]>([]);
    const [projectUsers, setProjectUsers] = useState<UserChatParticipant[]>([]);
    const [projectUsersLoading, setProjectUsersLoading] = useState(false);
    const [loading, setLoading] = useState(true);
    const [error, setError] = useState<string | null>(null);

    const boardRequestIdRef = useRef(0);
    const columnsTasksRequestIdRef = useRef(0);
    const filesRequestIdRef = useRef(0);
    const loadDataRequestIdRef = useRef(0);

    useEffect(() => () => {
        boardRequestIdRef.current += 1;
        columnsTasksRequestIdRef.current += 1;
        filesRequestIdRef.current += 1;
        loadDataRequestIdRef.current += 1;
    }, [projectId, boardId]);

    /**
     * Перезагружает колонки и задачи без глобального лоадера страницы.
     * @returns Promise завершения фонового обновления колонок и задач
     */
    const reloadColumnsAndTasks = useCallback(async () => {
        if (!projectId || !boardId) {
            return;
        }

        const requestId = columnsTasksRequestIdRef.current + 1;
        columnsTasksRequestIdRef.current = requestId;

        try {
            const [columnsData, tasksData] = await Promise.all([
                columnsApi.getColumns(projectId, boardId),
                globalTasksApi.searchTasks(projectId, boardId, {}),
            ]);

            if (columnsTasksRequestIdRef.current !== requestId) {
                return;
            }

            setColumns(sortColumnsByPosition(columnsData.columns || []));
            setTasks(tasksData.tasks || []);
        } catch (loadColumnsAndTasksError) {
            console.error('[WS:board] Ошибка перезагрузки колонок/задач', loadColumnsAndTasksError);
        }
    }, [projectId, boardId]);

    /**
     * Перезагружает только метаданные доски.
     * @returns Promise завершения фонового обновления доски
     */
    const reloadBoard = useCallback(async () => {
        if (!projectId || !boardId) {
            return;
        }

        const requestId = boardRequestIdRef.current + 1;
        boardRequestIdRef.current = requestId;

        try {
            const boardData = await globalBoardsApi.getBoard(projectId, boardId);

            if (boardRequestIdRef.current !== requestId) {
                return;
            }

            setBoard(boardData);
        } catch (loadBoardError) {
            console.error('[WS:board] Ошибка перезагрузки доски', loadBoardError);
        }
    }, [projectId, boardId]);

    /**
     * Обрабатывает realtime-события комнаты доски.
     * @param event - Событие WebSocket от сервера
     */
    const handleWSEvent = useCallback((event: WSEvent) => {
        switch (event.type) {
            case 'board.updated':
                void reloadBoard();
                break;

            case 'board.deleted':
                addToast('Доска была удалена другим участником', 'info');
                navigate(`/projects/${projectId}`);
                break;

            case 'column.created':
            case 'column.updated':
            case 'column.duplicated':
                void reloadColumnsAndTasks();
                break;

            case 'column.deleted':
                if (event.entity_id) {
                    setColumns((prev) => prev.filter((column) => column.id !== event.entity_id));
                    setTasks((prev) => prev.filter((task) => task.column_id !== event.entity_id));
                }
                break;

            case 'column.reordered': {
                const columnIds = event.data?.column_ids as string[] | undefined;
                if (columnIds && Array.isArray(columnIds)) {
                    setColumns((prev) => {
                        const columnsMap = new Map(prev.map((column) => [column.id, column]));
                        const reordered = columnIds
                            .map((columnId) => columnsMap.get(columnId))
                            .filter((column): column is KanbanColumn => column !== undefined);
                        const remaining = prev.filter((column) => !columnIds.includes(column.id));
                        return [...reordered, ...remaining];
                    });
                }
                break;
            }

            case 'task.created':
            case 'task.updated':
                void reloadColumnsAndTasks();
                break;

            case 'task.deleted':
                if (event.entity_id) {
                    setTasks((prev) => prev.filter((task) => task.id !== event.entity_id));
                    clearDetailTaskById(event.entity_id);
                }
                break;

            case 'task.moved': {
                const columnId = event.data?.column_id as string | undefined;
                const position = event.data?.position as number | undefined;
                if (event.entity_id && columnId !== undefined && position !== undefined) {
                    setTasks((prev) => prev.map((task) => (
                        task.id === event.entity_id
                            ? { ...task, column_id: columnId, position }
                            : task
                    )));
                }
                break;
            }

            case 'task.subproject.created': {
                const subProjectId = event.data?.subproject_id as string | undefined;
                if (event.entity_id && subProjectId) {
                    setTasks((prev) => prev.map((task) => (
                        task.id === event.entity_id
                            ? { ...task, sub_project_id: subProjectId }
                            : task
                    )));
                }
                break;
            }
        }
    }, [reloadBoard, reloadColumnsAndTasks, addToast, navigate, projectId, clearDetailTaskById]);

    useWebSocket({
        scope: 'board',
        projectId: projectId || '',
        boardId: boardId || '',
        userId,
        onEvent: handleWSEvent,
        disabled: !projectId || !boardId || loading,
    });

    /**
     * Полностью загружает данные страницы доски.
     * @returns Promise завершения первичной или принудительной загрузки экрана
     */
    const loadData = useCallback(async () => {
        if (!projectId || !boardId) {
            return;
        }

        const requestId = loadDataRequestIdRef.current + 1;
        loadDataRequestIdRef.current = requestId;

        setLoading(true);
        setError(null);

        try {
            const [boardData, columnsData, tasksData, filesData] = await Promise.all([
                globalBoardsApi.getBoard(projectId, boardId),
                columnsApi.getColumns(projectId, boardId),
                globalTasksApi.searchTasks(projectId, boardId, {}),
                boardFilesApi.getFiles(projectId, boardId),
            ]);

            if (loadDataRequestIdRef.current !== requestId) {
                return;
            }

            setBoard(boardData);
            setColumns(sortColumnsByPosition(columnsData.columns || []));
            setTasks(tasksData.tasks || []);
            setFiles(filesData || []);
            setError(null);
        } catch (loadBoardDataError) {
            if (loadDataRequestIdRef.current !== requestId) {
                return;
            }

            console.error('Ошибка загрузки данных доски', loadBoardDataError);
            setError('Ошибка загрузки данных доски');
        } finally {
            if (loadDataRequestIdRef.current === requestId) {
                setLoading(false);
            }
        }
    }, [projectId, boardId]);

    useEffect(() => {
        void loadData();
    }, [loadData]);

    useEffect(() => {
        document.title = buildBoardDocumentTitle(board?.title, boardId);
    }, [board?.title, boardId]);

    useEffect(() => {
        if (!projectId) {
            setProjectUsers([]);
            setProjectUsersLoading(false);
            return;
        }

        let ignore = false;

        // Загружаем участников проекта отдельно, чтобы сбой справочника не блокировал саму доску.
        setProjectUsers([]);
        setProjectUsersLoading(true);

        void listProjectUsers(projectId, '', 100)
            .then((users) => {
                if (ignore) {
                    return;
                }

                setProjectUsers(users);
            })
            .catch((loadProjectUsersError) => {
                if (ignore) {
                    return;
                }

                console.error('Ошибка загрузки участников проекта', loadProjectUsersError);
                setProjectUsers([]);
            })
            .finally(() => {
                if (!ignore) {
                    setProjectUsersLoading(false);
                }
            });

        return () => {
            ignore = true;
        };
    }, [projectId]);

    return {
        board,
        setBoard,
        columns,
        setColumns,
        tasks,
        setTasks,
        files,
        setFiles,
        projectUsers,
        projectUsersLoading,
        loading,
        error,
        loadData,
        reloadBoard,
        reloadColumnsAndTasks,
    };
}
