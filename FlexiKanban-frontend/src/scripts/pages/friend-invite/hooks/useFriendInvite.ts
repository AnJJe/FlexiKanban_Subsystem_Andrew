/**
 * @module HooksUseFriendInvite
 * @description Presenter-хук публичной страницы friend-invite.
 * Парсит query, проверяет авторизацию, вызывает соответствующий resolve
 * и диспатчит глобальное событие dm:open для открытия DM-модалки.
 */

import { useCallback, useEffect, useMemo, useRef, useState } from 'react';
import { AxiosError } from 'axios';
import { useLocation, useNavigate, useSearchParams } from 'react-router-dom';

import { useAuth } from '../../../context/useAuth';
import { resolveGlobalInvite, resolveProjectInvite } from '../../../api/userChats';
import type {
    DMOpenDetail,
    FriendInviteSource,
    ResolveFriendInviteQuery,
} from '../../../types/userChat';
import {
    FRIEND_INVITE_ERROR_MESSAGES,
    FRIEND_INVITE_PAGE_CONTENT,
} from '../constants/friend-invite.constants';
import type { FriendInviteStatus, FriendInviteViewProps } from '../types/friend-invite';

/**
 * Парсит query-параметры friend-invite ссылки.
 * @param searchParams - URLSearchParams текущего маршрута
 * @returns Нормализованная invite-структура или null, если ссылка невалидна
 */
const parseFriendInviteQuery = (
    searchParams: URLSearchParams,
): ResolveFriendInviteQuery | null => {
    const rawSource = (searchParams.get('source') || '').trim();
    const userId = (searchParams.get('user_id') || '').trim();
    const projectId = (searchParams.get('project_id') || '').trim();

    if (!userId) {
        return null;
    }

    // Если source не указан, трактуем как chat (глобальный) по умолчанию
    const source: FriendInviteSource = rawSource === 'project_chat' ? 'project_chat' : 'chat';

    if (source === 'project_chat' && !projectId) {
        return null;
    }

    return {
        source,
        userId,
        projectId: source === 'project_chat' ? projectId : undefined,
    };
};

/**
 * Преобразует ошибку resolve в человекочитаемое сообщение.
 * @param error - Ошибка axios или иная
 * @param source - Источник invite для контекстных сообщений
 * @returns Текст ошибки для UI
 */
const getResolveErrorMessage = (error: unknown, source: FriendInviteSource): string => {
    if (error instanceof AxiosError) {
        const status = error.response?.status;
        if (status === 400) {
            return FRIEND_INVITE_ERROR_MESSAGES.expiredOrBroken;
        }
        if (status === 401) {
            return FRIEND_INVITE_ERROR_MESSAGES.unauthorized;
        }
        if (status === 404) {
            return source === 'project_chat'
                ? FRIEND_INVITE_ERROR_MESSAGES.projectAccessMissing
                : FRIEND_INVITE_ERROR_MESSAGES.userUnavailable;
        }
        if (status === 409) {
            return FRIEND_INVITE_ERROR_MESSAGES.selfChat;
        }
        const payload = error.response?.data as { error?: string; message?: string } | undefined;
        return payload?.error || payload?.message || FRIEND_INVITE_ERROR_MESSAGES.fallback;
    }
    return FRIEND_INVITE_ERROR_MESSAGES.fallback;
};

/**
 * Presenter-хук страницы /friends/invite.
 * Управляет статусами, запускает resolve и открывает DM после успеха.
 */
export const useFriendInvitePresenter = (): FriendInviteViewProps => {
    const navigate = useNavigate();
    const location = useLocation();
    const [searchParams] = useSearchParams();
    const { isLoggedIn, isLoading: isAuthLoading } = useAuth();

    const inviteQuery = useMemo(() => parseFriendInviteQuery(searchParams), [searchParams]);
    // Уникальный ключ конкретного invite — чтобы повторные запуски эффекта не дублировали resolve
    const inviteKey = useMemo(() => {
        if (!inviteQuery) return '';
        return `${inviteQuery.source}:${inviteQuery.projectId ?? ''}:${inviteQuery.userId}`;
    }, [inviteQuery]);

    const attemptRef = useRef<string>('');
    const requestIdRef = useRef(0);
    const redirectTimeoutRef = useRef<number | null>(null);
    const isMountedRef = useRef(false);
    const [status, setStatus] = useState<FriendInviteStatus>('loading');
    const [errorMessage, setErrorMessage] = useState('');
    const [displayName, setDisplayName] = useState('');
    const [avatarUrl, setAvatarUrl] = useState<string | undefined>(undefined);

    // Текущий путь для возврата после логина
    const currentInvitePath = useMemo(() => {
        return `${location.pathname}${location.search}`;
    }, [location.pathname, location.search]);

    /**
     * Очищает отложенный редирект после успешного открытия диалога.
     */
    const clearRedirectTimeout = useCallback(() => {
        if (redirectTimeoutRef.current !== null) {
            window.clearTimeout(redirectTimeoutRef.current);
            redirectTimeoutRef.current = null;
        }
    }, []);

    /**
     * Сбрасывает текущую попытку resolve и инвалидирует незавершённые async-операции.
     */
    const resetPendingResolve = useCallback(() => {
        requestIdRef.current += 1;
        attemptRef.current = '';
        clearRedirectTimeout();
    }, [clearRedirectTimeout]);

    /**
     * Выполняет соответствующий resolve и открывает DM через dm:open.
     */
    const runResolve = useCallback(async () => {
        if (!inviteQuery) {
            return;
        }

        const requestId = requestIdRef.current + 1;
        requestIdRef.current = requestId;
        clearRedirectTimeout();
        attemptRef.current = inviteKey;
        setStatus('resolving');
        setErrorMessage('');

        try {
            const conversation = inviteQuery.source === 'project_chat' && inviteQuery.projectId
                ? await resolveProjectInvite(inviteQuery.projectId, inviteQuery.userId)
                : await resolveGlobalInvite(inviteQuery.userId);

            if (!isMountedRef.current || requestIdRef.current !== requestId) {
                return;
            }

            setDisplayName(conversation.displayName);
            setAvatarUrl(conversation.avatarUrl);
            setStatus('success');

            // Диспатчим dm:open чуть позже, чтобы пользователь увидел success-анимацию
            const dmDetail: DMOpenDetail = {
                scope: conversation.scope,
                userId: conversation.userId,
                displayName: conversation.displayName,
                avatarUrl: conversation.avatarUrl,
                projectId: conversation.projectId,
            };

            redirectTimeoutRef.current = window.setTimeout(() => {
                if (!isMountedRef.current || requestIdRef.current !== requestId) {
                    return;
                }

                window.dispatchEvent(new CustomEvent('dm:open', { detail: dmDetail }));
                // После открытия DM уводим на главную, чтобы из URL ушли invite-параметры
                navigate('/', { replace: true });
            }, 650);
        } catch (error) {
            if (!isMountedRef.current || requestIdRef.current !== requestId) {
                return;
            }

            console.error('Не удалось подтвердить friend-invite', error);
            setErrorMessage(getResolveErrorMessage(error, inviteQuery.source));
            setStatus('error');
            attemptRef.current = '';
        }
    }, [clearRedirectTimeout, inviteKey, inviteQuery, navigate]);

    useEffect(() => {
        document.title = FRIEND_INVITE_PAGE_CONTENT.documentTitle;
    }, []);

    useEffect(() => {
        isMountedRef.current = true;

        return () => {
            isMountedRef.current = false;
            clearRedirectTimeout();
        };
    }, [clearRedirectTimeout]);

    useEffect(() => {
        if (!inviteQuery) {
            resetPendingResolve();
            setStatus('invalid-link');
            setErrorMessage('');
            return;
        }

        if (isAuthLoading) {
            clearRedirectTimeout();
            setStatus('loading');
            return;
        }

        if (!isLoggedIn) {
            resetPendingResolve();
            setStatus('auth-required');
            setErrorMessage('');
            return;
        }

        if (attemptRef.current === inviteKey) {
            return;
        }

        void runResolve();
        return () => {
            resetPendingResolve();
        };
    }, [
        clearRedirectTimeout,
        inviteKey,
        inviteQuery,
        isAuthLoading,
        isLoggedIn,
        resetPendingResolve,
        runResolve,
    ]);

    const handleNavigateToLogin = useCallback(() => {
        navigate('/login');
    }, [navigate]);

    const handleNavigateToInvitationLogin = useCallback(() => {
        navigate('/login', {
            state: { redirectTo: currentInvitePath },
        });
    }, [currentInvitePath, navigate]);

    const handleFallbackAction = useCallback(() => {
        if (isLoggedIn) {
            navigate('/projects');
            return;
        }

        navigate('/login');
    }, [isLoggedIn, navigate]);

    const handleRetry = useCallback(() => {
        if (!inviteQuery) {
            return;
        }

        resetPendingResolve();
        void runResolve();
    }, [inviteQuery, resetPendingResolve, runResolve]);

    const eyebrowLabel = inviteQuery?.source === 'project_chat'
        ? FRIEND_INVITE_PAGE_CONTENT.projectEyebrowLabel
        : FRIEND_INVITE_PAGE_CONTENT.chatEyebrowLabel;

    const description = inviteQuery?.source === 'project_chat'
        ? FRIEND_INVITE_PAGE_CONTENT.projectDescription
        : FRIEND_INVITE_PAGE_CONTENT.chatDescription;

    const fallbackActionLabel = isLoggedIn
        ? FRIEND_INVITE_PAGE_CONTENT.fallbackProjectsActionLabel
        : FRIEND_INVITE_PAGE_CONTENT.fallbackLoginActionLabel;

    const loadingMessage = status === 'resolving'
        ? FRIEND_INVITE_PAGE_CONTENT.resolvingMessage
        : FRIEND_INVITE_PAGE_CONTENT.loadingMessage;

    return {
        title: FRIEND_INVITE_PAGE_CONTENT.title,
        eyebrowLabel,
        description,
        status,
        loadingMessage,
        loadingNote: FRIEND_INVITE_PAGE_CONTENT.loadingNote,
        authRequiredMessage: FRIEND_INVITE_PAGE_CONTENT.authRequiredMessage,
        authRequiredPrimaryActionLabel: FRIEND_INVITE_PAGE_CONTENT.authRequiredPrimaryActionLabel,
        authRequiredSecondaryActionLabel: FRIEND_INVITE_PAGE_CONTENT.authRequiredSecondaryActionLabel,
        displayName,
        avatarUrl,
        successHint: FRIEND_INVITE_PAGE_CONTENT.successHint,
        errorMessage: errorMessage || FRIEND_INVITE_PAGE_CONTENT.genericErrorMessage,
        invalidLinkMessage: FRIEND_INVITE_PAGE_CONTENT.invalidLinkMessage,
        fallbackActionLabel,
        onNavigateToLogin: handleNavigateToLogin,
        onNavigateToInvitationLogin: handleNavigateToInvitationLogin,
        onFallbackAction: handleFallbackAction,
        onRetry: handleRetry,
    };
};
