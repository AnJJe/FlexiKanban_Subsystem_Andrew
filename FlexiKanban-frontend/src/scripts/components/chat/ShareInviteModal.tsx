/**
 * @module ShareInviteModal
 * @description Модалка «Поделиться своим чатом»: показывает invite-ссылку и QR,
 * которые можно сгенерировать через self-invite endpoints project-service.
 * Поддерживает глобальный и project-scoped scope.
 * Используется как creator-flow для быстрого старта direct chat.
 */

import React, { useCallback, useEffect, useMemo, useRef, useState } from 'react';
import { createPortal } from 'react-dom';
import { motion, AnimatePresence } from 'framer-motion';
import {
    CircularProgress,
    IconButton,
    Tooltip,
    Typography,
    useMediaQuery,
} from '@mui/material';
import CloseIcon from '@mui/icons-material/Close';
import ContentCopyIcon from '@mui/icons-material/ContentCopy';
import QrCode2Icon from '@mui/icons-material/QrCode2';
import RefreshIcon from '@mui/icons-material/Refresh';
import CheckIcon from '@mui/icons-material/Check';
import { QRCodeSVG } from 'qrcode.react';

import { SecureAvatar } from '../SecureAvatar';
import { getGlobalSelfInvite, getProjectSelfInvite } from '../../api/userChats';
import { useToast } from '../../context/useToast';
import type { UserChatSelfInviteResponse } from '../../types/userChat';
import styles from './shareInvite.module.scss';

/** Пропсы модалки ShareInvite */
export interface ShareInviteModalProps {
    /** Открыта ли модалка */
    open: boolean;
    /** Колбэк закрытия */
    onClose: () => void;
    /** Scope invite: global или project */
    scope: 'global' | 'project';
    /** Идентификатор проекта (обязателен при scope='project') */
    projectId?: string;
}

/**
 * Нормализует invite-ссылку из backend к абсолютному URL.
 * Backend может вернуть относительный путь (`/friends/invite?...`) —
 * в этом случае добавляем origin текущей вкладки, чтобы QR и «Скопировать»
 * всегда давали полноценную ссылку.
 * @param rawLink - Ссылка из self-invite ответа
 * @returns Абсолютный URL пригодный для QR/share
 */
const normalizeInviteLink = (rawLink: string): string => {
    if (!rawLink) return '';
    if (/^https?:\/\//i.test(rawLink)) {
        return rawLink;
    }
    try {
        return new URL(rawLink, window.location.origin).toString();
    } catch {
        return rawLink;
    }
};

/**
 * Legacy-копирование через скрытую textarea и document.execCommand('copy').
 * Нужен как fallback для insecure-context (http://LAN-IP на телефоне),
 * где navigator.clipboard.writeText недоступен и бросает ошибку.
 * @param text - Строка, которую нужно положить в буфер обмена
 * @returns true, если execCommand вернул успех
 */
const legacyCopyToClipboard = (text: string): boolean => {
    try {
        const textarea = document.createElement('textarea');
        textarea.value = text;
        textarea.setAttribute('readonly', '');
        textarea.style.position = 'fixed';
        textarea.style.top = '0';
        textarea.style.left = '0';
        textarea.style.width = '1px';
        textarea.style.height = '1px';
        textarea.style.padding = '0';
        textarea.style.border = 'none';
        textarea.style.outline = 'none';
        textarea.style.boxShadow = 'none';
        textarea.style.background = 'transparent';
        textarea.style.opacity = '0';
        document.body.appendChild(textarea);

        // iOS Safari требует contentEditable + диапазон селекции для копирования
        const isIos = /iphone|ipad|ipod/i.test(window.navigator.userAgent);
        if (isIos) {
            textarea.contentEditable = 'true';
            const range = document.createRange();
            range.selectNodeContents(textarea);
            const selection = window.getSelection();
            if (selection) {
                selection.removeAllRanges();
                selection.addRange(range);
            }
            textarea.setSelectionRange(0, text.length);
        } else {
            textarea.select();
            textarea.setSelectionRange(0, text.length);
        }

        const ok = document.execCommand('copy');
        document.body.removeChild(textarea);
        return ok;
    } catch {
        return false;
    }
};

/**
 * Модалка предпросмотра self-invite: invite-ссылка + QR + кнопки действий.
 * Загружает данные при открытии, умеет повторять запрос при ошибке.
 */
export const ShareInviteModal: React.FC<ShareInviteModalProps> = ({
    open,
    onClose,
    scope,
    projectId,
}) => {
    const { addToast } = useToast();
    const isMobile = useMediaQuery('(max-width: 480px)');
    const [mobileViewportHeight, setMobileViewportHeight] = useState<number | null>(null);
    const [mobileViewportOffsetTop, setMobileViewportOffsetTop] = useState(0);
    const viewportSyncTimeoutsRef = useRef<number[]>([]);

    const [invite, setInvite] = useState<UserChatSelfInviteResponse | null>(null);
    const [loading, setLoading] = useState(false);
    const [error, setError] = useState<string | null>(null);
    const [copied, setCopied] = useState(false);

    const absoluteLink = useMemo(
        () => (invite ? normalizeInviteLink(invite.invite_link) : ''),
        [invite],
    );

    const qrPayload = useMemo(
        () => (invite ? normalizeInviteLink(invite.qr_payload || invite.invite_link) : ''),
        [invite],
    );

    /**
     * Синхронизирует координаты mobile viewport для устойчивого центрирования модалки на iOS Safari.
     */
    const updateViewportMetrics = useCallback(() => {
        const viewport = window.visualViewport;
        const nextHeight = Math.round(viewport?.height ?? window.innerHeight);
        const nextOffsetTop = Math.round(viewport?.offsetTop ?? 0);

        setMobileViewportHeight((prev) => (prev === nextHeight ? prev : nextHeight));
        setMobileViewportOffsetTop((prev) => (prev === nextOffsetTop ? prev : nextOffsetTop));
    }, []);

    /**
     * Повторно считывает visual viewport во время анимации закрытия клавиатуры в Safari.
     */
    const scheduleViewportMetricsSync = useCallback(() => {
        viewportSyncTimeoutsRef.current.forEach((timeoutId) => {
            window.clearTimeout(timeoutId);
        });
        viewportSyncTimeoutsRef.current = [];

        updateViewportMetrics();

        [80, 180, 320].forEach((delay) => {
            const timeoutId = window.setTimeout(() => {
                updateViewportMetrics();
            }, delay);

            viewportSyncTimeoutsRef.current.push(timeoutId);
        });
    }, [updateViewportMetrics]);

    const loadInvite = useCallback(async () => {
        setLoading(true);
        setError(null);
        try {
            const data = scope === 'project' && projectId
                ? await getProjectSelfInvite(projectId)
                : await getGlobalSelfInvite();
            setInvite(data);
        } catch (err) {
            console.error('Не удалось получить invite-ссылку', err);
            setError('Не удалось получить invite-ссылку. Попробуйте ещё раз.');
        } finally {
            setLoading(false);
        }
    }, [scope, projectId]);

    // При открытии загружаем актуальные данные invite
    useEffect(() => {
        if (!open) {
            setInvite(null);
            setError(null);
            setCopied(false);
            return;
        }
        void loadInvite();
    }, [open, loadInvite]);

    useEffect(() => {
        if (!open || window.innerWidth > 767) {
            setMobileViewportHeight(null);
            setMobileViewportOffsetTop(0);
            return;
        }

        const viewport = window.visualViewport;
        scheduleViewportMetricsSync();
        viewport?.addEventListener('resize', updateViewportMetrics);
        viewport?.addEventListener('scroll', updateViewportMetrics);
        window.addEventListener('orientationchange', updateViewportMetrics);

        return () => {
            viewportSyncTimeoutsRef.current.forEach((timeoutId) => {
                window.clearTimeout(timeoutId);
            });
            viewportSyncTimeoutsRef.current = [];
            viewport?.removeEventListener('resize', updateViewportMetrics);
            viewport?.removeEventListener('scroll', updateViewportMetrics);
            window.removeEventListener('orientationchange', updateViewportMetrics);
        };
    }, [open, scheduleViewportMetricsSync, updateViewportMetrics]);

    const handleCopy = useCallback(async (): Promise<boolean> => {
        if (!absoluteLink) return false;

        // Основной путь: Clipboard API (работает только в secure context — https/localhost)
        if (navigator.clipboard && typeof navigator.clipboard.writeText === 'function') {
            try {
                await navigator.clipboard.writeText(absoluteLink);
                setCopied(true);
                addToast('Ссылка скопирована в буфер обмена', 'success');
                window.setTimeout(() => setCopied(false), 1800);
                return true;
            } catch {
                // Падаем в legacy-fallback ниже
            }
        }

        // Fallback для insecure-context (http://LAN-IP, iOS Safari без HTTPS)
        if (legacyCopyToClipboard(absoluteLink)) {
            setCopied(true);
            addToast('Ссылка скопирована в буфер обмена', 'success');
            window.setTimeout(() => setCopied(false), 1800);
            return true;
        }

        addToast('Не удалось скопировать ссылку. Скопируйте вручную из поля выше.', 'error');
        return false;
    }, [absoluteLink, addToast]);

    // Определяем наличие нативного Web Share API (Android/iOS Safari/Chrome)
    const canUseWebShare = useMemo(
        () => typeof navigator !== 'undefined' && typeof navigator.share === 'function',
        [],
    );

    const handleShare = useCallback(async () => {
        if (!absoluteLink) return;

        const shareData: ShareData = {
            title: 'Открыть чат в FlexiKanban',
            text: invite?.display_name
                ? `Напишите мне напрямую в FlexiKanban: ${invite.display_name}`
                : 'Открыть личный чат в FlexiKanban',
            url: absoluteLink,
        };

        // Если доступно — используем нативное share-меню ОС (Android/iOS)
        if (
            canUseWebShare
            && (typeof navigator.canShare !== 'function' || navigator.canShare(shareData))
        ) {
            try {
                await navigator.share(shareData);
                return;
            } catch (err) {
                // AbortError = пользователь отменил нативное share — не падаем в fallback
                if ((err as DOMException)?.name === 'AbortError') return;
                // Иначе — спокойно падаем в fallback на clipboard
            }
        }

        // Fallback для десктопа и окружений без Web Share API (например, http без secure context)
        await handleCopy();
    }, [absoluteLink, canUseWebShare, handleCopy, invite?.display_name]);

    const scopeLabel = scope === 'project' ? 'Приглашение в чат проекта' : 'Личный чат';
    const scopeDescription = scope === 'project'
        ? 'Покажите QR или поделитесь ссылкой с участником проекта, чтобы быстро открыть с ним диалог.'
        : 'Покажите QR или поделитесь ссылкой — собеседник откроет чат с вами одним кликом.';
    const isMobileModal = open && window.innerWidth <= 767;
    const mobileOverlayStyle = (isMobileModal && mobileViewportHeight !== null
        ? {
            position: 'fixed',
            top: `${mobileViewportOffsetTop}px`,
            left: 0,
            right: 0,
            bottom: 'auto',
            height: `${mobileViewportHeight}px`,
        }
        : undefined) as React.CSSProperties | undefined;

    const modal = (
        <AnimatePresence>
            {open && (
                <motion.div
                    className={styles['share-invite__overlay']}
                    style={mobileOverlayStyle}
                    initial={{ opacity: 0 }}
                    animate={{ opacity: 1 }}
                    exit={{ opacity: 0 }}
                    transition={{ duration: 0.25 }}
                    onClick={onClose}
                >
                    <motion.div
                        className={styles['share-invite__modal']}
                        initial={{ opacity: 0, scale: 0.95, y: 20 }}
                        animate={{ opacity: 1, scale: 1, y: 0 }}
                        exit={{ opacity: 0, scale: 0.95, y: 20 }}
                        transition={{ duration: 0.3, ease: [0.4, 0, 0.2, 1] }}
                        onClick={(e) => e.stopPropagation()}
                    >
                        {/* Header */}
                        <div className={styles['share-invite__header']}>
                            <div className={styles['share-invite__header-left']}>
                                <QrCode2Icon sx={{ fontSize: 22, color: '#a855f7' }} />
                                <Typography className={styles['share-invite__title']}>
                                    {scopeLabel}
                                </Typography>
                            </div>
                            <IconButton
                                size="small"
                                onClick={onClose}
                                sx={{
                                    color: 'var(--text-color-2)',
                                    '&:hover': { color: 'var(--text-color)' },
                                }}
                            >
                                <CloseIcon />
                            </IconButton>
                        </div>

                        {/* Body */}
                        <div className={styles['share-invite__body']}>
                            <p className={styles['share-invite__description']}>
                                {scopeDescription}
                            </p>

                            {loading && (
                                <div className={styles['share-invite__loading']}>
                                    <CircularProgress size={34} sx={{ color: 'var(--accent-color)' }} />
                                    <span>Готовим ссылку и QR...</span>
                                </div>
                            )}

                            {!loading && error && (
                                <div className={styles['share-invite__error']}>
                                    <span>{error}</span>
                                    <button
                                        type="button"
                                        className={styles['share-invite__retry']}
                                        onClick={() => void loadInvite()}
                                    >
                                        <RefreshIcon sx={{ fontSize: 18 }} />
                                        Повторить
                                    </button>
                                </div>
                            )}

                            {!loading && !error && invite && (
                                <>
                                    {/* Карточка автора */}
                                    <div className={styles['share-invite__person']}>
                                        <SecureAvatar
                                            src={invite.avatar_url}
                                            alt={invite.display_name}
                                            sx={{
                                                width: 52,
                                                height: 52,
                                                bgcolor: 'var(--accent-color)',
                                                color: '#fff',
                                                fontSize: '1rem',
                                                fontWeight: 700,
                                            }}
                                        >
                                            {invite.display_name.slice(0, 2).toUpperCase()}
                                        </SecureAvatar>
                                        <div className={styles['share-invite__person-info']}>
                                            <span className={styles['share-invite__person-name']}>
                                                {invite.display_name}
                                            </span>
                                            <span className={styles['share-invite__person-hint']}>
                                                {scope === 'project'
                                                    ? 'Ссылка действует в рамках проекта'
                                                    : 'Глобальный invite-код'}
                                            </span>
                                        </div>
                                    </div>

                                    {/* QR-код */}
                                    <div className={styles['share-invite__qr-wrapper']}>
                                        <div className={styles['share-invite__qr-box']}>
                                            {qrPayload ? (
                                                <QRCodeSVG
                                                    value={qrPayload}
                                                    size={isMobile ? 180 : 216}
                                                    level="M"
                                                    marginSize={0}
                                                    bgColor="#ffffff"
                                                    fgColor="#1a0033"
                                                />
                                            ) : null}
                                        </div>
                                        <span className={styles['share-invite__qr-caption']}>
                                            Отсканируйте камерой, чтобы открыть чат
                                        </span>
                                    </div>

                                    {/* Блок ссылки */}
                                    <div className={styles['share-invite__link-row']}>
                                        <div className={styles['share-invite__link-text']} title={absoluteLink}>
                                            {absoluteLink}
                                        </div>
                                        <Tooltip title={copied ? 'Скопировано' : 'Скопировать ссылку'} disableInteractive>
                                            <IconButton
                                                size="small"
                                                onClick={() => void handleCopy()}
                                                className={copied ? styles['share-invite__icon-btn--active'] : ''}
                                                sx={{
                                                    color: copied ? '#22c55e' : 'var(--text-color-2)',
                                                    '&:hover': { color: 'var(--accent-color)' },
                                                }}
                                            >
                                                {copied ? <CheckIcon fontSize="small" /> : <ContentCopyIcon fontSize="small" />}
                                            </IconButton>
                                        </Tooltip>
                                    </div>

                                    {/* Основная кнопка: на мобильных открывает нативное share-меню ОС, на десктопе — копирует */}
                                    <button
                                        type="button"
                                        className={styles['share-invite__share-btn']}
                                        onClick={() => void handleShare()}
                                    >
                                        {canUseWebShare ? 'Поделиться ссылкой' : 'Скопировать ссылку'}
                                    </button>
                                </>
                            )}
                        </div>
                    </motion.div>
                </motion.div>
            )}
        </AnimatePresence>
    );

    return createPortal(modal, document.body);
};
