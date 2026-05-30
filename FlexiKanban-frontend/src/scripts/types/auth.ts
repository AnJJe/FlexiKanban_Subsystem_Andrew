/**
 * @module TypesAuth
 * @description Набор типов и интерфейсов соответствующей части приложения.
 */

/** Полный профиль пользователя (UserProfileResponse) */
export interface UserProfile {
    /** Уникальный идентификатор сущности. */
    id: string;
    /** Email, связанный с сущностью. */
    email: string;
    /** Отображаемое имя (backend: name) */
    name?: string;
    /** URL аватара (backend: avatarUrl) */
    avatarUrl?: string;
    /** Аккаунт активен */
    enable?: boolean;
    /** Аккаунт заблокирован */
    locked?: boolean;
    /** Признак завершения игрового сценария пользователя. */
    endedGame?: boolean;
    /** Флаг включенного безопасного режима. */
    safeMode?: boolean;
    /** Флаг подписки на маркетинговую рассылку. */
    marketingNewsletterSubscribed?: boolean;
    /** Флаг подписки на техническую (security/operational) рассылку. */
    technicalNewsletterSubscribed?: boolean;
    /** Список ролей, связанных с сущностью. */
    roles?: string[];

    // --- Устаревшие поля (оставлены для обратной совместимости) ---
    /** @deprecated Используй name */
    username?: string;
    /** @deprecated Используй avatarUrl */
    avatar_url?: string;
    /** @deprecated Не поддерживается бэкендом */
    bio?: string;
}

/** Тело запроса для обновления профиля (PUT /api/users/profile/update) */
export interface UpdateUserRequest {
    /** Человекочитаемое имя сущности. */
    name?: string;
    /** Пароль или его новое значение. */
    password?: string;
    /** Флаг включенного безопасного режима. */
    safeMode?: boolean;
    /** Флаг подписки на маркетинговую рассылку. */
    marketingNewsletterSubscribed?: boolean;
    /** Флаг подписки на техническую (security/operational) рассылку. */
    technicalNewsletterSubscribed?: boolean;
}

/** Ответ backend-а при обновлении профиля */
export interface UpdateUserResponse {
    /** Флаг успешности операции. */
    success: boolean;
    /** Текст результата операции. */
    message: string;
    /** Машинно-читаемый код результата. */
    code: string;
    /** Перевыпущенный access token после обновления профиля. */
    accessToken: string | null;
}

/** Тело запроса для регистрации (POST /api/users/register) */
export interface RegisterRequest {
    /** Человекочитаемое имя сущности. */
    name: string;
    /** Email, связанный с сущностью. */
    email: string;
    /** Пароль или его новое значение. */
    password: string;
}

/** Тело запроса для восстановления пароля (POST /api/users/forgot-password) */
export interface ForgotPasswordRequest {
    /** Email, связанный с сущностью. */
    email: string;
}

/** Тело запроса для сброса пароля (POST /api/users/reset-password) */
export interface ResetPasswordRequest {
    /** Токен, используемый в соответствующем сценарии. */
    token: string;
    /** Пароль или его новое значение. */
    password: string;
}

/**
 * Интерфейс LoginResponse.
 */
export interface LoginResponse {
    /** Access token после успешной аутентификации. */
    accessToken?: string;
    /** Токен, используемый в соответствующем сценарии. */
    token?: string;
}

/**
 * Интерфейс RegisterResponse.
 */
export interface RegisterResponse {
    /** Текст сообщения или уведомления. */
    message: string;
}

/**
 * Интерфейс AuthError.
 */
export interface AuthError {
    /** Текст сообщения или уведомления. */
    message: string;
}

/** Одна активная сессия пользователя (GET /api/users/profile/sessions) */
export interface UserSessionResponse {
    /** UUID сессии (идентификатор refresh-токена). */
    id: string;
    /** Дата и время создания сессии. */
    createdAt: string;
    /** Дата и время последнего использования. */
    lastUsedAt: string;
    /** Дата и время истечения сессии. */
    expiresAt: string;
    /** Отображаемая строка клиента (браузер / устройство из User-Agent). */
    client: string;
    /** Является ли сессия текущей (из которой выполнен запрос). */
    current: boolean;
}

/** Ответ на запрос списка активных сессий */
export interface UserSessionsResponse {
    /** Флаг успешности операции. */
    success: boolean;
    /** Текст результата операции. */
    message: string;
    /** Машинно-читаемый код результата. */
    code: string;
    /** Количество активных сессий. */
    activeSessionCount: number;
    /** Максимально допустимое количество сессий. */
    maxActiveSessions: number;
    /** Список активных сессий. */
    sessions: UserSessionResponse[];
}
