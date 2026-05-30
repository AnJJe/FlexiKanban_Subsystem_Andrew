/**
 * @module FriendInviteConstants
 * @description Статический контент и сообщения страницы friend-invite.
 */

import type { FriendInvitePageContent } from '../types/friend-invite';

/** Текстовый контент страницы friend-invite. */
export const FRIEND_INVITE_PAGE_CONTENT: FriendInvitePageContent = {
    title: 'Открыть диалог',
    documentTitle: 'Открыть диалог - FlexiKanban',
    chatEyebrowLabel: 'Личное сообщение',
    projectEyebrowLabel: 'Приглашение в чат проекта',
    chatDescription: 'Подтвердите приглашение, чтобы начать личную переписку в FlexiKanban.',
    projectDescription: 'Подтвердите приглашение, чтобы начать переписку с участником проекта.',
    loadingMessage: 'Проверяем приглашение...',
    resolvingMessage: 'Открываем чат и переиспользуем существующий диалог...',
    loadingNote: 'Обычно это занимает всего пару секунд.',
    authRequiredMessage:
        'Чтобы открыть чат по ссылке, сначала войдите в свой аккаунт. После входа вас автоматически вернёт сюда.',
    authRequiredPrimaryActionLabel: 'Войти и открыть чат',
    authRequiredSecondaryActionLabel: 'Обычный вход без возврата',
    successHint: 'Открываем диалог...',
    invalidLinkMessage:
        'Ссылка приглашения неполная: отсутствуют обязательные параметры. Попросите отправителя сгенерировать новую ссылку.',
    fallbackLoginActionLabel: 'Перейти ко входу',
    fallbackProjectsActionLabel: 'Перейти к проектам',
    genericErrorMessage: 'Не удалось открыть чат по ссылке.',
};

/** Сообщения об ошибках при resolve friend-invite. */
export const FRIEND_INVITE_ERROR_MESSAGES = {
    expiredOrBroken: 'Ссылка приглашения устарела или повреждена.',
    unauthorized: 'Сессия истекла, войдите в аккаунт заново.',
    projectAccessMissing:
        'Пользователь недоступен в этом проекте, либо у вас нет доступа к проекту.',
    userUnavailable: 'Пользователь не найден или приглашение недействительно.',
    selfChat: 'Нельзя открыть чат с самим собой.',
    fallback: 'Не удалось открыть чат по приглашению.',
} as const;
