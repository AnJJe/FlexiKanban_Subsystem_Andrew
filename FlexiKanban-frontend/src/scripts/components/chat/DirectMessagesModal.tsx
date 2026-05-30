/**
 * @module DirectMessagesModal
 * @description Модалка личных сообщений: секция недавних контактов + серверный поиск + ChatPanel.
 * При пустом поиске сначала показывает локальный fallback из localStorage,
 * затем подтягивает актуальные recent DM с backend через /api/chats/user/recent.
 * При вводе >=2 символов — серверный поиск через /api/chats/user/people.
 * Поддерживает открытие с заранее выбранным контактом (через проп initialContact).
 * Backend-эндпоинты: GET /api/chats/user/recent, GET /api/chats/user/people, POST /api/chats/user.
 */
import React, { useState, useEffect, useCallback, useRef } from 'react';
import { motion, AnimatePresence } from 'framer-motion';
import {
    CircularProgress,
    IconButton,
    InputAdornment,
    TextField,
    Tooltip,
    Typography,
} from '@mui/material';
import CloseIcon from '@mui/icons-material/Close';
import SearchIcon from '@mui/icons-material/Search';
import ChatBubbleOutlineIcon from '@mui/icons-material/ChatBubbleOutline';
import ArrowBackIcon from '@mui/icons-material/ArrowBack';
import QrCode2Icon from '@mui/icons-material/QrCode2';

import { SecureAvatar } from '../SecureAvatar';
import { ChatPanel } from './ChatPanel';
import { ShareInviteModal } from './ShareInviteModal';
import {
    listRecentGlobalChats,
    searchGlobalPeople,
    ensureGlobalDirectChat,
    ensureProjectDirectChat,
} from '../../api/userChats';
import { useDebouncedSearch } from '../../hooks/useDebouncedSearch';
import type { UserChatParticipant, DMOpenDetail, DMConversation } from '../../types/userChat';
import styles from './dm.module.scss';

/** Пропсы модалки DM */
export interface DirectMessagesModalProps {
    /** Открыта ли модалка */
    open: boolean;
    /** Колбэк закрытия */
    onClose: () => void;
    /** Контакт, с которым нужно сразу открыть чат (из клика на аватар / dm:open) */
    initialContact?: DMOpenDetail | null;
}

// ─── Хранилище недавних контактов (localStorage) ───

const RECENT_CONTACTS_KEY = 'dm_recent_contacts';
const MAX_RECENT_CONTACTS = 10;

/**
 * Склеивает несколько списков недавних контактов, сохраняя порядок и убирая дубликаты по user_id.
 * @param primary - Приоритетный список контактов
 * @param secondary - Дополнительный fallback-список
 * @returns Нормализованный список недавних контактов
 */
function mergeRecentContacts(
    primary: ReadonlyArray<UserChatParticipant>,
    secondary: ReadonlyArray<UserChatParticipant>,
): UserChatParticipant[] {
    const seenUserIds = new Set<string>();
    const merged: UserChatParticipant[] = [];

    const append = (contact: UserChatParticipant) => {
        if (!contact.user_id || seenUserIds.has(contact.user_id)) {
            return;
        }
        seenUserIds.add(contact.user_id);
        merged.push(contact);
    };

    primary.forEach(append);
    secondary.forEach(append);

    return merged.slice(0, MAX_RECENT_CONTACTS);
}

/**
 * Сохраняет нормализованный список недавних DM-контактов в localStorage.
 * @param contacts - Список контактов для сохранения
 */
function persistRecentContacts(contacts: UserChatParticipant[]): void {
    try {
        localStorage.setItem(
            RECENT_CONTACTS_KEY,
            JSON.stringify(contacts.slice(0, MAX_RECENT_CONTACTS)),
        );
    } catch {
        // Игнорируем ошибки записи (приватный режим / квота)
    }
}

/**
 * Загружает список недавних DM-контактов из localStorage.
 * @returns Массив участников (может быть пустым)
 */
function loadRecentContacts(): UserChatParticipant[] {
    try {
        const raw = localStorage.getItem(RECENT_CONTACTS_KEY);
        if (!raw) return [];
        const parsed: unknown = JSON.parse(raw);
        return Array.isArray(parsed)
            ? mergeRecentContacts(parsed as UserChatParticipant[], [])
            : [];
    } catch {
        return [];
    }
}

/**
 * Нормализует контакт перед сохранением в recent-список.
 * @param contact - Участник, выбранный в поиске или пришедший из initialContact
 * @param conversation - Открытая беседа, если она уже известна
 * @returns Контакт с гарантированным chat_id для повторного открытия
 */
function buildRecentContact(
    contact: UserChatParticipant,
    conversation?: DMConversation,
): UserChatParticipant {
    return {
        ...contact,
        chat_id: conversation?.chatId ?? contact.chat_id ?? contact.user_id,
        display_name: contact.display_name || conversation?.displayName || contact.email || contact.user_id,
        avatar_url: contact.avatar_url ?? conversation?.avatarUrl,
    };
}

/**
 * Сохраняет контакт в список недавних (дедупликация по user_id, новый — наверх).
 * @param contact - Участник, с которым был открыт DM
 * @returns Обновлённый список недавних контактов
 */
function saveRecentContact(contact: UserChatParticipant): UserChatParticipant[] {
    const updated = mergeRecentContacts([contact], loadRecentContacts());
    persistRecentContacts(updated);
    return updated;
}

/** Палитра цветов для генерации аватаров без фото */
const AVATAR_COLORS = ['#a855f7', '#6366f1', '#ec4899', '#14b8a6', '#f59e0b', '#3b82f6', '#ef4444', '#10b981'];

/**
 * Детерминированный цвет по строковому ID.
 * @param id - Идентификатор пользователя
 */
const getColor = (id: string) => {
    let hash = 0;
    for (let i = 0; i < id.length; i++) hash = id.charCodeAt(i) + ((hash << 5) - hash);
    return AVATAR_COLORS[Math.abs(hash) % AVATAR_COLORS.length];
};

/**
 * Инициалы из отображаемого имени.
 * @param name - Имя пользователя
 */
const getInitials = (name: string) =>
    name.split(/\s+/).map(w => w[0]).filter(Boolean).slice(0, 2).join('').toUpperCase();

/**
 * Компонент модалки личных сообщений.
 * При пустом поиске показывает приглашение ввести имя.
 * При вводе >=2 символов — серверный поиск людей с дебаунсом.
 * Клик по результату создаёт/переиспользует DM и открывает ChatPanel.
 */
export const DirectMessagesModal: React.FC<DirectMessagesModalProps> = ({
    open,
    onClose,
    initialContact,
}) => {
    const [selectedConversation, setSelectedConversation] = useState<DMConversation | null>(null);
    const [searchQuery, setSearchQuery] = useState('');
    const [openingChatFor, setOpeningChatFor] = useState<string | null>(null);
    const [isShareInviteOpen, setIsShareInviteOpen] = useState(false);
    /** Недавние собеседники — server-first, с локальным fallback на время загрузки */
    const [recentContacts, setRecentContacts] = useState<UserChatParticipant[]>([]);
    const [recentLoading, setRecentLoading] = useState(false);
    const [mobileViewportHeight, setMobileViewportHeight] = useState<number | null>(null);
    const [mobileViewportTop, setMobileViewportTop] = useState(0);
    const shareInviteOpenTimeoutRef = useRef<number | null>(null);
    const viewportSyncTimeoutsRef = useRef<number[]>([]);
    const viewportAnimationFrameRef = useRef<number | null>(null);
    const modalRef = useRef<HTMLDivElement>(null);
    const recentLoadRequestIdRef = useRef(0);
    const recentContactsDirtyRef = useRef(false);

    // Серверный поиск людей с дебаунсом
    const fetchPeople = useCallback(
        (query: string) => searchGlobalPeople(query, 20),
        [],
    );
    const { results: searchResults, loading: searchLoading, error: searchError, reset: resetSearch } =
        useDebouncedSearch<UserChatParticipant>(searchQuery, {
            fetcher: fetchPeople,
            delay: 300,
            minLength: 2,
        });

    // Загружаем недавние контакты при каждом открытии модалки:
    // сначала локальный fallback, затем актуальный список с backend.
    useEffect(() => {
        if (!open) {
            setRecentLoading(false);
            recentLoadRequestIdRef.current += 1;
            recentContactsDirtyRef.current = false;
            return;
        }

        const localRecentContacts = loadRecentContacts();
        recentContactsDirtyRef.current = false;
        setRecentContacts(localRecentContacts);
        setRecentLoading(true);

        recentLoadRequestIdRef.current += 1;
        const requestId = recentLoadRequestIdRef.current;

        void listRecentGlobalChats()
            .then((serverRecentContacts) => {
                if (recentLoadRequestIdRef.current !== requestId) {
                    return;
                }

                setRecentContacts((prev) => {
                    const nextRecentContacts = recentContactsDirtyRef.current
                        ? mergeRecentContacts(serverRecentContacts, prev)
                        : mergeRecentContacts(serverRecentContacts, []);
                    persistRecentContacts(nextRecentContacts);
                    return nextRecentContacts;
                });
            })
            .catch(() => {
                if (recentLoadRequestIdRef.current !== requestId) {
                    return;
                }
                // Оставляем локальный fallback без дополнительного шума в UI
            })
            .finally(() => {
                if (recentLoadRequestIdRef.current === requestId) {
                    setRecentLoading(false);
                }
            });

        return () => {
            recentLoadRequestIdRef.current += 1;
        };
    }, [open]);

    /**
     * Открывает или создаёт DM с пользователем и переключает на ChatPanel.
     * @param participant - Найденный участник
     * @param scope - Контекст: глобальный или проектный
     * @param projectId - Идентификатор проекта (для project-scoped)
     */
    const handleSelectParticipant = useCallback(async (
        participant: UserChatParticipant,
        scope: 'global' | 'project' = 'global',
        projectId?: string,
    ) => {
        setOpeningChatFor(participant.user_id);
        try {
            const conversation = scope === 'project' && projectId
                ? await ensureProjectDirectChat(projectId, participant.user_id)
                : await ensureGlobalDirectChat(participant.user_id);

            recentContactsDirtyRef.current = true;
            const updated = saveRecentContact(buildRecentContact(participant, conversation));
            setRecentContacts(updated);
            setSelectedConversation(conversation);
        } catch {
            // Фоллбэк: открываем с user_id как chatId (для совместимости с моками)
            const fallbackConversation: DMConversation = {
                chatId: participant.chat_id || participant.user_id,
                userId: participant.user_id,
                displayName: participant.display_name,
                avatarUrl: participant.avatar_url,
                scope,
                projectId,
            };

            recentContactsDirtyRef.current = true;
            const updated = saveRecentContact(buildRecentContact(participant, fallbackConversation));
            setRecentContacts(updated);
            setSelectedConversation(fallbackConversation);
        } finally {
            setOpeningChatFor(null);
        }
    }, []);

    // При открытии с initialContact — сразу создаём/находим чат
    useEffect(() => {
        if (!open || !initialContact) return;

        const fakeParticipant: UserChatParticipant = {
            user_id: initialContact.userId,
            display_name: initialContact.displayName,
            avatar_url: initialContact.avatarUrl,
        };

        void handleSelectParticipant(
            fakeParticipant,
            initialContact.scope,
            initialContact.projectId,
        );
    }, [open, initialContact, handleSelectParticipant]);

    // iOS mobile viewport handling

    const updateViewportMetrics = useCallback(() => {
        const viewport = window.visualViewport;
        const nextHeight = Math.round(viewport?.height ?? window.innerHeight);
        const nextOffsetTop = Math.round(viewport?.offsetTop ?? 0);

        setMobileViewportHeight((prev) => (prev === nextHeight ? prev : nextHeight));
        setMobileViewportTop((prev) => (prev === nextOffsetTop ? prev : nextOffsetTop));
    }, []);

    /**
     * Планирует одно обновление viewport на ближайший animation frame.
     * Это сглаживает серию быстрых событий от mobile Safari и уменьшает визуальные рывки модалки.
     */
    const requestViewportMetricsUpdate = useCallback(() => {
        if (viewportAnimationFrameRef.current !== null) {
            return;
        }

        viewportAnimationFrameRef.current = window.requestAnimationFrame(() => {
            viewportAnimationFrameRef.current = null;
            updateViewportMetrics();
        });
    }, [updateViewportMetrics]);

    /**
     * Повторно считывает метрики viewport после крупных изменений mobile Safari.
     * Используется как «мягкий догоняющий» режим после focus/blur и открытия модалки.
     */
    const scheduleViewportMetricsSync = useCallback(() => {
        viewportSyncTimeoutsRef.current.forEach((timeoutId) => {
            window.clearTimeout(timeoutId);
        });
        viewportSyncTimeoutsRef.current = [];

        requestViewportMetricsUpdate();

        [140, 280].forEach((delay) => {
            const timeoutId = window.setTimeout(() => {
                requestViewportMetricsUpdate();
            }, delay);

            viewportSyncTimeoutsRef.current.push(timeoutId);
        });
    }, [requestViewportMetricsUpdate]);

    useEffect(() => {
        if (!open || window.innerWidth > 767) {
            setMobileViewportHeight(null);
            setMobileViewportTop(0);
            viewportSyncTimeoutsRef.current.forEach((timeoutId) => {
                window.clearTimeout(timeoutId);
            });
            viewportSyncTimeoutsRef.current = [];
            if (viewportAnimationFrameRef.current !== null) {
                window.cancelAnimationFrame(viewportAnimationFrameRef.current);
                viewportAnimationFrameRef.current = null;
            }
            return;
        }

        const viewport = window.visualViewport;
        const handleViewportChange = () => {
            requestViewportMetricsUpdate();
        };

        scheduleViewportMetricsSync();
        viewport?.addEventListener('resize', handleViewportChange);
        viewport?.addEventListener('scroll', handleViewportChange);
        window.addEventListener('scroll', handleViewportChange, { passive: true });
        window.addEventListener('orientationchange', handleViewportChange);

        return () => {
            viewportSyncTimeoutsRef.current.forEach((timeoutId) => {
                window.clearTimeout(timeoutId);
            });
            viewportSyncTimeoutsRef.current = [];
            if (viewportAnimationFrameRef.current !== null) {
                window.cancelAnimationFrame(viewportAnimationFrameRef.current);
                viewportAnimationFrameRef.current = null;
            }
            viewport?.removeEventListener('resize', handleViewportChange);
            viewport?.removeEventListener('scroll', handleViewportChange);
            window.removeEventListener('scroll', handleViewportChange);
            window.removeEventListener('orientationchange', handleViewportChange);
        };
    }, [open, requestViewportMetricsUpdate, scheduleViewportMetricsSync]);

    useEffect(() => {
        if (!open || window.innerWidth > 767) return;

        const handleTouchMove = (event: TouchEvent) => {
            const eventTarget = event.target;
            if (!(eventTarget instanceof Node)) return;

            // Перехватываем жесты только снаружи модалки
            if (!modalRef.current?.contains(eventTarget)) {
                event.preventDefault();
            }
        };

        document.addEventListener('touchmove', handleTouchMove, { passive: false });
        return () => document.removeEventListener('touchmove', handleTouchMove);
    }, [open]);

    const isMobileModal = open && window.innerWidth <= 767;
    const mobileOverlayStyle = (isMobileModal && mobileViewportHeight !== null
        ? {
            position: 'fixed',
            top: `${mobileViewportTop}px`,
            left: 0,
            right: 0,
            bottom: 'auto',
            height: `${mobileViewportHeight}px`,
        }
        : undefined) as React.CSSProperties | undefined;

    /**
     * Запускает повторную синхронизацию viewport после локальной смены фокуса внутри модалки.
     * Это удерживает окно в центре без глобальных обработчиков документа.
     */
    const handleModalFocusChange = useCallback(() => {
        if (window.innerWidth <= 767) {
            scheduleViewportMetricsSync();
        }
    }, [scheduleViewportMetricsSync]);

    const handleClose = () => {
        setSelectedConversation(null);
        setSearchQuery('');
        resetSearch();
        onClose();
    };

    const handleBack = () => {
        setSelectedConversation(null);
    };

    /**
     * Открывает модалку self-invite после закрытия мобильной клавиатуры.
     * Это предотвращает скачок позиционирования, когда Safari ещё не успел восстановить viewport.
     */
    const handleOpenShareInvite = useCallback(() => {
        const activeElement = document.activeElement;
        if (activeElement instanceof HTMLElement) {
            activeElement.blur();
        }

        if (shareInviteOpenTimeoutRef.current !== null) {
            window.clearTimeout(shareInviteOpenTimeoutRef.current);
            shareInviteOpenTimeoutRef.current = null;
        }

        const viewport = window.visualViewport;
        const keyboardOffset = viewport
            ? Math.round(window.innerHeight - viewport.height - viewport.offsetTop)
            : 0;
        const openDelay = window.innerWidth <= 767 && keyboardOffset > 50 ? 220 : 0;

        shareInviteOpenTimeoutRef.current = window.setTimeout(() => {
            setIsShareInviteOpen(true);
            shareInviteOpenTimeoutRef.current = null;
        }, openDelay);
    }, []);

    useEffect(() => {
        return () => {
            if (shareInviteOpenTimeoutRef.current !== null) {
                window.clearTimeout(shareInviteOpenTimeoutRef.current);
            }
        };
    }, []);

    // Определяем, что показывать в списке
    const hasQuery = searchQuery.trim().length >= 2;

    return (
        <AnimatePresence>
            {open && (
                <motion.div
                    className={styles['dm-overlay']}
                    style={mobileOverlayStyle}
                    initial={{ opacity: 0 }}
                    animate={{ opacity: 1 }}
                    exit={{ opacity: 0 }}
                    transition={{ duration: 0.25 }}
                    onClick={handleClose}
                >
                    <motion.div
                        ref={modalRef}
                        className={styles['dm-modal']}
                        onFocusCapture={handleModalFocusChange}
                        onBlurCapture={handleModalFocusChange}
                        initial={{ opacity: 0, scale: 0.95, y: 20 }}
                        animate={{ opacity: 1, scale: 1, y: 0 }}
                        exit={{ opacity: 0, scale: 0.95, y: 20 }}
                        transition={{ duration: 0.3, ease: [0.4, 0, 0.2, 1] }}
                        onClick={e => e.stopPropagation()}
                    >
                        {/* Header */}
                        <div className={styles['dm-modal__header']}>
                            <div className={styles['dm-modal__header-left']}>
                                {selectedConversation && (
                                    <Tooltip title="Назад к поиску">
                                        <IconButton
                                            size="small"
                                            onClick={handleBack}
                                            sx={{ color: 'var(--text-color-2)', '&:hover': { color: 'var(--accent-color)' } }}
                                        >
                                            <ArrowBackIcon sx={{ fontSize: 20 }} />
                                        </IconButton>
                                    </Tooltip>
                                )}
                                <ChatBubbleOutlineIcon sx={{ fontSize: 22, color: '#a855f7' }} />
                                <Typography className={styles['dm-modal__title']}>
                                    {selectedConversation ? selectedConversation.displayName : 'Сообщения'}
                                </Typography>
                            </div>
                            <div className={styles['dm-modal__header-right']}>
                                {!selectedConversation && (
                                        <Tooltip title="Поделиться своим чатом по QR" disableInteractive>
                                            <IconButton
                                                size="small"
                                                onClick={handleOpenShareInvite}
                                                sx={{ color: 'var(--text-color-2)', '&:hover': { color: 'var(--accent-color)' } }}
                                            >
                                                <QrCode2Icon sx={{ fontSize: 20 }} />
                                        </IconButton>
                                    </Tooltip>
                                )}
                                <IconButton
                                    size="small"
                                    onClick={handleClose}
                                    sx={{ color: 'var(--text-color-2)', '&:hover': { color: 'var(--text-color)' } }}
                                >
                                    <CloseIcon />
                                </IconButton>
                            </div>
                        </div>

                        {/* Content */}
                        <div className={styles['dm-modal__body']}>
                            <AnimatePresence mode="wait">
                                {!selectedConversation ? (
                                    <motion.div
                                        key="contacts"
                                        className={styles['dm-contacts']}
                                        initial={{ opacity: 0, x: -20 }}
                                        animate={{ opacity: 1, x: 0 }}
                                        exit={{ opacity: 0, x: -20 }}
                                        transition={{ duration: 0.2 }}
                                    >
                                        {/* Поиск */}
                                        <div className={styles['dm-contacts__search']}>
                                            <TextField
                                                size="small"
                                                fullWidth
                                                placeholder="Поиск по имени или email..."
                                                value={searchQuery}
                                                onChange={e => setSearchQuery(e.target.value)}
                                                InputProps={{
                                                    startAdornment: (
                                                        <InputAdornment position="start">
                                                            <SearchIcon sx={{ color: 'var(--text-color-2)', fontSize: 20 }} />
                                                        </InputAdornment>
                                                    ),
                                                    endAdornment: searchLoading ? (
                                                        <InputAdornment position="end">
                                                            <CircularProgress size={18} sx={{ color: 'var(--accent-color)' }} />
                                                        </InputAdornment>
                                                    ) : undefined,
                                                }}
                                                sx={{
                                                    '& .MuiOutlinedInput-root': {
                                                        borderRadius: '14px',
                                                        color: 'var(--text-color)',
                                                        background: 'rgba(var(--accent-color-rgb), 0.04)',
                                                        '& fieldset': { borderColor: 'var(--border-color)' },
                                                        '&:hover fieldset': { borderColor: 'var(--accent-color)' },
                                                        '&.Mui-focused fieldset': { borderColor: 'var(--accent-color)' },
                                                    },
                                                }}
                                            />
                                        </div>

                                        {/* Список недавних контактов или результатов поиска */}
                                        <div className={styles['dm-contacts__list']}>
                                            {!hasQuery ? (
                                                recentLoading && recentContacts.length === 0 ? (
                                                    <div className={styles['dm-contacts__empty']}>
                                                        <CircularProgress size={22} sx={{ color: 'var(--accent-color)' }} />
                                                    </div>
                                                ) : recentContacts.length > 0 ? (
                                                    <>
                                                        <div className={styles['dm-contacts__section-title']}>
                                                            Недавние
                                                        </div>
                                                        {recentContacts.map(person => (
                                                            <motion.div
                                                                key={person.user_id}
                                                                className={`${styles['dm-contacts__item']} ${openingChatFor === person.user_id ? styles['dm-contacts__item--loading'] : ''}`}
                                                                onClick={() => {
                                                                    if (!openingChatFor) {
                                                                        void handleSelectParticipant(person);
                                                                    }
                                                                }}
                                                                whileHover={{ scale: 1.01 }}
                                                                whileTap={{ scale: 0.99 }}
                                                            >
                                                                <SecureAvatar
                                                                    src={person.avatar_url}
                                                                    alt={person.display_name}
                                                                    sx={{
                                                                        width: 44, height: 44,
                                                                        fontSize: '0.85rem', fontWeight: 700,
                                                                        bgcolor: getColor(person.user_id),
                                                                    }}
                                                                >
                                                                    {getInitials(person.display_name)}
                                                                </SecureAvatar>
                                                                <div className={styles['dm-contacts__info']}>
                                                                    <span className={styles['dm-contacts__name']}>
                                                                        {person.display_name}
                                                                    </span>
                                                                    {person.email && (
                                                                        <span className={styles['dm-contacts__email']}>
                                                                            {person.email}
                                                                        </span>
                                                                    )}
                                                                </div>
                                                                {openingChatFor === person.user_id && (
                                                                    <CircularProgress size={20} sx={{ color: 'var(--accent-color)', flexShrink: 0 }} />
                                                                )}
                                                            </motion.div>
                                                        ))}
                                                    </>
                                                ) : (
                                                    <div className={styles['dm-contacts__empty']}>
                                                        <span>Недавних сообщений пока нет. Введите имя или email для поиска</span>
                                                    </div>
                                                )
                                            ) : searchError ? (
                                                <div className={styles['dm-contacts__empty']}>
                                                    <span className={styles['dm-contacts__error']}>{searchError}</span>
                                                </div>
                                            ) : !searchLoading && searchResults.length === 0 ? (
                                                <div className={styles['dm-contacts__empty']}>
                                                    <span>Никого не найдено</span>
                                                </div>
                                            ) : (
                                                searchResults.map(person => (
                                                    <motion.div
                                                        key={person.user_id}
                                                        className={`${styles['dm-contacts__item']} ${openingChatFor === person.user_id ? styles['dm-contacts__item--loading'] : ''}`}
                                                        onClick={() => {
                                                            if (!openingChatFor) {
                                                                void handleSelectParticipant(person);
                                                            }
                                                        }}
                                                        whileHover={{ scale: 1.01 }}
                                                        whileTap={{ scale: 0.99 }}
                                                    >
                                                        <SecureAvatar
                                                            src={person.avatar_url}
                                                            alt={person.display_name}
                                                            sx={{
                                                                width: 44, height: 44,
                                                                fontSize: '0.85rem', fontWeight: 700,
                                                                bgcolor: getColor(person.user_id),
                                                            }}
                                                        >
                                                            {getInitials(person.display_name)}
                                                        </SecureAvatar>
                                                        <div className={styles['dm-contacts__info']}>
                                                            <span className={styles['dm-contacts__name']}>
                                                                {person.display_name}
                                                            </span>
                                                            {person.email && (
                                                                <span className={styles['dm-contacts__email']}>
                                                                    {person.email}
                                                                </span>
                                                            )}
                                                        </div>
                                                        {openingChatFor === person.user_id && (
                                                            <CircularProgress size={20} sx={{ color: 'var(--accent-color)', flexShrink: 0 }} />
                                                        )}
                                                    </motion.div>
                                                ))
                                            )}
                                        </div>
                                    </motion.div>
                                ) : (
                                    <motion.div
                                        key="chat"
                                        className={styles['dm-chat']}
                                        initial={{ opacity: 0, x: 20 }}
                                        animate={{ opacity: 1, x: 0 }}
                                        exit={{ opacity: 0, x: 20 }}
                                        transition={{ duration: 0.2 }}
                                    >
                                        <ChatPanel
                                            chatType="user"
                                            chatId={selectedConversation.chatId}
                                            projectId={selectedConversation.projectId || ''}
                                            title={selectedConversation.displayName}
                                            isOpen={true}
                                            hideToggle
                                            hideHeader
                                            position="inline"
                                        />
                                    </motion.div>
                                )}
                            </AnimatePresence>
                        </div>
                    </motion.div>

                    <ShareInviteModal
                        open={isShareInviteOpen}
                        onClose={() => setIsShareInviteOpen(false)}
                        scope="global"
                    />
                </motion.div>
            )}
        </AnimatePresence>
    );
};
