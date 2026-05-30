/**
 * @module TypesFriendInvite
 * @description Типы страницы friend-invite.
 */

/** Состояние экрана friend-invite. */
export type FriendInviteStatus =
    | 'loading'
    | 'invalid-link'
    | 'auth-required'
    | 'resolving'
    | 'success'
    | 'error';

/** Статический контент страницы friend-invite. */
export interface FriendInvitePageContent {
    /** Заголовок страницы. */
    title: string;
    /** Заголовок вкладки браузера. */
    documentTitle: string;
    /** Подзаголовок для личного приглашения. */
    chatEyebrowLabel: string;
    /** Подзаголовок для приглашения в чат проекта. */
    projectEyebrowLabel: string;
    /** Описание сценария личного приглашения. */
    chatDescription: string;
    /** Описание сценария приглашения в чат проекта. */
    projectDescription: string;
    /** Текст состояния проверки приглашения. */
    loadingMessage: string;
    /** Текст состояния открытия диалога. */
    resolvingMessage: string;
    /** Дополнительная подпись для loading-состояния. */
    loadingNote: string;
    /** Текст сценария, когда требуется вход в аккаунт. */
    authRequiredMessage: string;
    /** Подпись основной кнопки в сценарии входа. */
    authRequiredPrimaryActionLabel: string;
    /** Подпись вторичной кнопки в сценарии входа. */
    authRequiredSecondaryActionLabel: string;
    /** Подпись под карточкой успешного открытия диалога. */
    successHint: string;
    /** Сообщение для неполной invite-ссылки. */
    invalidLinkMessage: string;
    /** Подпись fallback-кнопки для неавторизованного пользователя. */
    fallbackLoginActionLabel: string;
    /** Подпись fallback-кнопки для авторизованного пользователя. */
    fallbackProjectsActionLabel: string;
    /** Базовое сообщение об ошибке. */
    genericErrorMessage: string;
}

/** Пропсы view страницы friend-invite. */
export interface FriendInviteViewProps {
    /** Заголовок страницы. */
    title: string;
    /** Подзаголовок-бейдж над заголовком. */
    eyebrowLabel: string;
    /** Описание сценария friend-invite. */
    description: string;
    /** Текущее состояние экрана. */
    status: FriendInviteStatus;
    /** Текст текущего loading-состояния. */
    loadingMessage: string;
    /** Дополнительная подпись для loading-состояния. */
    loadingNote: string;
    /** Текст сценария, когда требуется вход в аккаунт. */
    authRequiredMessage: string;
    /** Подпись основной кнопки в сценарии входа. */
    authRequiredPrimaryActionLabel: string;
    /** Подпись вторичной кнопки в сценарии входа. */
    authRequiredSecondaryActionLabel: string;
    /** Отображаемое имя собеседника после успешного resolve. */
    displayName: string;
    /** URL аватара собеседника. */
    avatarUrl?: string;
    /** Подсказка под карточкой успешного открытия диалога. */
    successHint: string;
    /** Текст ошибки, если resolve не удался. */
    errorMessage: string;
    /** Текст состояния невалидной ссылки. */
    invalidLinkMessage: string;
    /** Подпись fallback-кнопки для текущего сценария. */
    fallbackActionLabel: string;
    /** Переход на обычную страницу входа. */
    onNavigateToLogin: () => void;
    /** Переход на страницу входа с возвратом к текущему invite URL. */
    onNavigateToInvitationLogin: () => void;
    /** Выполнение fallback-действия для текущего состояния. */
    onFallbackAction: () => void;
    /** Повторная попытка resolve invite-ссылки. */
    onRetry: () => void;
}
