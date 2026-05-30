/**
 * @module UserChatsApi
 * @description API-слой для поиска людей и управления direct user chat.
 * Разделён от chatApi.ts, чтобы не смешивать discovery-flow с message-flow.
 */

import { apiClient } from './apiClient';
import type {
    UserChatParticipant,
    RecentGlobalUserChat,
    RecentGlobalUserChatsResponse,
    EnsureDirectUserChatResponse,
    DMConversation,
    UserChatSelfInviteResponse,
} from '../types/userChat';

/**
 * Преобразует ответ создания/переиспользования DM-чата в UI-модель.
 * @param response - Ответ backend
 * @returns Нормализованные данные для открытия чата в UI
 */
function toConversation(response: EnsureDirectUserChatResponse): DMConversation {
    return {
        chatId: response.chat_id,
        userId: response.participant.user_id,
        displayName: response.participant.display_name,
        avatarUrl: response.participant.avatar_url,
        scope: response.project_id ? 'project' : 'global',
        projectId: response.project_id,
    };
}

/**
 * Глобальный поиск людей для direct-message.
 * GET /api/chats/user/people?query=...&limit=...
 * @param query - Строка поиска (имя, email, userId)
 * @param limit - Максимальное количество результатов (1–100, default 20)
 * @returns Массив найденных участников
 */
export async function searchGlobalPeople(
    query: string,
    limit = 20,
): Promise<UserChatParticipant[]> {
    const res = await apiClient.get<UserChatParticipant[] | { items: UserChatParticipant[] }>(
        '/chats/user/people',
        { params: { query, limit } },
    );
    const data = res.data;
    // Backend возвращает { items: [...] } либо массив напрямую
    if (Array.isArray(data)) return data;
    if (data && Array.isArray((data as { items?: UserChatParticipant[] }).items)) {
        return (data as { items: UserChatParticipant[] }).items;
    }
    return [];
}

/**
 * Получить список недавних глобальных DM-собеседников текущего пользователя.
 * GET /api/chats/user/recent
 * @returns Отсортированный backend-ом список недавних глобальных DM
 */
export async function listRecentGlobalChats(): Promise<RecentGlobalUserChat[]> {
    const res = await apiClient.get<RecentGlobalUserChat[] | RecentGlobalUserChatsResponse>(
        '/chats/user/recent',
    );
    const data = res.data;
    if (Array.isArray(data)) return data;
    if (data && Array.isArray((data as RecentGlobalUserChatsResponse).items)) {
        return (data as RecentGlobalUserChatsResponse).items;
    }
    return [];
}

/**
 * Создать или переиспользовать глобальный direct user chat.
 * POST /api/chats/user
 * @param targetUserId - Идентификатор собеседника
 * @returns Нормализованные данные чата
 */
export async function ensureGlobalDirectChat(
    targetUserId: string,
): Promise<DMConversation> {
    const res = await apiClient.post<EnsureDirectUserChatResponse>(
        '/chats/user',
        { target_user_id: targetUserId },
    );
    return toConversation(res.data);
}

/**
 * Справочник участников проекта (включая текущего пользователя).
 * GET /api/projects/{projectId}/users?query=...&limit=...
 * @param projectId - Идентификатор проекта
 * @param query - Строка поиска
 * @param limit - Максимальное количество результатов
 * @returns Массив участников проекта
 */
export async function listProjectUsers(
    projectId: string,
    query: string,
    limit = 20,
): Promise<UserChatParticipant[]> {
    const res = await apiClient.get<UserChatParticipant[] | { items: UserChatParticipant[] }>(
        `/projects/${projectId}/users`,
        { params: { query, limit } },
    );
    const data = res.data;
    if (Array.isArray(data)) return data;
    if (data && Array.isArray((data as { items?: UserChatParticipant[] }).items)) {
        return (data as { items: UserChatParticipant[] }).items;
    }
    return [];
}

/**
 * Создать или переиспользовать project-scoped direct user chat.
 * POST /api/projects/{projectId}/user-chats/direct
 * Backend для project-scoped direct chat ожидает поле user_id (не target_user_id).
 * @param projectId - Идентификатор проекта
 * @param targetUserId - Идентификатор собеседника
 * @returns Нормализованные данные чата
 */
export async function ensureProjectDirectChat(
    projectId: string,
    targetUserId: string,
): Promise<DMConversation> {
    const res = await apiClient.post<EnsureDirectUserChatResponse>(
        `/projects/${projectId}/user-chats/direct`,
        { user_id: targetUserId },
    );
    return toConversation(res.data);
}

/**
 * Получить глобальный self-invite текущего пользователя.
 * GET /api/chats/user/self-invite
 * @returns Данные для построения invite-ссылки и QR
 */
export async function getGlobalSelfInvite(): Promise<UserChatSelfInviteResponse> {
    const res = await apiClient.get<UserChatSelfInviteResponse>(
        '/chats/user/self-invite',
    );
    return res.data;
}

/**
 * Получить project-scoped self-invite текущего пользователя.
 * GET /api/projects/{projectId}/user-chats/self-invite
 * @param projectId - Идентификатор проекта
 * @returns Данные для построения invite-ссылки и QR
 */
export async function getProjectSelfInvite(
    projectId: string,
): Promise<UserChatSelfInviteResponse> {
    const res = await apiClient.get<UserChatSelfInviteResponse>(
        `/projects/${projectId}/user-chats/self-invite`,
    );
    return res.data;
}

/**
 * Resolve глобального friend-invite: открывает или переиспользует DM.
 * POST /api/chats/user/invitations/resolve
 * @param userId - Идентификатор target пользователя из invite-ссылки
 * @returns Нормализованные данные открытого чата
 */
export async function resolveGlobalInvite(userId: string): Promise<DMConversation> {
    const res = await apiClient.post<EnsureDirectUserChatResponse>(
        '/chats/user/invitations/resolve',
        { user_id: userId },
    );
    return toConversation(res.data);
}

/**
 * Resolve project-scoped friend-invite: открывает или переиспользует DM в контексте проекта.
 * POST /api/projects/{projectId}/user-chats/invitations/resolve
 * @param projectId - Идентификатор проекта
 * @param userId - Идентификатор target пользователя из invite-ссылки
 * @returns Нормализованные данные открытого чата
 */
export async function resolveProjectInvite(
    projectId: string,
    userId: string,
): Promise<DMConversation> {
    const res = await apiClient.post<EnsureDirectUserChatResponse>(
        `/projects/${projectId}/user-chats/invitations/resolve`,
        { user_id: userId },
    );
    return toConversation(res.data);
}
