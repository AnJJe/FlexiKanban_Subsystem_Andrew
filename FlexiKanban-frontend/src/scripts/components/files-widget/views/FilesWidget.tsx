/**
 * @module components/files-widget/views/FilesWidget
 * @description Универсальный файловый виджет для страниц проекта и доски.
 * Обеспечивает единый адаптивный интерфейс списка файлов, загрузки и удаления.
 */
import React, { useCallback, useEffect, useMemo, useRef, useState } from 'react';
import { Box, CircularProgress, IconButton, Tooltip, Typography } from '@mui/material';
import CloudUploadRoundedIcon from '@mui/icons-material/CloudUploadRounded';
import DeleteRoundedIcon from '@mui/icons-material/DeleteRounded';
import DescriptionRoundedIcon from '@mui/icons-material/DescriptionRounded';
import ImageRoundedIcon from '@mui/icons-material/ImageRounded';
import InsertDriveFileRoundedIcon from '@mui/icons-material/InsertDriveFileRounded';
import PictureAsPdfRoundedIcon from '@mui/icons-material/PictureAsPdfRounded';
import { Button } from '../../button/views/button';
import { DeleteConfirmationModal } from '../../modals';
import { ModeratedImage, ModerationConfirmModal } from '../../moderated-image';
import { useToast } from '../../../context/useToast';
import { useModeratedImageAccess } from '../../../hooks/useModeratedImageAccess';
import {
    PROJECT_ENTITY_FILE_CONSTRAINTS,
    validateSelectedFile,
} from '../../../utils/fileValidation';
import styles from './files-widget.module.scss';

/** Общая структура файла для отображения в файловом виджете */
interface FilesWidgetFile {
    id: string;
    file_url: string;
    file_type?: string;
    mime_type?: string;
    uploaded_at?: string;
    created_at?: string;
    file_name?: string;
    size?: number;
    needs_blur?: boolean;
    moderation_pending?: boolean;
}

/** Пропсы универсального файлового виджета */
interface FilesWidgetProps {
    /** Заголовок секции */
    title: string;
    /** Массив файлов для отображения */
    files: FilesWidgetFile[];
    /** Показывать ли состояние загрузки */
    loading?: boolean;
    /** Обработчик загрузки файла */
    onUpload: (file: File) => void | Promise<void>;
    /** Обработчик удаления файла */
    onDelete: (fileId: string) => void | Promise<void>;
    /** Обработчик скачивания файла */
    onDownload: (fileId: string) => void | Promise<void>;
    /** Функция построения URL предпросмотра для изображений */
    previewSrcBuilder: (fileId: string) => string;
    /** Кастомный текст пустого состояния */
    emptyLabel?: string;
}

/**
 * Возвращает нормализованное отображаемое имя файла.
 * @param file - Файл из виджета
 * @returns Имя файла для UI
 */
const getFileName = (file: FilesWidgetFile): string => (
    file.file_name || file.file_url?.split('/').pop() || 'Файл'
);

/**
 * Возвращает MIME-тип файла из доступных полей.
 * @param file - Файл из виджета
 * @returns MIME-тип или пустую строку
 */
const getMimeType = (file: FilesWidgetFile): string => (
    file.mime_type || file.file_type || ''
);

/**
 * Определяет, является ли файл изображением.
 * @param file - Файл из виджета
 * @returns `true`, если файл нужно отрисовать как изображение
 */
const isImageFile = (file: FilesWidgetFile): boolean => getMimeType(file).startsWith('image/');

/**
 * Возвращает человекочитаемый тип файла для UI.
 * @param file - Файл из виджета
 * @returns Название категории файла
 */
const getFileKindLabel = (file: FilesWidgetFile): string => {
    const mimeType = getMimeType(file);

    if (mimeType.startsWith('image/')) {
        return 'Изображение';
    }

    if (mimeType.includes('pdf')) {
        return 'PDF-документ';
    }

    if (
        mimeType.includes('text') ||
        mimeType.includes('document') ||
        mimeType.includes('word') ||
        mimeType.includes('figma')
    ) {
        return 'Документ';
    }

    return 'Файл';
};

/**
 * Подбирает иконку по MIME-типу файла.
 * @param file - Файл из виджета
 * @returns Компонент иконки MUI
 */
const getFileIconComponent = (file: FilesWidgetFile): React.ElementType => {
    const mimeType = getMimeType(file);

    if (mimeType.startsWith('image/')) {
        return ImageRoundedIcon;
    }

    if (mimeType.includes('pdf')) {
        return PictureAsPdfRoundedIcon;
    }

    if (mimeType.includes('text') || mimeType.includes('document') || mimeType.includes('word')) {
        return DescriptionRoundedIcon;
    }

    return InsertDriveFileRoundedIcon;
};

/**
 * Возвращает короткое расширение файла для бейджа в предпросмотре.
 * @param file - Файл из виджета
 * @returns Короткая подпись расширения
 */
const getFileExtension = (file: FilesWidgetFile): string => {
    const fileName = getFileName(file);
    const nameExtension = fileName.includes('.') ? fileName.split('.').pop() : '';

    if (nameExtension) {
        return nameExtension.slice(0, 6).toUpperCase();
    }

    const mimeType = getMimeType(file);

    if (!mimeType.includes('/')) {
        return 'FILE';
    }

    return mimeType.split('/').pop()?.slice(0, 6).toUpperCase() || 'FILE';
};

/**
 * Форматирует размер файла в удобный вид.
 * @param size - Размер в байтах
 * @returns Форматированное значение размера или `null`
 */
const formatFileSize = (size?: number): string | null => {
    if (!size || size <= 0) {
        return null;
    }

    const units = ['Б', 'КБ', 'МБ', 'ГБ'];
    let value = size;
    let unitIndex = 0;

    while (value >= 1024 && unitIndex < units.length - 1) {
        value /= 1024;
        unitIndex += 1;
    }

    const formattedValue = value >= 10 || unitIndex === 0
        ? Math.round(value).toString()
        : value.toFixed(1);

    return `${formattedValue} ${units[unitIndex]}`;
};

/**
 * Форматирует дату создания или загрузки файла.
 * @param file - Файл из виджета
 * @returns Строковое представление даты
 */
const formatFileDate = (file: FilesWidgetFile): string => {
    const dateValue = file.created_at || file.uploaded_at;

    if (!dateValue) {
        return 'Дата неизвестна';
    }

    return new Date(dateValue).toLocaleDateString('ru-RU');
};

// ─── Мемоизированная карточка файла ─────────────────────────────────────────

/** Пропсы карточки файла */
interface FileCardProps {
    /** Файл для отображения */
    file: FilesWidgetFile;
    /** Обработчик скачивания */
    onDownload: (fileId: string) => void | Promise<void>;
    /** Обработчик запроса на удаление (открывает модалку подтверждения) */
    onRequestDelete: (file: FilesWidgetFile) => void;
    /** Функция построения URL предпросмотра */
    previewSrcBuilder: (fileId: string) => string;
}

/**
 * Мемоизированная карточка файла.
 * Перерисовывается только при изменении файла или callback-ов.
 */
const FileCard: React.FC<FileCardProps> = React.memo(({
    file,
    onDownload,
    onRequestDelete,
    previewSrcBuilder,
}) => {
    const fileName = getFileName(file);
    const FileIcon = getFileIconComponent(file);
    const fileSize = formatFileSize(file.size);
    const imageFile = isImageFile(file);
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

    // Разводим подсказки скачивания и удаления, чтобы они не конфликтовали при наведении на кнопку корзины
    const [isDownloadTooltipOpen, setIsDownloadTooltipOpen] = useState(false);
    const [isDeleteButtonActive, setIsDeleteButtonActive] = useState(false);

    // Lazy loading: загружаем превью только когда карточка попадает в область видимости
    const cardRef = useRef<HTMLDivElement>(null);
    const [isVisible, setIsVisible] = useState(false);

    useEffect(() => {
        if (!imageFile) return;

        const el = cardRef.current;
        if (!el) return;

        const observer = new IntersectionObserver(
            ([entry]) => {
                if (entry.isIntersecting) {
                    setIsVisible(true);
                    observer.disconnect();
                }
            },
            { rootMargin: '200px' }
        );

        observer.observe(el);
        return () => observer.disconnect();
    }, [imageFile]);

    const handleDownload = useCallback(() => {
        requestAccess(() => {
            void onDownload(file.id);
        });
    }, [file.id, onDownload, requestAccess]);

    const handleKeyDown = (event: React.KeyboardEvent<HTMLDivElement>) => {
        if (event.key !== 'Enter' && event.key !== ' ') return;
        event.preventDefault();
        handleDownload();
    };

    return (
        <Tooltip
            title={`Скачать ${fileName}`}
            disableInteractive
            open={isDownloadTooltipOpen && !isDeleteButtonActive}
            onOpen={() => setIsDownloadTooltipOpen(true)}
            onClose={() => setIsDownloadTooltipOpen(false)}
        >
            <div
                ref={cardRef}
                className={styles['file-card']}
                role="button"
                tabIndex={0}
                onClick={handleDownload}
                onKeyDown={handleKeyDown}
            >
                <div className={styles['file-card__header']}>
                    <div className={styles['file-card__identity']}>
                        <div className={styles['file-card__icon-shell']}>
                            <FileIcon fontSize="small" />
                        </div>

                        <div className={styles['file-card__text']}>
                            <Typography variant="subtitle1" className={styles['file-card__name']}>
                                {fileName}
                            </Typography>

                            <Typography variant="body2" className={styles['file-card__kind']}>
                                {getFileKindLabel(file)}
                            </Typography>
                        </div>
                    </div>

                    <Tooltip title="Удалить файл" disableInteractive>
                        <IconButton
                            size="small"
                            className={styles['file-card__delete-btn']}
                            aria-label={`Удалить ${fileName}`}
                            onMouseEnter={() => setIsDeleteButtonActive(true)}
                            onMouseLeave={() => setIsDeleteButtonActive(false)}
                            onFocus={() => setIsDeleteButtonActive(true)}
                            onBlur={() => setIsDeleteButtonActive(false)}
                            onClick={(event) => {
                                event.stopPropagation();
                                onRequestDelete(file);
                            }}
                        >
                            <DeleteRoundedIcon fontSize="small" />
                        </IconButton>
                    </Tooltip>
                </div>

                <div className={styles['file-card__preview']}>
                    <div className={styles['file-card__extension']}>
                        {getFileExtension(file)}
                    </div>

                    {imageFile && isVisible ? (
                        <ModeratedImage
                            src={previewSrcBuilder(file.id)}
                            alt={fileName}
                            className={styles['file-card__image']}
                            imageClassName={styles['file-card__image']}
                            maxSize={600}
                            moderationPending={file.moderation_pending}
                            needsBlur={file.needs_blur}
                            revealed={canShowImage}
                            onRevealRequest={() => requestAccess()}
                        />
                    ) : (
                        <FileIcon className={styles['file-card__preview-icon']} />
                    )}
                </div>

                <div className={styles['file-card__footer']}>
                    <div className={styles['file-card__meta-list']}>
                        <div className={styles['file-card__meta-chip']}>
                            {formatFileDate(file)}
                        </div>

                        {fileSize && (
                            <div className={styles['file-card__meta-chip']}>
                                {fileSize}
                            </div>
                        )}
                    </div>
                </div>

                <ModerationConfirmModal
                    open={confirmationOpen}
                    onClose={closeConfirmation}
                    onConfirm={confirmAccess}
                />
            </div>
        </Tooltip>
    );
});

FileCard.displayName = 'FileCard';

// ─── Основной виджет ────────────────────────────────────────────────────────

/**
 * Универсальный адаптивный файловый виджет.
 * Обёрнут в React.memo — перерисовывается только при изменении пропсов.
 * @param props - Пропсы секции файлов
 * @returns JSX-элемент секции с файлами
 */
export const FilesWidget: React.FC<FilesWidgetProps> = React.memo(({
    title,
    files,
    loading,
    onUpload,
    onDelete,
    onDownload,
    previewSrcBuilder,
    emptyLabel = 'Нет файлов',
}) => {
    const fileInputRef = React.useRef<HTMLInputElement>(null);
    const [uploading, setUploading] = useState(false);
    const { addToast } = useToast();

    /** Файл, для которого показывается модальное окно подтверждения удаления */
    const [deleteTarget, setDeleteTarget] = useState<FilesWidgetFile | null>(null);

    const filesCountLabel = useMemo(() => `${files?.length || 0}`, [files]);

    const handleFileChange = async (event: React.ChangeEvent<HTMLInputElement>) => {
        const file = event.target.files?.[0];

        if (!file) {
            return;
        }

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
            await onUpload(file);
        } finally {
            setUploading(false);

            if (fileInputRef.current) {
                fileInputRef.current.value = '';
            }
        }
    };

    const handleCloseDeleteModal = useCallback(() => setDeleteTarget(null), []);

    const handleConfirmDelete = useCallback(async () => {
        if (deleteTarget) {
            await onDelete(deleteTarget.id);
        }
    }, [deleteTarget, onDelete]);

    return (
        <Box component="section" className={styles['files-widget']}>
            <div className={styles['files-widget__header']}>
                <div className={styles['files-widget__title-block']}>
                    <div className={styles['files-widget__title-icon']}>
                        <InsertDriveFileRoundedIcon />
                    </div>

                    <Typography variant="h6" component="h2" className={styles['files-widget__title']}>
                        {title}
                    </Typography>
                </div>

                <div className={styles['files-widget__counter']}>
                    {filesCountLabel}
                </div>

                <div className={styles['files-widget__actions']}>
                    <Button
                        component="label"
                        variant="contained"
                        startIcon={<CloudUploadRoundedIcon />}
                        disabled={uploading || loading}
                        sx={{
                            minHeight: '44px',
                            px: 2.5,
                            borderRadius: '14px',
                            textTransform: 'none',
                            fontWeight: 700,
                            whiteSpace: 'nowrap',
                            color: 'var(--text-white)',
                        }}
                    >
                        Загрузить
                        <input
                            ref={fileInputRef}
                            type="file"
                            accept={PROJECT_ENTITY_FILE_CONSTRAINTS.accept}
                            hidden
                            onChange={handleFileChange}
                        />
                    </Button>
                </div>
            </div>

            <Typography
                variant="caption"
                className={styles['files-widget__hint']}
            >
                {PROJECT_ENTITY_FILE_CONSTRAINTS.hint}
            </Typography>

            <div className={styles['files-widget__body']}>
                {loading || uploading ? (
                    <div className={styles['files-widget__state']}>
                        <CircularProgress size={28} />
                        <Typography variant="body2" className={styles['files-widget__state-text']}>
                            {uploading ? 'Загружаем файл...' : 'Загружаем список файлов...'}
                        </Typography>
                    </div>
                ) : files.length === 0 ? (
                    <div className={styles['files-widget__state']}>
                        <div className={styles['files-widget__empty-icon']}>
                            <InsertDriveFileRoundedIcon />
                        </div>
                        <Typography variant="subtitle1" className={styles['files-widget__empty-title']}>
                            {emptyLabel}
                        </Typography>
                        <Typography variant="body2" className={styles['files-widget__state-text']}>
                            После загрузки файлы появятся здесь в компактной сетке.
                        </Typography>
                    </div>
                ) : (
                    <div className={styles['files-widget__grid']}>
                        {files.map((file) => (
                            <FileCard
                                key={file.id}
                                file={file}
                                onDownload={onDownload}
                                onRequestDelete={setDeleteTarget}
                                previewSrcBuilder={previewSrcBuilder}
                            />
                        ))}
                    </div>
                )}
            </div>

            {/* Модальное окно подтверждения удаления файла */}
            <DeleteConfirmationModal
                open={!!deleteTarget}
                onClose={handleCloseDeleteModal}
                onConfirm={handleConfirmDelete}
                itemName={deleteTarget ? getFileName(deleteTarget) : undefined}
            />
        </Box>
    );
});

FilesWidget.displayName = 'FilesWidget';
