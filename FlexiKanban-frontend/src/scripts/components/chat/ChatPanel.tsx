/**
 * @module ChatPanel
 * @description Универсальная панель чата для kanban, project, task и user (DM) чатов.
 * Поддерживает отправку текста и вложений, просмотр изображений, редактирование,
 * группировку по дате и клик по аватару для перехода в личный чат.
 */
import React, { useState, useEffect, useRef, useCallback, useMemo } from 'react';
import { createPortal } from 'react-dom';
import { motion, AnimatePresence } from 'framer-motion';
import {
    CircularProgress,
    ClickAwayListener,
    Dialog,
    Fade,
    IconButton,
    InputAdornment,
    Paper,
    Popper,
    TextField,
    Tooltip,
} from '@mui/material';
import ChatBubbleOutlineIcon from '@mui/icons-material/ChatBubbleOutline';
import CloseIcon from '@mui/icons-material/Close';
import SendIcon from '@mui/icons-material/Send';
import EditIcon from '@mui/icons-material/Edit';
import CheckIcon from '@mui/icons-material/Check';
import ArrowBackIcon from '@mui/icons-material/ArrowBack';
import MailOutlineIcon from '@mui/icons-material/MailOutline';
import AddPhotoAlternateOutlinedIcon from '@mui/icons-material/AddPhotoAlternateOutlined';
import DownloadRoundedIcon from '@mui/icons-material/DownloadRounded';
import InsertDriveFileOutlinedIcon from '@mui/icons-material/InsertDriveFileOutlined';
import { SecureAvatar } from '../SecureAvatar';
import { ModeratedImage, ModerationConfirmModal } from '../moderated-image';
import { createChatApi } from '../../api/chatApi';
import { useWebSocketChat } from '../../hooks/useWebSocketChat';
import { useAuth } from '../../context/useAuth';
import { useToast } from '../../context/useToast';
import { useModeratedImageAccess } from '../../hooks/useModeratedImageAccess';
import type { ChatMessageAttachment, ChatMessageResponse, ChatType } from '../../types/chat';
import {
    buildAuthorizedChatAttachmentUrl,
    buildLocalFileKey,
    CHAT_ATTACHMENT_ACCEPT,
    CHAT_ATTACHMENT_MAX_FILES,
    CHAT_ATTACHMENT_MAX_TOTAL_BYTES,
    formatChatAttachmentSize,
    getChatAttachmentName,
    isChatAttachmentImage,
    mergeSelectedChatFiles,
} from '../../utils/chatAttachments';
import styles from './chat.module.scss';

/**
 * Интерфейс ChatPanelProps.
 */
export interface ChatPanelProps {
    /** Тип чата: kanban, project, task, user */
    chatType: ChatType;
    /** ID сущности (boardId / projectId / taskId / userId) */
    chatId: string;
    /** ID проекта (для получения токена) */
    projectId: string;
    /** Заголовок панели чата */
    title: string;
    /** Показывать кнопку «назад» для переключения контекста */
    onBack?: () => void;
    /** Внешнее управление открытием панели */
    isOpen?: boolean;
    /** Коллбек закрытия панели */
    onClose?: () => void;
    /** Скрыть toggle-кнопку */
    hideToggle?: boolean;
    /** Позиционирование: fixed или inline */
    position?: 'fixed' | 'inline';
    /** Скрыть заголовок панели */
    hideHeader?: boolean;
}

interface PendingAttachmentCardProps {
    file: File;
    onRemove: () => void;
}

/** Пропсы превью изображения, прикрепленного к сообщению чата. */
interface ChatImageAttachmentProps {
    /** Вложение сообщения чата. */
    attachment: ChatMessageAttachment;
    /** Подписанный URL изображения с chat-token. */
    attachmentUrl: string;
    /** Отображаемое имя вложения. */
    attachmentName: string;
    /** Является ли изображение единственным в сетке. */
    single: boolean;
    /** Открывает полноэкранный просмотр после подтверждения доступа. */
    onOpen: (attachment: ChatMessageAttachment) => void;
}

const getInitials = (name: string) =>
    name.split(/\s+/).map((word) => word[0]).filter(Boolean).slice(0, 2).join('').toUpperCase();

const getAvatarColor = (userId: string) => {
    const colors = ['#a855f7', '#6366f1', '#ec4899', '#14b8a6', '#f59e0b', '#3b82f6', '#ef4444', '#10b981'];
    let hash = 0;
    for (let index = 0; index < userId.length; index += 1) {
        hash = userId.charCodeAt(index) + ((hash << 5) - hash);
    }
    return colors[Math.abs(hash) % colors.length];
};

const formatTime = (dateStr?: string) => {
    if (!dateStr) return '';
    return new Date(dateStr).toLocaleTimeString('ru-RU', { hour: '2-digit', minute: '2-digit' });
};

const formatDateSeparator = (dateStr: string): string => {
    const date = new Date(dateStr);
    const now = new Date();
    const today = new Date(now.getFullYear(), now.getMonth(), now.getDate());
    const messageDay = new Date(date.getFullYear(), date.getMonth(), date.getDate());
    const diffDays = Math.round((today.getTime() - messageDay.getTime()) / (1000 * 60 * 60 * 24));
    if (diffDays === 0) return 'Сегодня';
    if (diffDays === 1) return 'Вчера';
    const options: Intl.DateTimeFormatOptions = date.getFullYear() === now.getFullYear()
        ? { day: 'numeric', month: 'long' }
        : { day: 'numeric', month: 'long', year: 'numeric' };
    return date.toLocaleDateString('ru-RU', options);
};

const getDateKey = (dateStr?: string): string => {
    if (!dateStr) return '';
    const date = new Date(dateStr);
    return `${date.getFullYear()}-${String(date.getMonth() + 1).padStart(2, '0')}-${String(date.getDate()).padStart(2, '0')}`;
};

const getUnixTimestamp = (dateStr?: string): number | null => {
    if (!dateStr) {
        return null;
    }

    const parsedDate = Date.parse(dateStr);
    return Number.isNaN(parsedDate) ? null : parsedDate;
};

const isMessageEdited = (message: ChatMessageResponse): boolean => {
    if (typeof message.is_edited === 'boolean') {
        return message.is_edited;
    }

    const createdAt = getUnixTimestamp(message.created_at);
    const editedAt = getUnixTimestamp(message.edited_at);

    if (createdAt !== null && editedAt !== null) {
        return editedAt > createdAt;
    }

    return Boolean(message.created_at && message.edited_at && message.created_at !== message.edited_at);
};

const getDisplayTime = (message: ChatMessageResponse): string | undefined =>
    message.created_at || message.edited_at;

const getReadableErrorMessage = (error: unknown, fallback: string): string => {
    if (typeof error === 'object' && error !== null) {
        const errorLike = error as { message?: string; response?: { data?: { error?: string } } };
        if (typeof errorLike.response?.data?.error === 'string' && errorLike.response.data.error.trim()) {
            return errorLike.response.data.error;
        }
        if (typeof errorLike.message === 'string' && errorLike.message.trim()) {
            return errorLike.message;
        }
    }
    return fallback;
};

const CHAT_OVERLAY_Z_INDEX = 12000;

const PendingAttachmentCard: React.FC<PendingAttachmentCardProps> = ({ file, onRemove }) => {
    const [previewUrl, setPreviewUrl] = useState('');
    const imageFile = isChatAttachmentImage(file);
    const fileName = getChatAttachmentName(file);

    useEffect(() => {
        if (!imageFile) {
            setPreviewUrl('');
            return;
        }
        const objectUrl = URL.createObjectURL(file);
        setPreviewUrl(objectUrl);
        return () => URL.revokeObjectURL(objectUrl);
    }, [file, imageFile]);

    return (
        <div className={`${styles['chat-selected-attachment']} ${!imageFile ? styles['chat-selected-attachment--file'] : ''}`}>
            {imageFile && previewUrl ? (
                <img src={previewUrl} alt={fileName} className={styles['chat-selected-attachment__image']} />
            ) : (
                <div className={styles['chat-selected-attachment__icon-shell']}>
                    <InsertDriveFileOutlinedIcon />
                </div>
            )}
            <div className={styles['chat-selected-attachment__meta']}>
                <span className={styles['chat-selected-attachment__name']}>{fileName}</span>
                <span className={styles['chat-selected-attachment__size']}>{formatChatAttachmentSize(file.size)}</span>
            </div>
            <Tooltip title="Убрать вложение">
                <IconButton
                    size="small"
                    type="button"
                    onClick={onRemove}
                    className={styles['chat-selected-attachment__remove']}
                    sx={{ color: '#fff', background: 'rgba(8, 15, 30, 0.55)', '&:hover': { background: 'rgba(8, 15, 30, 0.8)' } }}
                >
                    <CloseIcon sx={{ fontSize: 16 }} />
                </IconButton>
            </Tooltip>
        </div>
    );
};

/**
 * Отрисовывает изображение чата с защитой от открытия без подтверждения модерации.
 * @param props - Данные вложения и обработчик открытия preview
 * @returns JSX-разметка превью изображения
 */
const ChatImageAttachment: React.FC<ChatImageAttachmentProps> = ({
    attachment,
    attachmentUrl,
    attachmentName,
    single,
    onOpen,
}) => {
    const {
        canShowImage,
        confirmationOpen,
        requestAccess,
        closeConfirmation,
        confirmAccess,
    } = useModeratedImageAccess({
        id: attachment.id,
        needsBlur: attachment.needs_blur,
        moderationPending: attachment.moderation_pending,
    });
    const imageButtonClassName = [
        styles['chat-bubble__image-button'],
        single ? styles['chat-bubble__image-button--single'] : '',
    ].filter(Boolean).join(' ');

    const handleOpen = () => {
        requestAccess(() => onOpen(attachment));
    };

    return (
        <>
            <ModeratedImage
                as="button"
                src={attachmentUrl}
                alt={attachmentName}
                className={imageButtonClassName}
                imageClassName={styles['chat-bubble__image']}
                maxSize={900}
                needsBlur={attachment.needs_blur}
                moderationPending={attachment.moderation_pending}
                revealed={canShowImage}
                onClick={handleOpen}
                onRevealRequest={() => requestAccess()}
            />
            {/* Диалог подтверждения рендерится поверх панели чата (z-index: 9999) */}
            <ModerationConfirmModal
                open={confirmationOpen}
                onClose={closeConfirmation}
                onConfirm={confirmAccess}
                zIndex={CHAT_OVERLAY_Z_INDEX}
            />
        </>
    );
};

/**
 * Универсальная панель чата с сообщениями, вложениями и полноэкранным просмотром изображений.
 * @param props - Параметры текущего чата и внешнего управления панелью
 * @returns JSX-разметка панели чата
 */
export const ChatPanel: React.FC<ChatPanelProps> = ({
    chatType,
    chatId,
    projectId,
    title,
    onBack,
    isOpen: externalOpen,
    onClose,
    hideToggle = false,
    position = 'fixed',
    hideHeader = false,
}) => {
    const { user } = useAuth();
    const { addToast } = useToast();
    const currentUserId = user?.id ?? '';
    const chatApi = useMemo(() => createChatApi(chatType), [chatType]);
    const isControlled = externalOpen !== undefined;
    const [internalOpen, setInternalOpen] = useState(false);
    const isOpen = isControlled ? externalOpen : internalOpen;
    const [newMessage, setNewMessage] = useState('');
    const [pendingAttachments, setPendingAttachments] = useState<File[]>([]);
    const [sendingMessage, setSendingMessage] = useState(false);
    const [editingId, setEditingId] = useState<string | null>(null);
    const [editContent, setEditContent] = useState('');
    const [avatarAnchor, setAvatarAnchor] = useState<HTMLElement | null>(null);
    const [avatarUser, setAvatarUser] = useState<{ userId: string; displayName: string; avatarUrl?: string } | null>(null);
    const [mobileViewportHeight, setMobileViewportHeight] = useState<number | null>(null);
    /** Смещение visual viewport по Y относительно layout viewport. */
    const [mobileViewportOffsetTop, setMobileViewportOffsetTop] = useState(0);
    /** Смещение нижнего края visual viewport от layout viewport (≈ высота клавиатуры) */
    const [mobileKeyboardOffset, setMobileKeyboardOffset] = useState(0);
    const [isComposerFocused, setIsComposerFocused] = useState(false);
    const [previewAttachment, setPreviewAttachment] = useState<ChatMessageAttachment | null>(null);
    const [previewAttachmentSnapshot, setPreviewAttachmentSnapshot] = useState<ChatMessageAttachment | null>(null);
    const panelRef = useRef<HTMLDivElement>(null);
    const messagesContainerRef = useRef<HTMLDivElement>(null);
    const editInputRef = useRef<HTMLInputElement>(null);
    const fileInputRef = useRef<HTMLInputElement>(null);
    const viewportSyncTimeoutsRef = useRef<number[]>([]);
    const mobileCloseSyncTimeoutsRef = useRef<number[]>([]);
    const [hasBeenOpened, setHasBeenOpened] = useState(isOpen || false);

    const {
        messages,
        loading,
        sendMessage,
        editMessage,
        chatToken,
    } = useWebSocketChat({
        chatType,
        chatId,
        projectId,
        disabled: !hasBeenOpened,
    });

    const pendingAttachmentsTotalSize = useMemo(
        () => pendingAttachments.reduce((total, file) => total + file.size, 0),
        [pendingAttachments],
    );
    const canSendMessage = useMemo(
        () => Boolean(newMessage.trim()) || pendingAttachments.length > 0,
        [newMessage, pendingAttachments.length],
    );
    const activePreviewAttachment = previewAttachment ?? previewAttachmentSnapshot;
    const previewAttachmentUrl = useMemo(() => (
        activePreviewAttachment?.url ? buildAuthorizedChatAttachmentUrl(activePreviewAttachment.url, chatToken) : ''
    ), [activePreviewAttachment, chatToken]);
    const handleClosePreview = useCallback(() => {
        setPreviewAttachment(null);
    }, []);

    useEffect(() => {
        if (isOpen) setHasBeenOpened(true);
    }, [isOpen]);

    useEffect(() => {
        if (!isOpen) {
            setIsComposerFocused(false);
        }
    }, [isOpen]);

    useEffect(() => {
        setNewMessage('');
        setPendingAttachments([]);
        setEditingId(null);
        setEditContent('');
        setPreviewAttachment(null);
        setPreviewAttachmentSnapshot(null);
        if (fileInputRef.current) fileInputRef.current.value = '';
    }, [chatId, chatType]);

    useEffect(() => {
        if (previewAttachment) {
            setPreviewAttachmentSnapshot(previewAttachment);
        }
    }, [previewAttachment]);

    useEffect(() => {
        if (!previewAttachment) {
            return;
        }

        // Сохраняем привычное поведение диалога: закрываем просмотрщик по клавише Escape.
        const handlePreviewKeyDown = (event: KeyboardEvent) => {
            if (event.key === 'Escape') {
                handleClosePreview();
            }
        };

        window.addEventListener('keydown', handlePreviewKeyDown);

        return () => {
            window.removeEventListener('keydown', handlePreviewKeyDown);
        };
    }, [handleClosePreview, previewAttachment]);

    const updateViewportMetrics = useCallback(() => {
        if (position !== 'fixed') {
            return;
        }

        const vp = window.visualViewport;
        const vpHeight = Math.round(vp?.height ?? window.innerHeight);
        const vpOffsetTop = Math.round(vp?.offsetTop ?? 0);
        // Расстояние от нижнего края visual viewport до нижнего края layout viewport.
        // Ненулевое значение = клавиатура открыта (или другой UI сдвинул viewport).
        const rawKeyboardOffset = Math.round(window.innerHeight - vpOffsetTop - vpHeight);
        const keyboardOffset = rawKeyboardOffset > 50 ? rawKeyboardOffset : 0;

        setMobileViewportHeight((prev) => (prev === vpHeight ? prev : vpHeight));
        setMobileViewportOffsetTop((prev) => (prev === vpOffsetTop ? prev : vpOffsetTop));
        setMobileKeyboardOffset((prev) => (prev === keyboardOffset ? prev : keyboardOffset));
    }, [position]);

    const clearViewportSyncTimeouts = useCallback(() => {
        viewportSyncTimeoutsRef.current.forEach((timeoutId) => {
            window.clearTimeout(timeoutId);
        });
        viewportSyncTimeoutsRef.current = [];
    }, []);

    const clearMobileCloseSyncTimeouts = useCallback(() => {
        mobileCloseSyncTimeoutsRef.current.forEach((timeoutId) => {
            window.clearTimeout(timeoutId);
        });
        mobileCloseSyncTimeoutsRef.current = [];
    }, []);

    const scheduleViewportMetricsSync = useCallback(() => {
        clearViewportSyncTimeouts();
        updateViewportMetrics();

        // Safari с нижним тулбаром обновляет visualViewport с задержкой во время
        // анимации клавиатуры, поэтому несколько раз перепроверяем метрики.
        [80, 180, 320, 480].forEach((delay) => {
            const timeoutId = window.setTimeout(() => {
                updateViewportMetrics();
            }, delay);

            viewportSyncTimeoutsRef.current.push(timeoutId);
        });
    }, [clearViewportSyncTimeouts, updateViewportMetrics]);

    useEffect(() => {
        if (position !== 'fixed') {
            setMobileViewportHeight(null);
            setMobileViewportOffsetTop(0);
            setMobileKeyboardOffset(0);
            return;
        }

        const viewport = window.visualViewport;
        scheduleViewportMetricsSync();
        viewport?.addEventListener('resize', updateViewportMetrics);
        viewport?.addEventListener('scroll', updateViewportMetrics);
        window.addEventListener('resize', updateViewportMetrics);
        window.addEventListener('orientationchange', updateViewportMetrics);

        return () => {
            clearViewportSyncTimeouts();
            viewport?.removeEventListener('resize', updateViewportMetrics);
            viewport?.removeEventListener('scroll', updateViewportMetrics);
            window.removeEventListener('resize', updateViewportMetrics);
            window.removeEventListener('orientationchange', updateViewportMetrics);
        };
    }, [clearViewportSyncTimeouts, position, scheduleViewportMetricsSync, updateViewportMetrics]);

    useEffect(() => clearViewportSyncTimeouts, [clearViewportSyncTimeouts]);
    useEffect(() => clearMobileCloseSyncTimeouts, [clearMobileCloseSyncTimeouts]);

    useEffect(() => {
        if (position !== 'fixed' || !isOpen || window.innerWidth > 767) {
            return;
        }

        scheduleViewportMetricsSync();
    }, [isOpen, position, scheduleViewportMetricsSync]);

    useEffect(() => {
        if (position !== 'fixed' || !isOpen || window.innerWidth > 767) {
            return;
        }

        const handleTouchMove = (event: TouchEvent) => {
            const eventTarget = event.target;
            if (!(eventTarget instanceof Node)) {
                return;
            }

            // Во время мобильного чата блокируем жесты только вне панели.
            // Так фон не прокручивается пальцем, но html/body не уходят в scroll-lock,
            // который Safari 26 любит кэшировать в непрозрачный toolbar tint.
            if (!panelRef.current?.contains(eventTarget)) {
                event.preventDefault();
            }
        };

        document.addEventListener('touchmove', handleTouchMove, { passive: false });

        return () => {
            document.removeEventListener('touchmove', handleTouchMove);
        };
    }, [isOpen, position]);

    const scrollToBottom = useCallback((behavior: ScrollBehavior = 'smooth') => {
        const messagesContainer = messagesContainerRef.current;
        if (!messagesContainer) {
            return;
        }

        messagesContainer.scrollTo({
            top: messagesContainer.scrollHeight,
            behavior,
        });
    }, []);

    useEffect(() => {
        scrollToBottom();
    }, [messages, scrollToBottom]);

    useEffect(() => {
        if (!isOpen || !isComposerFocused) {
            return;
        }

        scheduleViewportMetricsSync();
        const timeoutId = window.setTimeout(() => {
            scrollToBottom('auto');
        }, 120);

        return () => {
            window.clearTimeout(timeoutId);
        };
    }, [isComposerFocused, isOpen, scheduleViewportMetricsSync, scrollToBottom]);

    useEffect(() => {
        if (editingId && editInputRef.current) {
            editInputRef.current.focus();
        }
    }, [editingId]);

    const handleOpenAttachmentPicker = () => {
        fileInputRef.current?.click();
    };

    const handleAttachmentSelection = (event: React.ChangeEvent<HTMLInputElement>) => {
        const selectedFiles = Array.from(event.target.files ?? []);
        if (selectedFiles.length === 0) return;

        const result = mergeSelectedChatFiles(pendingAttachments, selectedFiles);
        if (result.error) {
            addToast(result.error, 'error');
        } else {
            setPendingAttachments(result.files);
        }
        if (fileInputRef.current) fileInputRef.current.value = '';
    };

    const handleRemovePendingAttachment = (fileKey: string) => {
        setPendingAttachments((prevFiles) => prevFiles.filter((file) => buildLocalFileKey(file) !== fileKey));
    };

    const handleComposerFocus = () => {
        setIsComposerFocused(true);
    };

    const handleComposerBlur = () => {
        setIsComposerFocused(false);
    };

    /**
     * Сохраняет фокус в поле ввода при тапе по action-кнопкам.
     * На iOS Safari это не даёт первому тапу просто закрыть клавиатуру вместо выполнения действия.
     * @param event - Pointer-событие на кнопке действия
     */
    const handleComposerActionPointerDown = (event: React.PointerEvent<HTMLButtonElement>) => {
        event.preventDefault();
    };

    /**
     * Блокирует стандартный mousedown на action-кнопках, чтобы iOS не съедал тап в blur input.
     * @param event - Mouse-событие на кнопке действия
     */
    const handleComposerActionMouseDown = (event: React.MouseEvent<HTMLButtonElement>) => {
        event.preventDefault();
    };

    /**
     * Блокирует стандартный touchstart на action-кнопках ради стабильного тапа в Safari iOS.
     * @param event - Touch-событие на кнопке действия
     */
    const handleComposerActionTouchStart = (event: React.TouchEvent<HTMLButtonElement>) => {
        event.preventDefault();
    };

    /**
     * Явно снимает фокус с поля ввода перед закрытием панели, чтобы не было промежуточного
     * состояния «чат с клавиатурой закрылся, обычный чат остался».
     */
    const dismissComposer = () => {
        const activeElement = document.activeElement;
        if (activeElement instanceof HTMLElement && panelRef.current?.contains(activeElement)) {
            activeElement.blur();
        }
        setIsComposerFocused(false);
    };

    /**
     * Принудительно обновляет фоновой контекст страницы для Safari iOS.
     * Это помогает сбросить залипший tint тулбара после удаления fixed-слоёв чата.
     */
    const forceSafariToolbarResample = useCallback(() => {
        if (position !== 'fixed' || window.innerWidth > 767) {
            return;
        }

        const { body, documentElement } = document;
        const computedBodyStyles = window.getComputedStyle(body);
        const computedHtmlStyles = window.getComputedStyle(documentElement);
        const bodyHasExplicitBackground = computedBodyStyles.backgroundImage !== 'none'
            || computedBodyStyles.backgroundColor !== 'rgba(0, 0, 0, 0)';
        const nextBackgroundStyles = bodyHasExplicitBackground ? computedBodyStyles : computedHtmlStyles;
        const previousBodyStyles = {
            backgroundColor: body.style.backgroundColor,
            backgroundImage: body.style.backgroundImage,
            backgroundPosition: body.style.backgroundPosition,
            backgroundRepeat: body.style.backgroundRepeat,
            backgroundSize: body.style.backgroundSize,
        };
        const previousHtmlStyles = {
            backgroundColor: documentElement.style.backgroundColor,
            backgroundImage: documentElement.style.backgroundImage,
            backgroundPosition: documentElement.style.backgroundPosition,
            backgroundRepeat: documentElement.style.backgroundRepeat,
            backgroundSize: documentElement.style.backgroundSize,
        };
        let restoreFrameId = 0;
        let cleanupFrameId = 0;

        // Safari корректнее пересэмпливает тулбар, когда видит не только цвет,
        // но и реальный theme-aware фон страницы с тем же градиентом.
        body.style.backgroundColor = nextBackgroundStyles.backgroundColor;
        body.style.backgroundImage = nextBackgroundStyles.backgroundImage;
        body.style.backgroundPosition = nextBackgroundStyles.backgroundPosition;
        body.style.backgroundRepeat = nextBackgroundStyles.backgroundRepeat;
        body.style.backgroundSize = nextBackgroundStyles.backgroundSize;
        documentElement.style.backgroundColor = nextBackgroundStyles.backgroundColor;
        documentElement.style.backgroundImage = nextBackgroundStyles.backgroundImage;
        documentElement.style.backgroundPosition = nextBackgroundStyles.backgroundPosition;
        documentElement.style.backgroundRepeat = nextBackgroundStyles.backgroundRepeat;
        documentElement.style.backgroundSize = nextBackgroundStyles.backgroundSize;

        restoreFrameId = window.requestAnimationFrame(() => {
            cleanupFrameId = window.requestAnimationFrame(() => {
                body.style.backgroundColor = previousBodyStyles.backgroundColor;
                body.style.backgroundImage = previousBodyStyles.backgroundImage;
                body.style.backgroundPosition = previousBodyStyles.backgroundPosition;
                body.style.backgroundRepeat = previousBodyStyles.backgroundRepeat;
                body.style.backgroundSize = previousBodyStyles.backgroundSize;
                documentElement.style.backgroundColor = previousHtmlStyles.backgroundColor;
                documentElement.style.backgroundImage = previousHtmlStyles.backgroundImage;
                documentElement.style.backgroundPosition = previousHtmlStyles.backgroundPosition;
                documentElement.style.backgroundRepeat = previousHtmlStyles.backgroundRepeat;
                documentElement.style.backgroundSize = previousHtmlStyles.backgroundSize;
            });
        });

        return () => {
            window.cancelAnimationFrame(restoreFrameId);
            window.cancelAnimationFrame(cleanupFrameId);
            body.style.backgroundColor = previousBodyStyles.backgroundColor;
            body.style.backgroundImage = previousBodyStyles.backgroundImage;
            body.style.backgroundPosition = previousBodyStyles.backgroundPosition;
            body.style.backgroundRepeat = previousBodyStyles.backgroundRepeat;
            body.style.backgroundSize = previousBodyStyles.backgroundSize;
            documentElement.style.backgroundColor = previousHtmlStyles.backgroundColor;
            documentElement.style.backgroundImage = previousHtmlStyles.backgroundImage;
            documentElement.style.backgroundPosition = previousHtmlStyles.backgroundPosition;
            documentElement.style.backgroundRepeat = previousHtmlStyles.backgroundRepeat;
            documentElement.style.backgroundSize = previousHtmlStyles.backgroundSize;
        };
    }, [position]);

    /**
     * После закрытия чата несколько раз обновляет фоновой контекст страницы.
     * Это нужно, потому что Safari завершает exit-анимации fixed-слоёв не мгновенно.
     */
    const scheduleMobileCloseSettling = useCallback(() => {
        if (position !== 'fixed' || window.innerWidth > 767) {
            return;
        }

        clearMobileCloseSyncTimeouts();

        [0, 180, 420, 720].forEach((delay) => {
            const timeoutId = window.setTimeout(() => {
                updateViewportMetrics();
                forceSafariToolbarResample();
            }, delay);

            mobileCloseSyncTimeoutsRef.current.push(timeoutId);
        });
    }, [clearMobileCloseSyncTimeouts, forceSafariToolbarResample, position, updateViewportMetrics]);

    const handleSend = async () => {
        if (!canSendMessage || sendingMessage) return;

        setSendingMessage(true);
        try {
            await sendMessage(newMessage, pendingAttachments);
            setNewMessage('');
            setPendingAttachments([]);
            if (fileInputRef.current) fileInputRef.current.value = '';
        } catch (sendError) {
            console.error('Не удалось отправить сообщение', sendError);
            addToast(getReadableErrorMessage(sendError, 'Не удалось отправить сообщение.'), 'error');
        } finally {
            setSendingMessage(false);
        }
    };

    const handleKeyDown = (event: React.KeyboardEvent) => {
        if (event.key === 'Enter' && !event.shiftKey) {
            event.preventDefault();
            void handleSend();
        }
    };

    const startEdit = (message: ChatMessageResponse) => {
        setEditingId(message.id);
        setEditContent(message.content ?? '');
    };

    const cancelEdit = () => {
        setEditingId(null);
        setEditContent('');
    };

    const confirmEdit = async (messageId: string) => {
        if (!editContent.trim()) return;

        try {
            await editMessage(messageId, editContent.trim());
        } catch (editError) {
            console.error('Не удалось отредактировать сообщение', editError);
            addToast(getReadableErrorMessage(editError, 'Не удалось отредактировать сообщение.'), 'error');
        } finally {
            cancelEdit();
        }
    };

    const handleEditKeyDown = (event: React.KeyboardEvent, messageId: string) => {
        if (event.key === 'Enter' && !event.shiftKey) {
            event.preventDefault();
            void confirmEdit(messageId);
        }
        if (event.key === 'Escape') {
            cancelEdit();
        }
    };

    const isSameSenderAsPrev = (index: number) => {
        if (index === 0) return false;
        return messages[index - 1].sender?.user_id === messages[index].sender?.user_id;
    };

    const handleToggle = () => {
        if (isOpen) {
            handleClose();
            return;
        }

        if (isControlled) {
            return;
        }

        clearMobileCloseSyncTimeouts();
        setInternalOpen((prevOpen) => !prevOpen);
    };

    const handleClose = () => {
        dismissComposer();

        if (isMobileFixedPanel) {
            scheduleMobileCloseSettling();
        }

        if (isControlled) {
            onClose?.();
            return;
        }
        setInternalOpen(false);
    };

    const handleAvatarMenuClose = useCallback(() => {
        setAvatarAnchor(null);
    }, []);

    useEffect(() => {
        if (!avatarAnchor) return;

        const closeOnScroll = () => {
            handleAvatarMenuClose();
        };

        window.addEventListener('scroll', closeOnScroll, true);
        window.addEventListener('wheel', closeOnScroll, { passive: true, capture: true });
        window.addEventListener('touchmove', closeOnScroll, { passive: true, capture: true });

        return () => {
            window.removeEventListener('scroll', closeOnScroll, true);
            window.removeEventListener('wheel', closeOnScroll, true);
            window.removeEventListener('touchmove', closeOnScroll, true);
        };
    }, [avatarAnchor, handleAvatarMenuClose]);

    const handleStartDM = () => {
        if (!avatarUser) return;
        handleAvatarMenuClose();
        window.dispatchEvent(new CustomEvent('dm:open', { detail: avatarUser }));
    };

    const handleAvatarClick = (
        event: React.MouseEvent<HTMLElement>,
        userId: string,
        displayName: string,
        avatarUrl?: string,
    ) => {
        if (userId === currentUserId || chatType === 'user') return;
        setAvatarAnchor(event.currentTarget);
        setAvatarUser({ userId, displayName, avatarUrl });
    };

    const handleDownloadAttachment = useCallback(async (attachment: ChatMessageAttachment) => {
        try {
            await chatApi.downloadAttachment(attachment, chatToken);
        } catch (downloadError) {
            console.error('Не удалось скачать вложение', downloadError);
            addToast(getReadableErrorMessage(downloadError, 'Не удалось скачать вложение.'), 'error');
        }
    }, [addToast, chatApi, chatToken]);

    const renderMessageAttachments = (attachments?: ChatMessageAttachment[]) => {
        if (!attachments || attachments.length === 0) return null;

        const imageAttachments = attachments.filter((attachment) => isChatAttachmentImage(attachment));
        const fileAttachments = attachments.filter((attachment) => !isChatAttachmentImage(attachment));

        return (
            <div className={styles['chat-bubble__attachments']}>
                {imageAttachments.length > 0 && (
                    <div className={`${styles['chat-bubble__image-grid']} ${imageAttachments.length === 1 ? styles['chat-bubble__image-grid--single'] : ''}`}>
                        {imageAttachments.map((attachment) => {
                            const attachmentName = getChatAttachmentName(attachment);
                            const attachmentUrl = attachment.url
                                ? buildAuthorizedChatAttachmentUrl(attachment.url, chatToken)
                                : '';

                            return (
                                <ChatImageAttachment
                                    key={attachment.id}
                                    attachment={attachment}
                                    attachmentUrl={attachmentUrl}
                                    attachmentName={attachmentName}
                                    single={imageAttachments.length === 1}
                                    onOpen={setPreviewAttachment}
                                />
                            );
                        })}
                    </div>
                )}
                {fileAttachments.length > 0 && (
                    <div className={styles['chat-bubble__file-list']}>
                        {fileAttachments.map((attachment) => (
                            <button
                                key={attachment.id}
                                type="button"
                                className={styles['chat-attachment-card']}
                                onClick={() => void handleDownloadAttachment(attachment)}
                            >
                                <span className={styles['chat-attachment-card__icon']}>
                                    <InsertDriveFileOutlinedIcon sx={{ fontSize: 18 }} />
                                </span>
                                <span className={styles['chat-attachment-card__meta']}>
                                    <span className={styles['chat-attachment-card__name']}>{getChatAttachmentName(attachment)}</span>
                                    <span className={styles['chat-attachment-card__size']}>{formatChatAttachmentSize(attachment.size_bytes)}</span>
                                </span>
                                <DownloadRoundedIcon sx={{ fontSize: 18 }} />
                            </button>
                        ))}
                    </div>
                )}
            </div>
        );
    };

    const isInline = position === 'inline';
    const isMobileFixedPanel = !isInline && position === 'fixed' && window.innerWidth <= 767;
    const isMobileOpenPanel = isMobileFixedPanel && isOpen;
    const isKeyboardOpen = mobileKeyboardOffset > 0 || (isOpen && isMobileFixedPanel && isComposerFocused);
    const shouldRenderMobileLauncher = isMobileFixedPanel && !isOpen && !hideToggle;
    const mobileOpenViewportHeightCss = `calc(${mobileViewportHeight ?? 0}px - var(--chat-panel-top-offset) - var(--chat-panel-bottom-offset))`;
    const containerMotionProps = isInline
        ? {
            initial: { opacity: 0 },
            animate: { opacity: 1 },
            exit: { opacity: 0 },
            transition: { duration: 0.3 },
        }
        : isMobileFixedPanel
            ? {
                initial: { opacity: 0 },
                animate: { opacity: 1 },
                exit: { opacity: 0 },
                transition: { duration: 0.12 },
            }
            : {
                initial: { opacity: 0, y: 20, scale: 0.95 },
                animate: { opacity: 1, y: 0, scale: 1 },
                exit: { opacity: 0, y: 20, scale: 0.95 },
                transition: { duration: 0.3 },
            };
    const panelClassName = [
        styles['chat-panel'],
        isInline ? styles['chat-panel--inline'] : '',
        isMobileOpenPanel ? styles['chat-panel--mobile-open'] : '',
        hideToggle ? styles['chat-panel--without-toggle'] : '',
        isKeyboardOpen ? styles['chat-panel--keyboard-open'] : '',
    ].filter(Boolean).join(' ');
    const panelStyle = (!isInline && mobileViewportHeight !== null
        ? {
            '--chat-panel-viewport-height': isMobileOpenPanel
                ? mobileOpenViewportHeightCss
                : `${mobileViewportHeight}px`,
            '--chat-panel-toggle-space': isMobileFixedPanel ? '0px' : undefined,
            // Когда клавиатура открыта — используем всё доступное пространство,
            // без ограничения 70% (экран и так сильно сжат).
            '--chat-panel-compact-height-limit': isKeyboardOpen
                ? `${mobileViewportHeight}px`
                : `${Math.round(mobileViewportHeight * 0.7)}px`,
            ...(isMobileOpenPanel
                ? {
                    // Сам fixed-корень не должен касаться системных кромок экрана,
                    // иначе Safari iOS 26 подхватывает его как источник tint-а тулбара.
                    top: `calc(${mobileViewportOffsetTop}px + var(--chat-panel-top-offset))`,
                    height: mobileOpenViewportHeightCss,
                    bottom: 'auto',
                }
                : {}),
        }
        : undefined) as React.CSSProperties | undefined;

    const shouldShowDateSeparator = (index: number): boolean => {
        if (index === 0) return true;
        const previousDate = getDateKey(getDisplayTime(messages[index - 1]));
        const currentDate = getDateKey(getDisplayTime(messages[index]));
        return previousDate !== currentDate;
    };

    const panel = (
        <div className={panelClassName} style={panelStyle}>
            {isMobileFixedPanel && isOpen && (
                <div
                    className={styles['chat-panel__mobile-backdrop']}
                    aria-hidden="true"
                />
            )}
            <AnimatePresence>
                {isOpen && (
                    <motion.div
                        ref={panelRef}
                        className={styles['chat-panel__container']}
                        style={isInline ? { flex: 1, display: 'flex', flexDirection: 'column' } : undefined}
                        initial={containerMotionProps.initial}
                        animate={containerMotionProps.animate}
                        exit={containerMotionProps.exit}
                        transition={containerMotionProps.transition}
                    >
                        {!hideHeader && (
                            <div className={styles['chat-panel__header']}>
                                <div className={styles['chat-panel__header-title']}>
                                    {onBack && (
                                        <Tooltip title="Назад">
                                            <IconButton
                                                size="small"
                                                onPointerDown={handleComposerActionPointerDown}
                                                onMouseDown={handleComposerActionMouseDown}
                                                onTouchStart={handleComposerActionTouchStart}
                                                onClick={onBack}
                                                sx={{ color: 'var(--text-color-2)', '&:hover': { color: 'var(--accent-color)' }, mr: 0.5 }}
                                            >
                                                <ArrowBackIcon sx={{ fontSize: 18 }} />
                                            </IconButton>
                                        </Tooltip>
                                    )}
                                    <ChatBubbleOutlineIcon sx={{ fontSize: 20 }} />
                                    <span>{title}</span>
                                </div>
                                <IconButton
                                    size="small"
                                    onPointerDown={handleComposerActionPointerDown}
                                    onMouseDown={handleComposerActionMouseDown}
                                    onTouchStart={handleComposerActionTouchStart}
                                    onClick={handleClose}
                                    sx={{ color: 'var(--text-color-2)', '&:hover': { color: 'var(--text-color)' } }}
                                >
                                    <CloseIcon fontSize="small" />
                                </IconButton>
                            </div>
                        )}

                        <div
                            ref={messagesContainerRef}
                            className={styles['chat-panel__messages']}
                        >
                            {loading ? (
                                <div className={styles['chat-panel__loading']}>Загрузка...</div>
                            ) : messages.length === 0 ? (
                                <div className={styles['chat-panel__empty']}>
                                    <ChatBubbleOutlineIcon sx={{ fontSize: 36, opacity: 0.3 }} />
                                    <span>Нет сообщений</span>
                                </div>
                            ) : (
                                messages.map((message, index) => {
                                    const senderId = message.sender?.user_id ?? '';
                                    const senderName = message.sender?.display_name ?? 'Аноним';
                                    const rawAvatar = message.sender?.avatar_url;
                                    const isOwn = senderId === currentUserId;
                                    const grouped = isSameSenderAsPrev(index) && !shouldShowDateSeparator(index);
                                    const isEditing = editingId === message.id;
                                    const hasAttachments = Boolean(message.attachments?.length);
                                    const hasContent = Boolean(message.content?.trim());

                                    return (
                                        <React.Fragment key={message.id}>
                                            {shouldShowDateSeparator(index) && (
                                                <div className={styles['chat-date-separator']}>
                                                    <span>{formatDateSeparator(getDisplayTime(message) || '')}</span>
                                                </div>
                                            )}
                                            <div className={`${styles['chat-bubble']} ${isOwn ? styles['chat-bubble--own'] : styles['chat-bubble--other']}`}>
                                                {!isOwn && (
                                                    <div className={styles['chat-bubble__avatar-col']}>
                                                        {!grouped ? (
                                                            <span
                                                                onClick={(event) => handleAvatarClick(event, senderId, senderName, rawAvatar)}
                                                                style={{ cursor: chatType !== 'user' ? 'pointer' : 'default' }}
                                                            >
                                                                <SecureAvatar
                                                                    src={rawAvatar}
                                                                    alt={senderName}
                                                                    sx={{ width: 32, height: 32, fontSize: '0.75rem', fontWeight: 700, bgcolor: getAvatarColor(senderId) }}
                                                                >
                                                                    {getInitials(senderName)}
                                                                </SecureAvatar>
                                                            </span>
                                                        ) : (
                                                            <div className={styles['chat-bubble__avatar-spacer']} />
                                                        )}
                                                    </div>
                                                )}

                                                <div className={styles['chat-bubble__content-wrap']}>
                                                    {isOwn && !isEditing && (
                                                        <span className={styles['chat-bubble__edit-wrap']}>
                                                            <Tooltip title="Редактировать">
                                                                <IconButton
                                                                    size="small"
                                                                    onClick={() => startEdit(message)}
                                                                    className={styles['chat-bubble__edit-btn']}
                                                                    sx={{ color: 'var(--text-color-2)', '&:hover': { color: 'var(--accent-color)' } }}
                                                                >
                                                                    <EditIcon sx={{ fontSize: 14 }} />
                                                                </IconButton>
                                                            </Tooltip>
                                                        </span>
                                                    )}

                                                    <div className={styles['chat-bubble__body']}>
                                                        {!isOwn && !grouped && (
                                                            <span className={styles['chat-bubble__sender']}>{senderName}</span>
                                                        )}
                                                        <div className={styles['chat-bubble__content']}>
                                                            {hasAttachments && renderMessageAttachments(message.attachments)}
                                                            {isEditing ? (
                                                                <div className={styles['chat-bubble__edit-row']}>
                                                                    <TextField
                                                                        inputRef={editInputRef}
                                                                        size="small"
                                                                        fullWidth
                                                                        value={editContent}
                                                                        onChange={(event) => setEditContent(event.target.value)}
                                                                        onKeyDown={(event) => handleEditKeyDown(event, message.id)}
                                                                        sx={{
                                                                            '& .MuiOutlinedInput-root': {
                                                                                borderRadius: '12px',
                                                                                color: 'var(--text-color)',
                                                                                background: 'rgba(255,255,255,0.06)',
                                                                                '& fieldset': { borderColor: 'var(--accent-color)' },
                                                                                '&.Mui-focused fieldset': { borderColor: 'var(--accent-color)' },
                                                                            },
                                                                            '& .MuiInputBase-input': { fontSize: '0.875rem' },
                                                                        }}
                                                                    />
                                                                    <Tooltip title="Сохранить (Enter)">
                                                                        <IconButton size="small" onClick={() => void confirmEdit(message.id)} sx={{ color: 'var(--accent-color)', flexShrink: 0 }}>
                                                                            <CheckIcon fontSize="small" />
                                                                        </IconButton>
                                                                    </Tooltip>
                                                                    <Tooltip title="Отмена (Esc)">
                                                                        <IconButton size="small" onClick={cancelEdit} sx={{ color: 'var(--text-color-2)', flexShrink: 0 }}>
                                                                            <CloseIcon fontSize="small" />
                                                                        </IconButton>
                                                                    </Tooltip>
                                                                </div>
                                                            ) : (
                                                                <>
                                                                    {hasContent && <span className={styles['chat-bubble__text']}>{message.content}</span>}
                                                                    <div className={styles['chat-bubble__meta']}>
                                                                        {isMessageEdited(message) && (
                                                                            <span className={styles['chat-bubble__edited']}>(ред.)</span>
                                                                        )}
                                                                        <span className={styles['chat-bubble__time']}>{formatTime(getDisplayTime(message))}</span>
                                                                    </div>
                                                                </>
                                                            )}
                                                        </div>
                                                    </div>
                                                </div>

                                                {isOwn && (
                                                    <div className={styles['chat-bubble__avatar-col']}>
                                                        {!grouped ? (
                                                            <SecureAvatar
                                                                src={rawAvatar}
                                                                alt={senderName}
                                                                sx={{ width: 32, height: 32, fontSize: '0.75rem', fontWeight: 700, bgcolor: getAvatarColor(senderId) }}
                                                            >
                                                                {getInitials(senderName)}
                                                            </SecureAvatar>
                                                        ) : (
                                                            <div className={styles['chat-bubble__avatar-spacer']} />
                                                        )}
                                                    </div>
                                                )}
                                            </div>
                                        </React.Fragment>
                                    );
                                })
                            )}
                        </div>

                        <div className={styles['chat-panel__input']}>
                            <input
                                ref={fileInputRef}
                                type="file"
                                hidden
                                multiple
                                accept={CHAT_ATTACHMENT_ACCEPT}
                                onChange={handleAttachmentSelection}
                            />
                            {pendingAttachments.length > 0 && (
                                <div className={styles['chat-panel__selected-files-wrap']}>
                                    <div className={styles['chat-panel__selected-files-hint']}>
                                        <span>Вложения: {pendingAttachments.length}/{CHAT_ATTACHMENT_MAX_FILES}</span>
                                        <span>{formatChatAttachmentSize(pendingAttachmentsTotalSize)} из {formatChatAttachmentSize(CHAT_ATTACHMENT_MAX_TOTAL_BYTES)}</span>
                                    </div>
                                    <div className={styles['chat-panel__selected-files']}>
                                        {pendingAttachments.map((file) => {
                                            const fileKey = buildLocalFileKey(file);
                                            return (
                                                <PendingAttachmentCard
                                                    key={fileKey}
                                                    file={file}
                                                    onRemove={() => handleRemovePendingAttachment(fileKey)}
                                                />
                                            );
                                        })}
                                    </div>
                                </div>
                            )}

                            <TextField
                                fullWidth
                                size="small"
                                multiline
                                maxRows={4}
                                placeholder={pendingAttachments.length > 0 ? 'Добавьте подпись...' : 'Сообщение...'}
                                value={newMessage}
                                onChange={(event) => setNewMessage(event.target.value)}
                                onFocus={handleComposerFocus}
                                onBlur={handleComposerBlur}
                                onKeyDown={handleKeyDown}
                                disabled={sendingMessage}
                                sx={{
                                    '& .MuiOutlinedInput-root': {
                                        borderRadius: '20px',
                                        color: 'var(--text-color)',
                                        background: 'rgba(var(--accent-color-rgb), 0.04)',
                                        '& fieldset': { borderColor: 'var(--border-color)' },
                                        '&:hover fieldset': { borderColor: 'var(--accent-color)' },
                                        '&.Mui-focused fieldset': { borderColor: 'var(--accent-color)' },
                                    },
                                    // MUI в disabled-состоянии подменяет цвет через -webkit-text-fill-color,
                                    // из-за чего при отправке сообщения текст становился тёмным (особенно заметно в dark theme).
                                    '& .MuiOutlinedInput-root.Mui-disabled': {
                                        color: 'var(--text-color)',
                                        background: 'rgba(var(--accent-color-rgb), 0.04)',
                                    },
                                    '& .MuiInputBase-input.Mui-disabled': {
                                        color: 'var(--text-color)',
                                        WebkitTextFillColor: 'var(--text-color)',
                                        opacity: 0.75,
                                    },
                                }}
                                InputProps={{
                                    startAdornment: (
                                        <InputAdornment position="start">
                                            <Tooltip title="Прикрепить фото или файл" disableInteractive>
                                                <IconButton
                                                    size="small"
                                                    onClick={handleOpenAttachmentPicker}
                                                    sx={{
                                                        color: pendingAttachments.length > 0 ? '#fff' : 'var(--text-color-2)',
                                                        background: pendingAttachments.length > 0 ? 'linear-gradient(135deg, var(--accent-color), #a855f7)' : 'transparent',
                                                        width: 32,
                                                        height: 32,
                                                        borderRadius: '50%',
                                                        '&:hover': {
                                                            background: pendingAttachments.length > 0
                                                                ? 'linear-gradient(135deg, #a855f7, var(--accent-color))'
                                                                : 'rgba(var(--accent-color-rgb), 0.1)',
                                                        },
                                                    }}
                                                >
                                                    <AddPhotoAlternateOutlinedIcon sx={{ fontSize: 18 }} />
                                                </IconButton>
                                            </Tooltip>
                                        </InputAdornment>
                                    ),
                                    endAdornment: (
                                        <InputAdornment position="end">
                                            <IconButton
                                                size="small"
                                                onPointerDown={handleComposerActionPointerDown}
                                                onClick={() => void handleSend()}
                                                disabled={!canSendMessage || sendingMessage}
                                                sx={{
                                                    color: canSendMessage ? '#fff' : 'var(--text-color-2)',
                                                    background: canSendMessage ? 'linear-gradient(135deg, var(--accent-color), #a855f7)' : 'transparent',
                                                    width: 32,
                                                    height: 32,
                                                    borderRadius: '50%',
                                                    transition: 'all 0.2s',
                                                    '&:hover': {
                                                        background: canSendMessage
                                                            ? 'linear-gradient(135deg, #a855f7, var(--accent-color))'
                                                            : 'transparent',
                                                    },
                                                }}
                                            >
                                                {sendingMessage ? (
                                                    <CircularProgress size={16} sx={{ color: 'inherit' }} />
                                                ) : (
                                                    <SendIcon sx={{ fontSize: 16 }} />
                                                )}
                                            </IconButton>
                                        </InputAdornment>
                                    ),
                                }}
                            />
                        </div>
                    </motion.div>
                )}
            </AnimatePresence>

            {!hideToggle && !isMobileFixedPanel && (
                <motion.button
                    className={styles['chat-panel__toggle']}
                    onPointerDown={handleComposerActionPointerDown}
                    onMouseDown={handleComposerActionMouseDown}
                    onTouchStart={handleComposerActionTouchStart}
                    onClick={handleToggle}
                    whileHover={{ scale: 1.08 }}
                    whileTap={{ scale: 0.95 }}
                >
                    <AnimatePresence mode="wait">
                        {isOpen ? (
                            <motion.span
                                key="close"
                                initial={{ rotate: -90, opacity: 0 }}
                                animate={{ rotate: 0, opacity: 1 }}
                                exit={{ rotate: 90, opacity: 0 }}
                                transition={{ duration: 0.2 }}
                                style={{ display: 'flex', alignItems: 'center', justifyContent: 'center' }}
                            >
                                <CloseIcon sx={{ fontSize: 28 }} />
                            </motion.span>
                        ) : (
                            <motion.span
                                key="chat"
                                initial={{ rotate: 90, opacity: 0 }}
                                animate={{ rotate: 0, opacity: 1 }}
                                exit={{ rotate: -90, opacity: 0 }}
                                transition={{ duration: 0.2 }}
                                style={{ display: 'flex', alignItems: 'center', justifyContent: 'center' }}
                            >
                                <ChatBubbleOutlineIcon sx={{ fontSize: 28 }} />
                            </motion.span>
                        )}
                    </AnimatePresence>
                </motion.button>
            )}

            <Popper
                open={Boolean(avatarAnchor)}
                anchorEl={avatarAnchor}
                placement="top"
                transition
                modifiers={[{ name: 'offset', options: { offset: [0, 10] } }]}
                sx={{ zIndex: CHAT_OVERLAY_Z_INDEX }}
            >
                {({ TransitionProps }) => (
                    <Fade {...TransitionProps} timeout={180}>
                        <div>
                            <ClickAwayListener onClickAway={handleAvatarMenuClose}>
                                <Paper
                                    elevation={0}
                                    sx={{
                                        background: 'var(--card-bg)',
                                        border: '1px solid var(--border-color)',
                                        borderRadius: '14px',
                                        boxShadow: '0 8px 32px rgba(0,0,0,0.18)',
                                        px: 1.5,
                                        py: 1,
                                        minWidth: 0,
                                        width: 'fit-content',
                                        maxWidth: 'min(200px, calc(100vw - 40px))',
                                    }}
                                >
                                    <div className={styles['chat-avatar-popover']}>
                                        <span className={styles['chat-avatar-popover__name']}>{avatarUser?.displayName}</span>
                                        <Tooltip title="Написать лично">
                                            <IconButton
                                                size="small"
                                                onClick={handleStartDM}
                                                sx={{ color: '#a855f7', '&:hover': { color: 'var(--accent-color)', background: 'rgba(168,85,247,0.1)' } }}
                                            >
                                                <MailOutlineIcon sx={{ fontSize: 18 }} />
                                            </IconButton>
                                        </Tooltip>
                                    </div>
                                </Paper>
                            </ClickAwayListener>
                        </div>
                    </Fade>
                )}
            </Popper>

            <Dialog
                open={Boolean(previewAttachment)}
                onClose={handleClosePreview}
                maxWidth="lg"
                fullWidth
                disableScrollLock
                TransitionComponent={Fade}
                transitionDuration={{ enter: 260, exit: 200 }}
                TransitionProps={{
                    easing: {
                        enter: 'cubic-bezier(0.4, 0, 0.2, 1)',
                        exit: 'cubic-bezier(0.4, 0, 0.2, 1)',
                    },
                    onExited: () => {
                        setPreviewAttachmentSnapshot(null);
                    },
                }}
                sx={{
                    zIndex: CHAT_OVERLAY_Z_INDEX,
                    '& .MuiBackdrop-root': {
                        background: 'rgba(0, 0, 0, 0.55)',
                        backdropFilter: 'blur(4px)',
                        WebkitBackdropFilter: 'blur(4px)',
                    },
                }}
                slotProps={{
                    backdrop: {
                        transitionDuration: 250,
                    },
                    paper: {
                        className: styles['chat-image-dialog'],
                    },
                }}
            >
                <div className={styles['chat-image-dialog__header']}>
                    <span className={styles['chat-image-dialog__title']}>
                        {activePreviewAttachment ? getChatAttachmentName(activePreviewAttachment) : ''}
                    </span>
                    <div className={styles['chat-image-dialog__actions']}>
                        {activePreviewAttachment && (
                            <Tooltip title="Скачать изображение" disableInteractive>
                                <IconButton size="small" onClick={() => void handleDownloadAttachment(activePreviewAttachment)} sx={{ color: '#fff' }}>
                                    <DownloadRoundedIcon />
                                </IconButton>
                            </Tooltip>
                        )}
                        <Tooltip title="Закрыть" disableInteractive>
                            <IconButton size="small" onClick={handleClosePreview} sx={{ color: '#fff' }}>
                                <CloseIcon />
                            </IconButton>
                        </Tooltip>
                    </div>
                </div>
                <div className={styles['chat-image-dialog__body']}>
                    {previewAttachmentUrl && (
                        <ModeratedImage
                            src={previewAttachmentUrl}
                            alt={previewAttachment ? getChatAttachmentName(previewAttachment) : 'Вложение'}
                            className={styles['chat-image-dialog__image-shell']}
                            imageClassName={styles['chat-image-dialog__image']}
                            maxSize={1800}
                            needsBlur={activePreviewAttachment?.needs_blur}
                            moderationPending={activePreviewAttachment?.moderation_pending}
                            revealed
                        />
                    )}
                </div>
            </Dialog>
        </div>
    );

    if (position === 'inline') return panel;
    if (isMobileFixedPanel) {
        if (isOpen) {
            return createPortal(panel, document.body);
        }

        if (shouldRenderMobileLauncher) {
            return createPortal(
                <motion.button
                    className={`${styles['chat-panel__toggle']} ${styles['chat-panel__toggle--mobile-launcher']}`}
                    onPointerDown={handleComposerActionPointerDown}
                    onMouseDown={handleComposerActionMouseDown}
                    onTouchStart={handleComposerActionTouchStart}
                    onClick={handleToggle}
                    whileTap={{ scale: 0.95 }}
                >
                    <ChatBubbleOutlineIcon sx={{ fontSize: 28 }} />
                </motion.button>,
                document.body,
            );
        }

        return null;
    }
    return createPortal(panel, document.body);
};
