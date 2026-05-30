/**
 * @module ComponentsTaskfilespanel
 * @description Локальная панель файлов задачи с загрузкой, скачиванием и удалением.
 */

import type { ChangeEvent, KeyboardEvent } from 'react';
import { useCallback, useEffect, useRef, useState } from 'react';
import {
    Box,
    CircularProgress,
    Grid,
    IconButton,
    Typography,
} from '@mui/material';
import AttachFileIcon from '@mui/icons-material/AttachFile';
import CloudUploadIcon from '@mui/icons-material/CloudUpload';
import DeleteIcon from '@mui/icons-material/Delete';
import InsertDriveFileIcon from '@mui/icons-material/InsertDriveFile';
import { TaskFile } from '../types/board';
import { tasksApi } from '../../../api/tasks';
import { ModeratedImage, ModerationConfirmModal } from '../../../components/moderated-image';
import { useToast } from '../../../context/useToast';
import { useModeratedImageAccess } from '../../../hooks/useModeratedImageAccess';
import {
    PROJECT_ENTITY_FILE_CONSTRAINTS,
    validateSelectedFile,
} from '../../../utils/fileValidation';
import sharedStyles from './task-detail-shared.module.scss';
import styles from './task-files-panel.module.scss';

/** Пропсы панели файлов задачи. */
interface TaskFilesPanelProps {
    /** Идентификатор задачи. */
    taskId: string;
    /** Идентификатор проекта. */
    projectId: string;
    /** Идентификатор доски. */
    boardId: string;
}

/** Пропсы отдельной карточки файла задачи. */
interface TaskFileItemProps {
    /** Файл задачи, который нужно отрисовать. */
    file: TaskFile;
    /** Обработчик скачивания файла. */
    onDownload: (fileId: string) => void | Promise<void>;
    /** Обработчик удаления файла. */
    onDelete: (fileId: string) => void | Promise<void>;
}

/**
 * Возвращает безопасное отображаемое имя файла задачи.
 * @param file - Файл задачи
 * @returns Имя файла для интерфейса
 */
const getTaskFileName = (file: TaskFile): string => (
    file.file_url?.split('/').pop() || 'Файл'
);

/**
 * Проверяет, является ли файл задачи изображением.
 * @param file - Файл задачи
 * @returns `true`, если файл можно показать как изображение
 */
const isTaskImageFile = (file: TaskFile): boolean => file.file_type?.startsWith('image/') ?? false;

/**
 * Отрисовывает одну карточку файла задачи с учетом moderation-флагов.
 * @param props - Файл и обработчики действий
 * @returns JSX-элемент карточки файла задачи
 */
const TaskFileItem = ({ file, onDownload, onDelete }: TaskFileItemProps) => {
    const fileName = getTaskFileName(file);
    const imageFile = isTaskImageFile(file);
    const {
        canShowImage,
        confirmationOpen,
        requestAccess,
        closeConfirmation,
        confirmAccess,
    } = useModeratedImageAccess({
        id: file.id,
        needsBlur: file.needs_blur,
        moderationPending: file.moderation_pending,
    });

    const handleDownload = useCallback(() => {
        requestAccess(() => {
            void onDownload(file.id);
        });
    }, [file.id, onDownload, requestAccess]);

    const handleKeyDown = (event: KeyboardEvent<HTMLDivElement>) => {
        if (event.key !== 'Enter' && event.key !== ' ') {
            return;
        }

        event.preventDefault();
        handleDownload();
    };

    return (
        <Grid item xs={6}>
            <Box
                className={styles.item}
                role="button"
                tabIndex={0}
                onClick={handleDownload}
                onKeyDown={handleKeyDown}
            >
                <Box className={styles.preview}>
                    {imageFile ? (
                        <ModeratedImage
                            src={`/projects/boards/tasks/files/${file.id}`}
                            alt={fileName}
                            className={styles.previewImage}
                            imageClassName={styles.previewImage}
                            moderationPending={file.moderation_pending}
                            needsBlur={file.needs_blur}
                            revealed={canShowImage}
                            onRevealRequest={() => requestAccess()}
                        />
                    ) : (
                        <InsertDriveFileIcon className={styles.previewIcon} />
                    )}
                </Box>

                <Box className={styles.meta}>
                    <Typography variant="caption" className={styles.fileName}>
                        {fileName}
                    </Typography>
                    <Typography variant="caption" className={styles.fileDate}>
                        {file.uploaded_at ? new Date(file.uploaded_at).toLocaleDateString() : ''}
                    </Typography>
                </Box>

                <IconButton
                    className={styles.deleteButton}
                    size="small"
                    onClick={(event) => {
                        event.stopPropagation();
                        void onDelete(file.id);
                    }}
                >
                    <DeleteIcon className={styles.deleteIcon} />
                </IconButton>

                <ModerationConfirmModal
                    open={confirmationOpen}
                    onClose={closeConfirmation}
                    onConfirm={confirmAccess}
                />
            </Box>
        </Grid>
    );
};

/**
 * Отрисовывает список файлов задачи и дает управлять ими.
 * @param props - Идентификаторы сущностей, нужные для API-запросов
 * @returns JSX-элемент панели файлов задачи
 */
export function TaskFilesPanel({
    taskId,
    projectId,
    boardId,
}: TaskFilesPanelProps) {
    const [files, setFiles] = useState<TaskFile[]>([]);
    const [loading, setLoading] = useState(false);
    const [uploading, setUploading] = useState(false);
    const fileInputRef = useRef<HTMLInputElement>(null);
    const { addToast } = useToast();

    useEffect(() => {
        if (!taskId || !projectId || !boardId) return;

        setLoading(true);
        tasksApi.listTaskFiles(projectId, boardId, taskId)
            .then(data => setFiles(data || []))
            .catch(console.error)
            .finally(() => setLoading(false));
    }, [taskId, projectId, boardId]);

    const handleUpload = async (event: ChangeEvent<HTMLInputElement>) => {
        const file = event.target.files?.[0];
        if (!file) return;

        const validationError = await validateSelectedFile(
            file,
            PROJECT_ENTITY_FILE_CONSTRAINTS,
            { currentFilesCount: files.length },
        );

        if (validationError) {
            addToast(validationError, 'error');
            event.target.value = '';
            return;
        }

        setUploading(true);

        try {
            const newFile = await tasksApi.uploadTaskFile(projectId, boardId, taskId, file);
            setFiles(prev => [...prev, newFile]);
            addToast('Файл задачи загружен', 'success');
        } catch (error) {
            console.error('Ошибка загрузки файла задачи', error);
            addToast('Не удалось загрузить файл задачи', 'error');
        } finally {
            setUploading(false);

            if (fileInputRef.current) {
                fileInputRef.current.value = '';
            }
        }
    };

    const handleDelete = async (fileId: string) => {
        try {
            await tasksApi.deleteTaskFile(fileId);
            setFiles(prev => prev.filter(file => file.id !== fileId));
            addToast('Файл задачи удален', 'success');
        } catch (error) {
            console.error('Ошибка удаления файла задачи', error);
            addToast('Не удалось удалить файл задачи', 'error');
        }
    };

    const handleDownload = async (fileId: string) => {
        try {
            await tasksApi.downloadTaskFile(fileId);
        } catch (error) {
            console.error('Ошибка скачивания файла задачи', error);
            addToast('Не удалось скачать файл задачи', 'error');
        }
    };

    return (
        <Box>
            <Box className={styles.header}>
                <Box className={styles.headerMeta}>
                    <AttachFileIcon className={styles.headerIcon} />
                    <Typography variant="subtitle2" className={styles.title}>
                        Файлы задачи
                    </Typography>
                    <Box className={sharedStyles.countBadge}>
                        {files.length}
                    </Box>
                </Box>

                <IconButton
                    component="label"
                    size="small"
                    disabled={uploading}
                    className={styles.uploadButton}
                >
                    {uploading ? (
                        <CircularProgress size={18} className={styles.uploadSpinner} />
                    ) : (
                        <CloudUploadIcon className={styles.headerIcon} />
                    )}
                    <input
                        type="file"
                        accept={PROJECT_ENTITY_FILE_CONSTRAINTS.accept}
                        hidden
                        ref={fileInputRef}
                        onChange={handleUpload}
                    />
                </IconButton>
            </Box>

            <Typography variant="caption" className={styles.hint}>
                {PROJECT_ENTITY_FILE_CONSTRAINTS.hint}
            </Typography>

            {loading ? (
                <Box className={styles.loadingState}>
                    <CircularProgress size={20} className={styles.uploadSpinner} />
                </Box>
            ) : files.length === 0 ? (
                <Typography variant="body2" className={styles.emptyState}>
                    Нет файлов
                </Typography>
            ) : (
                <Grid container spacing={1}>
                    {files.map((file) => (
                        <TaskFileItem
                            key={file.id}
                            file={file}
                            onDownload={handleDownload}
                            onDelete={handleDelete}
                        />
                    ))}
                </Grid>
            )}
        </Box>
    );
}
