/**
 * @module UserChat
 * @description Типы для поиска людей, DM-discovery и open/create direct chat flow.
 * Разделяет сущности «человек» и «чат», устраняя путаницу userId vs chatId.
 */

/** Краткая информация об общем проекте между текущим пользователем и собеседником */
export interface SharedProjectSummary {
    /** Идентификатор проекта */
    project_id: string;
    /** Название проекта */
    title: string;
    /** Идентификаторы родительских проектов (для вложенных) */
    parent_project_ids?: string[];
    /** Флаг вложенного проекта */
    is_nested?: boolean;
}

/** Участник, найденный через поиск людей (глобальный или проектный) */
export interface UserChatParticipant {
    /** Идентификатор существующего чата (может отсутствовать, если чат ещё не создавался) */
    chat_id?: string;
    /** Идентификатор пользователя */
    user_id: string;
    /** Отображаемое имя */
    display_name: string;
    /** URL аватара */
    avatar_url?: string;
    /** Email пользователя */
    email?: string;
    /** Общие проекты */
    shared_projects?: SharedProjectSummary[];
}

/** Недавний глобальный DM-собеседник, возвращаемый backend. */
export interface RecentGlobalUserChat extends UserChatParticipant {
    /** Идентификатор уже существующего DM-чата. */
    chat_id: string;
    /** Время последней активности в чате. */
    last_activity_at: string;
}

/** Ответ со списком недавних глобальных DM-чатов. */
export interface RecentGlobalUserChatsResponse {
    /** Недавние собеседники текущего пользователя. */
    items: RecentGlobalUserChat[];
}

/** Ответ при создании/переиспользовании direct user chat */
export interface EnsureDirectUserChatResponse {
    /** Токен для WebSocket-подключения */
    token: string;
    /** Время истечения токена */
    expires_at: string;
    /** Идентификатор чата */
    chat_id: string;
    /** Тип чата (всегда 'user') */
    chat_type: 'user';
    /** Идентификатор проекта (для project-scoped DM) */
    project_id?: string;
    /** Данные собеседника */
    participant: UserChatParticipant;
}

/** Payload глобального события dm:open (с учётом scope) */
export interface DMOpenDetail {
    /** Контекст: глобальный или проектный чат */
    scope: 'global' | 'project';
    /** Идентификатор пользователя */
    userId: string;
    /** Отображаемое имя */
    displayName: string;
    /** URL аватара */
    avatarUrl?: string;
    /** Идентификатор проекта (только для scope='project') */
    projectId?: string;
}

/** Нормализованные данные для открытия DM-чата в UI */
export interface DMConversation {
    /** Идентификатор чата */
    chatId: string;
    /** Идентификатор пользователя-собеседника */
    userId: string;
    /** Отображаемое имя собеседника */
    displayName: string;
    /** URL аватара собеседника */
    avatarUrl?: string;
    /** Контекст чата */
    scope: 'global' | 'project';
    /** Идентификатор проекта (только для scope='project') */
    projectId?: string;
}

/** Источник invite-ссылки для открытия direct chat */
export type FriendInviteSource = 'chat' | 'project_chat';

/**
 * Ответ self-invite endpoint'а project-service.
 * Возвращает invite-link, который можно превратить в QR и расшарить.
 */
export interface UserChatSelfInviteResponse {
    /** Идентификатор проекта (только для project-scoped invite) */
    project_id?: string;
    /** Идентификатор пользователя-автора invite */
    user_id: string;
    /** Отображаемое имя автора invite */
    display_name: string;
    /** URL аватара автора invite */
    avatar_url?: string;
    /** Сгенерированная backend-ом invite-ссылка (абсолютная или относительная) */
    invite_link: string;
    /** Полезная нагрузка для построения QR (сейчас совпадает с invite_link) */
    qr_payload: string;
}

/** Параметры, которые recipient-flow извлекает из query строки /friends/invite */
export interface ResolveFriendInviteQuery {
    /** Источник invite: chat (global) или project_chat */
    source: FriendInviteSource;
    /** Идентификатор пользователя, с которым нужно открыть DM */
    userId: string;
    /** Идентификатор проекта (только для source='project_chat') */
    projectId?: string;
}
