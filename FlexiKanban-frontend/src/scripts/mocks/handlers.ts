/**
 * @module MocksHandlers
 * @description Набор HTTP- и WebSocket-моков приложения для режима разработки через MSW.
 */

import { http, HttpResponse, ws, type HttpHandler, type WebSocketHandler } from 'msw';
import { Project } from '../pages/projects/types/project';
import type { UpdateUserRequest, UserProfile, UserSessionResponse } from '../types/auth';
import { Board, BoardTemplate, RecommendBoardTemplatesPayload, RecommendedBoardTemplate } from '../types/board';
import { ProjectFile } from '../types/projectFile';
import { BoardFile } from '../types/boardFile';

// ─── Task Analysis ───
interface MockAnalysisAspect {
    /** Текущее состояние или статус сущности. */
    status?: string;
    /** Числовая оценка. */
    rating?: number;
    /** Текстовый комментарий или пояснение. */
    comment?: string;
}

interface MockTaskAnalysis {
    /** Данные или оценка по модели Kano. */
    kano?: MockAnalysisAspect;
    /** Данные или оценка по модели MoSCoW. */
    moscow?: MockAnalysisAspect;
}

const taskAnalysisStr = localStorage.getItem('mock_task_analysis');
let taskAnalysis: Record<string, MockTaskAnalysis> = {};
try {
    const parsed = taskAnalysisStr ? JSON.parse(taskAnalysisStr) : null;
    if (parsed && typeof parsed === 'object') {
        taskAnalysis = parsed;
    }
} catch (e) {
    console.error('Не удалось разобрать аналитику задач из localStorage', e);
}

const saveTaskAnalysis = () => {
    localStorage.setItem('mock_task_analysis', JSON.stringify(taskAnalysis));
};

const normalizeAnalysisToken = (raw: string) => raw
    .toLowerCase()
    .trim()
    .replace(/['"]/g, '')
    .replace(/[-/\s]+/g, '_')
    .replace(/_+/g, '_')
    .replace(/^_+|_+$/g, '');

const normalizeKanoStatus = (raw: string) => {
    const token = normalizeAnalysisToken(raw);
    switch (token) {
        case 'must_be':
        case 'mustbe':
        case 'basic':
        case 'expected':
            return 'must_be';
        case 'performance':
        case 'one_dimensional':
        case 'onedimensional':
        case 'linear':
            return 'performance';
        case 'attractive':
        case 'delighter':
        case 'excitement':
            return 'attractive';
        case 'indifferent':
        case 'neutral':
            return 'indifferent';
        case 'reverse':
            return 'reverse';
        case 'questionable':
        case 'unknown':
            return 'questionable';
        default:
            throw new Error('invalid_kano_status');
    }
};

const normalizeMoscowStatus = (raw: string) => {
    const token = normalizeAnalysisToken(raw);
    switch (token) {
        case 'must_have':
        case 'must':
        case 'musthave':
            return 'must_have';
        case 'should_have':
        case 'should':
        case 'shouldhave':
            return 'should_have';
        case 'could_have':
        case 'could':
        case 'couldhave':
            return 'could_have';
        case 'wont_have':
        case 'wont':
        case 'wonthave':
        case 'wont_have_for_now':
        case 'not_now':
            return 'wont_have';
        default:
            throw new Error('invalid_moscow_status');
    }
};

const normalizeAnalysisRating = (rating?: number) => {
    if (rating === undefined || rating === null) {
        return undefined;
    }
    if (!Number.isInteger(rating) || rating < 0 || rating > 100) {
        throw new Error('invalid_rating');
    }
    return rating;
};

const normalizeAnalysisComment = (comment?: string) => {
    if (comment === undefined || comment === null) {
        return undefined;
    }
    const trimmed = comment.trim();
    if (trimmed.length > 2000) {
        throw new Error('invalid_comment');
    }
    return trimmed;
};

const resolveAnalysisScope = (
    rootTaskId: string,
    boardId: string,
    extraTaskIds: string[],
    includeSubtasks: boolean
) => {
    const boardTasks = tasks.filter(task => task.board_id === boardId);
    if (!boardTasks.some(task => task.id === rootTaskId)) {
        throw new Error('task_not_found');
    }

    const scopeIds = Array.from(new Set([rootTaskId, ...extraTaskIds.filter(Boolean)]));
    for (const taskId of scopeIds) {
        if (!boardTasks.some(task => task.id === taskId)) {
            throw new Error('task_not_found');
        }
    }

    if (!includeSubtasks) {
        return scopeIds;
    }

    const queue = [...scopeIds];
    const seen = new Set(scopeIds);

    while (queue.length > 0) {
        const currentTaskId = queue.shift();
        if (!currentTaskId) continue;

        for (const task of boardTasks) {
            if (!(task.parent_task_ids ?? []).includes(currentTaskId) || seen.has(task.id)) {
                continue;
            }
            seen.add(task.id);
            scopeIds.push(task.id);
            queue.push(task.id);
        }
    }

    return scopeIds;
};

const buildAnalysisAspect = (aspect?: MockAnalysisAspect) => {
    if (!aspect || (!aspect.status && aspect.rating === undefined && aspect.comment === undefined)) {
        return undefined;
    }

    const quantity = aspect.rating === undefined ? 0 : 1;
    const sum = aspect.rating ?? 0;

    return {
        status: aspect.status,
        rating_average: quantity > 0 ? aspect.rating : undefined,
        rating_quantity: quantity,
        rating_sum: sum,
        comment: aspect.comment,
    };
};

const appendSummary = (
    summary: {
        distribution: Record<string, number>;
        rated_tasks: number;
        rating_quantity: number;
        rating_sum: number;
    },
    aspect?: MockAnalysisAspect
) => {
    if (!aspect) {
        return summary;
    }
    if (aspect.status) {
        summary.distribution[aspect.status] = (summary.distribution[aspect.status] ?? 0) + 1;
    }
    if (aspect.rating !== undefined) {
        summary.rated_tasks += 1;
        summary.rating_quantity += 1;
        summary.rating_sum += aspect.rating;
    }
    return summary;
};

const finalizeSummary = (summary: {
    distribution: Record<string, number>;
    rated_tasks: number;
    rating_quantity: number;
    rating_sum: number;
}) => ({
    ...summary,
    rating_average: summary.rating_quantity > 0
        ? summary.rating_sum / summary.rating_quantity
        : undefined,
});

const buildAnalysisReport = (
    rootTaskId: string,
    scopeTaskIds: string[],
    includeSubtasks: boolean
) => {
    const kanoSummary = {
        distribution: {} as Record<string, number>,
        rated_tasks: 0,
        rating_quantity: 0,
        rating_sum: 0,
    };
    const moscowSummary = {
        distribution: {} as Record<string, number>,
        rated_tasks: 0,
        rating_quantity: 0,
        rating_sum: 0,
    };

    const snapshots = scopeTaskIds.map(taskId => {
        const analysis = taskAnalysis[taskId] ?? {};
        appendSummary(kanoSummary, analysis.kano);
        appendSummary(moscowSummary, analysis.moscow);

        return {
            task_id: taskId,
            kano: buildAnalysisAspect(analysis.kano),
            moscow: buildAnalysisAspect(analysis.moscow),
        };
    });

    return {
        root_task_id: rootTaskId,
        include_subtasks: includeSubtasks,
        scope_task_ids: scopeTaskIds,
        tasks: snapshots,
        kano_summary: finalizeSummary(kanoSummary),
        moscow_summary: finalizeSummary(moscowSummary),
    };
};

// ─── Сообщения чата (формат messageResponse из swagger) ───
interface MockChatAttachment {
    /** Уникальный идентификатор вложения. */
    id: string;
    /** Тип вложения. */
    kind?: string;
    /** Имя файла. */
    file_name?: string;
    /** URL скачивания/предпросмотра. */
    url?: string;
    /** MIME-тип файла. */
    content_type?: string;
    /** Размер файла в байтах. */
    size_bytes?: number;
    /** Псевдо-контрольная сумма. */
    sha256?: string;
    /** Нужно ли скрывать изображение до подтверждения пользователя. */
    needs_blur?: boolean;
    /** Ожидает ли изображение завершения модерации. */
    moderation_pending?: boolean;
}

interface MockChatMessage {
    /** Уникальный идентификатор сущности. */
    id: string;
    /** Идентификатор связанного чата. */
    chat_id?: string;
    /** Тип чата. */
    chat_type?: string;
    /** Текстовое содержимое сущности. */
    content?: string;
    /** Дата и время последнего редактирования. */
    edited_at?: string;
    /** Дата и время создания сущности. */
    created_at?: string;
    /** Данные отправителя сообщения. */
    sender?: {
        /** Идентификатор пользователя, связанного с сущностью. */
        user_id: string;
        /** Отображаемое имя пользователя. */
        display_name: string;
        /** URL аватара пользователя в legacy-формате. */
        avatar_url?: string;
        /** Роль пользователя в соответствующем контексте. */
        role?: string;
    };
    /** Прикреплённые к сообщению вложения. */
    attachments?: MockChatAttachment[];
}

interface MockStoredChatAttachment {
    /** Исходный файл вложения. */
    file: File;
    /** Метаданные вложения. */
    attachment: MockChatAttachment;
}

// Сидовое чат-вложение для проверки блюра изображений в DM-моках.
const MOCK_ANNA_CHAT_ID = 'dm-u2';
const MOCK_BLURRED_CHAT_IMAGE_ID = 'att-dm-blur-sample';
const MOCK_BLURRED_CHAT_IMAGE_FILE_NAME = 'moderated-preview.svg';
const MOCK_BLURRED_CHAT_IMAGE_STORAGE_NAME = `${MOCK_BLURRED_CHAT_IMAGE_ID}_${MOCK_BLURRED_CHAT_IMAGE_FILE_NAME}`;
const MOCK_BLURRED_CHAT_IMAGE_URL = `/api/v1/chats/user/${MOCK_ANNA_CHAT_ID}/attachments/${MOCK_BLURRED_CHAT_IMAGE_STORAGE_NAME}`;
const MOCK_BLURRED_CHAT_IMAGE_SVG = `
<svg xmlns="http://www.w3.org/2000/svg" width="960" height="540" viewBox="0 0 960 540">
  <defs>
    <linearGradient id="bg" x1="0" y1="0" x2="1" y2="1">
      <stop offset="0" stop-color="#355c7d"/>
      <stop offset="0.5" stop-color="#6c5b7b"/>
      <stop offset="1" stop-color="#c06c84"/>
    </linearGradient>
  </defs>
  <rect width="960" height="540" fill="url(#bg)"/>
  <circle cx="250" cy="190" r="86" fill="#f8d49d" opacity="0.78"/>
  <rect x="342" y="132" width="360" height="276" rx="32" fill="#ffffff" opacity="0.22"/>
  <path d="M390 350l86-92 74 72 56-60 88 80z" fill="#ffffff" opacity="0.5"/>
</svg>
`.trim();
const MOCK_BLURRED_CHAT_ATTACHMENT: MockChatAttachment = {
    id: MOCK_BLURRED_CHAT_IMAGE_ID,
    kind: 'image',
    file_name: MOCK_BLURRED_CHAT_IMAGE_FILE_NAME,
    url: MOCK_BLURRED_CHAT_IMAGE_URL,
    content_type: 'image/svg+xml',
    size_bytes: MOCK_BLURRED_CHAT_IMAGE_SVG.length,
    sha256: `mock-${MOCK_BLURRED_CHAT_IMAGE_ID}`,
    needs_blur: true,
    moderation_pending: false,
};

/**
 * Строит стабильный id глобального DM по id пользователя.
 * @param userId - Идентификатор собеседника
 * @returns Идентификатор мок-чата
 */
const buildMockGlobalUserChatId = (userId: string): string =>
    userId.startsWith('u-') ? `dm-u${userId.slice(2)}` : `dm-${userId}`;

/**
 * Нормализует ключ чатового хранилища, сохраняя совместимость со старыми DM-id.
 * @param chatType - Тип чата
 * @param chatId - Идентификатор чата из запроса
 * @returns Ключ для `mockChatStore`
 */
const buildMockChatStoreKey = (chatType: string, chatId: string): string => {
    if (chatType === 'user' && chatId.startsWith('u-')) {
        return `user:${buildMockGlobalUserChatId(chatId)}`;
    }

    if (chatType === 'user' && /^dm-u-\d+$/.test(chatId)) {
        return `user:${chatId.replace('dm-u-', 'dm-u')}`;
    }

    return `${chatType}:${chatId}`;
};

/**
 * Создает начальные сообщения мок-чатов.
 * @returns Словарь сообщений по ключу chatType:chatId
 */
const createInitialMockChatStore = (): Record<string, MockChatMessage[]> => ({
    'kanban:b-1': [
        { id: 'msg-1', chat_id: 'b-1', chat_type: 'kanban', content: 'Привет! Колонку "Ревью" нужно переименовать?', created_at: '2026-02-13T09:00:00Z', sender: { user_id: 'u-2', display_name: 'Анна К.', avatar_url: 'https://i.pravatar.cc/80?img=5', role: 'member' } },
        { id: 'msg-2', chat_id: 'b-1', chat_type: 'kanban', content: 'Да, давай назовём "Код-ревью"', created_at: '2026-02-13T09:02:00Z', sender: { user_id: 'u-1', display_name: 'Вы', avatar_url: 'https://i.pravatar.cc/80?img=12', role: 'member' } },
        { id: 'msg-3', chat_id: 'b-1', chat_type: 'kanban', content: 'Готово, обновила!', created_at: '2026-02-13T09:05:00Z', sender: { user_id: 'u-2', display_name: 'Анна К.', avatar_url: 'https://i.pravatar.cc/80?img=5', role: 'member' } },
        { id: 'msg-4', chat_id: 'b-1', chat_type: 'kanban', content: 'А задачу по CI/CD кто возьмёт?', created_at: '2026-02-13T09:10:00Z', sender: { user_id: 'u-3', display_name: 'Максим Д.', avatar_url: 'https://i.pravatar.cc/80?img=68', role: 'member' } },
        { id: 'msg-5', chat_id: 'b-1', chat_type: 'kanban', content: 'Я возьму, уже начал смотреть', created_at: '2026-02-13T09:12:00Z', sender: { user_id: 'u-1', display_name: 'Вы', avatar_url: 'https://i.pravatar.cc/80?img=12', role: 'member' } },
        { id: 'msg-6', chat_id: 'b-1', chat_type: 'kanban', content: 'Отлично! Если нужна помощь — пиши', created_at: '2026-02-13T09:15:00Z', sender: { user_id: 'u-3', display_name: 'Максим Д.', avatar_url: 'https://i.pravatar.cc/80?img=68', role: 'member' } },
        { id: 'msg-7', chat_id: 'b-1', chat_type: 'kanban', content: 'Кстати, дедлайн по этому спринту — пятница', created_at: '2026-02-13T09:20:00Z', sender: { user_id: 'u-2', display_name: 'Анна К.', avatar_url: 'https://i.pravatar.cc/80?img=5', role: 'member' } },
    ],
    'project:p-1': [
        { id: 'pmsg-1', chat_id: 'p-1', chat_type: 'project', content: 'Всем привет! Обновил структуру проекта', created_at: '2026-02-12T10:00:00Z', sender: { user_id: 'u-1', display_name: 'Вы', avatar_url: 'https://i.pravatar.cc/80?img=12', role: 'member' } },
        { id: 'pmsg-2', chat_id: 'p-1', chat_type: 'project', content: 'Отлично, давно пора было!', created_at: '2026-02-12T10:05:00Z', sender: { user_id: 'u-2', display_name: 'Анна К.', avatar_url: 'https://i.pravatar.cc/80?img=5', role: 'member' } },
        { id: 'pmsg-3', chat_id: 'p-1', chat_type: 'project', content: 'Когда планируем релиз?', created_at: '2026-02-12T10:10:00Z', sender: { user_id: 'u-3', display_name: 'Максим Д.', avatar_url: 'https://i.pravatar.cc/80?img=68', role: 'member' } },
    ],
    [`user:${MOCK_ANNA_CHAT_ID}`]: [
        { id: 'dm-1', chat_id: MOCK_ANNA_CHAT_ID, chat_type: 'user', content: 'Привет, можешь посмотреть мой PR?', created_at: '2026-02-13T11:00:00Z', sender: { user_id: 'u-2', display_name: 'Анна К.', avatar_url: 'https://i.pravatar.cc/80?img=5', role: 'member' } },
        { id: 'dm-2', chat_id: MOCK_ANNA_CHAT_ID, chat_type: 'user', content: 'Да, сейчас гляну!', created_at: '2026-02-13T11:02:00Z', sender: { user_id: 'u-1', display_name: 'Вы', avatar_url: 'https://i.pravatar.cc/80?img=12', role: 'member' } },
        { id: 'dm-3', chat_id: MOCK_ANNA_CHAT_ID, chat_type: 'user', content: 'Готово, обновила!', created_at: '2026-02-13T11:15:00Z', sender: { user_id: 'u-2', display_name: 'Анна К.', avatar_url: 'https://i.pravatar.cc/80?img=5', role: 'member' } },
        {
            id: 'dm-blur-1',
            chat_id: MOCK_ANNA_CHAT_ID,
            chat_type: 'user',
            content: 'Пример картинки, которую нужно раскрыть вручную.',
            created_at: '2026-02-13T11:18:00Z',
            sender: { user_id: 'u-2', display_name: 'Анна К.', avatar_url: 'https://i.pravatar.cc/80?img=5', role: 'member' },
            attachments: [MOCK_BLURRED_CHAT_ATTACHMENT],
        },
    ],
    [`user:${buildMockGlobalUserChatId('u-3')}`]: [
        { id: 'dm-4', chat_id: buildMockGlobalUserChatId('u-3'), chat_type: 'user', content: 'Привет! Как дела с задачей?', created_at: '2026-02-13T14:00:00Z', sender: { user_id: 'u-3', display_name: 'Максим Д.', avatar_url: 'https://i.pravatar.cc/80?img=68', role: 'member' } },
        { id: 'dm-5', chat_id: buildMockGlobalUserChatId('u-3'), chat_type: 'user', content: 'Почти готово, осталось тесты написать', created_at: '2026-02-13T14:05:00Z', sender: { user_id: 'u-1', display_name: 'Вы', avatar_url: 'https://i.pravatar.cc/80?img=12', role: 'member' } },
        { id: 'dm-6', chat_id: buildMockGlobalUserChatId('u-3'), chat_type: 'user', content: 'Отлично! Если нужна помощь — пиши', created_at: '2026-02-13T14:10:00Z', sender: { user_id: 'u-3', display_name: 'Максим Д.', avatar_url: 'https://i.pravatar.cc/80?img=68', role: 'member' } },
    ],
});

// Хранилище сообщений по ключу chatType:chatId
let mockChatStore: Record<string, MockChatMessage[]> = createInitialMockChatStore();

// Хранилище бинарных данных чатовых вложений по ключу chatType:chatId:storageName
const mockChatAttachmentStore: Record<string, MockStoredChatAttachment> = {};

const getChatMessages = (chatType: string, chatId: string): MockChatMessage[] => {
    const key = buildMockChatStoreKey(chatType, chatId);
    if (!mockChatStore[key]) {
        mockChatStore[key] = [];
    }
    return mockChatStore[key];
};

const buildMockChatAttachmentKey = (chatType: string, chatId: string, storageName: string): string =>
    `${buildMockChatStoreKey(chatType, chatId)}:${storageName}`;

/**
 * Наполняет бинарное хранилище сидовым изображением для блюра в чатах.
 */
const seedMockChatAttachmentStore = () => {
    const file = new File([MOCK_BLURRED_CHAT_IMAGE_SVG], MOCK_BLURRED_CHAT_IMAGE_FILE_NAME, {
        type: 'image/svg+xml',
    });

    mockChatAttachmentStore[buildMockChatAttachmentKey('user', MOCK_ANNA_CHAT_ID, MOCK_BLURRED_CHAT_IMAGE_STORAGE_NAME)] = {
        file,
        attachment: MOCK_BLURRED_CHAT_ATTACHMENT,
    };
};

seedMockChatAttachmentStore();

const sanitizeMockChatAttachmentName = (fileName: string): string => {
    const normalizedName = fileName.trim().replace(/[^a-zA-Z0-9._-]+/g, '_').replace(/^_+|_+$/g, '');
    return normalizedName || 'attachment.bin';
};

/**
 * Определяет, должен ли загружаемый через MSW файл получить флаг блюра.
 * @param file - Файл, выбранный пользователем в чат-композере
 * @returns `true`, если имя image-файла содержит маркер `blur` или `moderated`
 */
const shouldMockChatAttachmentNeedBlur = (file: File): boolean => {
    const normalizedFileName = file.name.toLowerCase();
    return file.type.startsWith('image/')
        && (normalizedFileName.includes('blur') || normalizedFileName.includes('moderated'));
};

const buildMockChatAttachments = (chatType: string, chatId: string, files: File[]): MockChatAttachment[] =>
    files.map((file, index) => {
        const attachmentId = `att-${Date.now()}-${index}-${Math.random().toString(36).slice(2, 8)}`;
        const safeFileName = sanitizeMockChatAttachmentName(file.name || `attachment-${index + 1}`);
        const storageName = `${attachmentId}_${safeFileName}`;
        const needsBlur = shouldMockChatAttachmentNeedBlur(file);
        const attachment: MockChatAttachment = {
            id: attachmentId,
            kind: file.type.startsWith('image/') ? 'image' : 'file',
            file_name: file.name || safeFileName,
            url: `/api/v1/chats/${chatType}/${chatId}/attachments/${storageName}`,
            content_type: file.type || 'application/octet-stream',
            size_bytes: file.size,
            sha256: `mock-${attachmentId}`,
            needs_blur: needsBlur || undefined,
            moderation_pending: needsBlur ? false : undefined,
        };

        mockChatAttachmentStore[buildMockChatAttachmentKey(chatType, chatId, storageName)] = {
            file,
            attachment,
        };

        return attachment;
    });

// Начальные мок-данные (соответствует UserProfileResponse из user-service-swagger.json)
let mockUser: UserProfile = {
    id: 'u-1',
    email: 'user@example.com',
    name: 'Test User',
    avatarUrl: undefined,
    enable: true,
    locked: false,
    safeMode: false,
    marketingNewsletterSubscribed: false,
    technicalNewsletterSubscribed: false,
    roles: ['ROLE_USER'],
    // legacy fields для обратной совместимости
    username: 'testuser',
    bio: 'Software Developer',
};

// Храним "отправленные" токены сброса пароля (для мока)
const mockResetTokens = new Set<string>();

/**
 * Проверяет пароль по тем же базовым правилам, что и user-service.
 * @param password - Проверяемый пароль
 * @returns Текст ошибки или `undefined`, если пароль валиден
 */
const validateMockPassword = (password?: string): string | undefined => {
    if (!password || password.length < 8 || password.length > 100) {
        return 'Пароль должен быть от 8 до 100 символов';
    }

    if (!/[A-ZА-ЯЁ]/.test(password)) {
        return 'Пароль должен содержать хотя бы одну заглавную букву';
    }

    if (!/[0-9]/.test(password)) {
        return 'Пароль должен содержать хотя бы одну цифру';
    }

    if (!/[a-zа-яё]/.test(password)) {
        return 'Пароль должен содержать хотя бы одну строчную букву';
    }

    return undefined;
};

/**
 * Валидирует частичный payload обновления профиля в MSW.
 * @param payload - Частичное тело запроса profile update
 * @returns Текст ошибки или `undefined`, если payload валиден
 */
const validateMockProfileUpdate = (payload: Partial<UpdateUserRequest>): string | undefined => {
    if (payload.name != null) {
        if (!payload.name.trim()) {
            return 'Имя не может быть пустым';
        }

        if (payload.name.length < 2 || payload.name.length > 50) {
            return 'Имя должно быть от 2 до 50 символов';
        }

        if (!/^[a-zA-Zа-яА-ЯёЁ0-9_\-\s]+$/.test(payload.name)) {
            return 'Имя содержит недопустимые символы';
        }
    }

    if (payload.password != null) {
        return validateMockPassword(payload.password);
    }

    return undefined;
};

/**
 * Применяет поддерживаемые поля profile update, не сохраняя пароль в мок-профиле.
 * @param payload - Частичное тело запроса profile update
 */
const applyMockProfileUpdate = (payload: Partial<UpdateUserRequest>) => {
    if (payload.name != null) {
        mockUser.name = payload.name;
    }

    if (payload.safeMode != null) {
        mockUser.safeMode = payload.safeMode;
    }

    if (payload.marketingNewsletterSubscribed != null) {
        mockUser.marketingNewsletterSubscribed = payload.marketingNewsletterSubscribed;
    }

    if (payload.technicalNewsletterSubscribed != null) {
        mockUser.technicalNewsletterSubscribed = payload.technicalNewsletterSubscribed;
    }
};

// --- Мок-сессии (в памяти, не персистируются) ---
let mockSessions: UserSessionResponse[] = [
    {
        id: 'sess-current-001',
        createdAt: new Date(Date.now() - 2 * 60 * 60 * 1000).toISOString(),
        lastUsedAt: new Date().toISOString(),
        expiresAt: new Date(Date.now() + 14 * 24 * 60 * 60 * 1000).toISOString(),
        client: 'Chrome 124 / Windows 11',
        current: true,
    },
    {
        id: 'sess-mobile-002',
        createdAt: new Date(Date.now() - 3 * 24 * 60 * 60 * 1000).toISOString(),
        lastUsedAt: new Date(Date.now() - 1 * 24 * 60 * 60 * 1000).toISOString(),
        expiresAt: new Date(Date.now() + 11 * 24 * 60 * 60 * 1000).toISOString(),
        client: 'Mobile Safari 17 / iPhone iOS 17',
        current: false,
    },
    {
        id: 'sess-laptop-003',
        createdAt: new Date(Date.now() - 7 * 24 * 60 * 60 * 1000).toISOString(),
        lastUsedAt: new Date(Date.now() - 5 * 24 * 60 * 60 * 1000).toISOString(),
        expiresAt: new Date(Date.now() + 7 * 24 * 60 * 60 * 1000).toISOString(),
        client: 'Firefox 125 / Linux',
        current: false,
    },
];

// --- Данные досок ---
const initialBoards: Board[] = [
    {
        id: 'b-1',
        title: 'Kanban Board',
        project_id: 'p-1',
        position: 0,
        is_deleted: false,
        board_type: 'kanban',
        status: { name: 'Active' }
    },
    {
        id: 'b-2',
        title: 'Retrospective',
        project_id: 'p-1',
        position: 1,
        is_deleted: false,
        board_type: 'kanban',
        status: { name: 'Active' }
    }
];

const boardsStr = localStorage.getItem('mock_boards');
let boards: Board[] = initialBoards;
try {
    const parsed = boardsStr ? JSON.parse(boardsStr) : null;
    if (Array.isArray(parsed) && parsed.length > 0) {
        boards = parsed;
    }
} catch (e) {
    console.error('Не удалось разобрать доски из localStorage', e);
}

const saveBoards = () => {
    localStorage.setItem('mock_boards', JSON.stringify(boards));
};

const initialBoardTemplates: BoardTemplate[] = [
    {
        id: 'tpl-kanban-basic',
        author_id: 'u-1',
        name: 'Базовый Kanban',
        description: 'Универсальная доска для повседневной командной работы и обычного потока задач.',
        structure: {
            title: 'Kanban Board',
            comment: 'Классическая доска со стандартным потоком задач.',
            board_type: 'kanban',
            status: {
                type: 'kanban',
                workflow: 'basic',
                review_required: true,
            },
            board_style: {
                density: 'comfortable',
                swimlanes: false,
            },
            personal_style: {
                theme: 'default',
                accent: 'teal',
            },
            project_architecture_layers: ['frontend'],
        },
    },
    {
        id: 'tpl-scrum-sprint',
        author_id: 'u-1',
        name: 'Scrum Sprint',
        description: 'Шаблон для планирования и ведения спринта с фокусом на релизный цикл.',
        structure: {
            title: 'Sprint Board',
            comment: 'Планирование спринта, ежедневный контроль и завершение задач.',
            board_type: 'scrum',
            status: {
                type: 'scrum',
                sprint: 'current',
                burndown: true,
            },
            board_style: {
                sprint_focus: true,
                velocity: 'tracked',
            },
            personal_style: {
                theme: 'contrast',
            },
            project_architecture_layers: ['frontend', 'backend'],
        },
    },
    {
        id: 'tpl-bug-triage',
        author_id: 'u-2',
        name: 'Bug Triage',
        description: 'Шаблон для сортировки дефектов, приоритизации и передачи в работу.',
        structure: {
            title: 'Bug Triage',
            comment: 'Разбор багов, подтверждение воспроизведения и приоритизация.',
            board_type: 'kanban',
            status: {
                type: 'kanban',
                severity: 'high',
                reproduction: 'required',
            },
            board_style: {
                highlight_bugs: true,
            },
            personal_style: {
                theme: 'warm',
            },
            project_architecture_layers: ['backend', 'qa'],
        },
    },
    {
        id: 'tpl-release-timeline',
        author_id: 'u-3',
        name: 'Release Timeline',
        description: 'Шаблон для дорожной карты релиза и контроля ключевых вех.',
        structure: {
            title: 'Release Timeline',
            comment: 'Вехи релиза, согласования и контроль готовности.',
            board_type: 'timeline',
            status: {
                type: 'timeline',
                milestone: 'planned',
                release_gate: true,
            },
            board_style: {
                roadmap: true,
                compact_headers: true,
            },
            personal_style: {
                theme: 'ocean',
            },
            project_architecture_layers: ['backend', 'infra'],
        },
    },
];

const boardTemplatesStr = localStorage.getItem('mock_board_templates');
let boardTemplates: BoardTemplate[] = [...initialBoardTemplates];
try {
    const parsed = boardTemplatesStr ? JSON.parse(boardTemplatesStr) : null;
    if (Array.isArray(parsed) && parsed.length > 0) {
        boardTemplates = parsed;
    }
} catch (e) {
    console.error('Не удалось разобрать шаблоны досок из localStorage', e);
}

const normalizeTemplateSignal = (value?: string) => {
    return (value ?? '').trim().toLowerCase();
};

const extractTemplateBoardType = (template: BoardTemplate) => {
    const rawType = template.structure?.board_type;
    return typeof rawType === 'string' ? rawType.trim() : '';
};

const extractTemplateRecordKeys = (value?: Record<string, unknown>) => {
    return Object.keys(value ?? {}).map(key => key.toLowerCase());
};

const buildTemplateSearchText = (template: BoardTemplate) => {
    return [
        template.name,
        template.description,
        typeof template.structure?.title === 'string' ? template.structure.title : '',
        typeof template.structure?.comment === 'string' ? template.structure.comment : '',
        extractTemplateBoardType(template),
    ]
        .filter(Boolean)
        .join(' ')
        .toLowerCase();
};

const intersectTemplateSignals = (left: string[], right: string[]) => {
    const rightSet = new Set(right);
    return left.filter(item => rightSet.has(item));
};

const buildRecommendedBoardTemplates = (
    projectId: string,
    payload: RecommendBoardTemplatesPayload
): RecommendedBoardTemplate[] => {
    const normalizedTitle = normalizeTemplateSignal(payload.title);
    const normalizedComment = normalizeTemplateSignal(payload.comment);
    const normalizedBoardType = normalizeTemplateSignal(payload.board_type) || 'kanban';
    const draftStatusKeys = Object.keys(payload.status ?? {})
        .map(key => key.toLowerCase())
        .concat('type');
    const draftBoardStyleKeys = Object.keys(payload.board_style ?? {}).map(key => key.toLowerCase());
    const draftPersonalStyleKeys = Object.keys(payload.personal_style ?? {}).map(key => key.toLowerCase());
    const projectSignals = projectId === 'p-1'
        ? ['frontend', 'backend']
        : [];

    return [...boardTemplates]
        .map((template) => {
            const templateBoardType = normalizeTemplateSignal(extractTemplateBoardType(template));
            const templateStatusKeys = extractTemplateRecordKeys(template.structure?.status);
            const templateBoardStyleKeys = extractTemplateRecordKeys(template.structure?.board_style);
            const templatePersonalStyleKeys = extractTemplateRecordKeys(template.structure?.personal_style);
            const templateProjectSignals = (template.structure?.project_architecture_layers ?? [])
                .map(item => item.toLowerCase());
            const templateText = buildTemplateSearchText(template);
            const matchedBoardTypes = normalizedBoardType && templateBoardType === normalizedBoardType
                ? [templateBoardType]
                : [];
            const matchedStatusKeys = intersectTemplateSignals(
                Array.from(new Set(draftStatusKeys)),
                templateStatusKeys,
            );
            const matchedBoardStyleKeys = intersectTemplateSignals(draftBoardStyleKeys, templateBoardStyleKeys);
            const matchedPersonalStyleKeys = intersectTemplateSignals(draftPersonalStyleKeys, templatePersonalStyleKeys);
            const matchedProjectSignals = intersectTemplateSignals(projectSignals, templateProjectSignals);

            let score = 0;

            if (matchedBoardTypes.length > 0) {
                score += 28;
            }
            score += matchedStatusKeys.length * 8;
            score += matchedBoardStyleKeys.length * 6;
            score += matchedPersonalStyleKeys.length * 4;
            score += matchedProjectSignals.length * 5;

            // Имитируем текстовые сигналы backend-рекомендаций по имени, описанию и типу.
            if (normalizedTitle && templateText.includes(normalizedTitle)) {
                score += 18;
            }
            if (normalizedComment && templateText.includes(normalizedComment)) {
                score += 12;
            }
            if (!normalizedTitle && !normalizedComment && matchedBoardTypes.length === 0) {
                score += templateProjectSignals.length > 0 ? 6 : 2;
            }

            return {
                template,
                score: Math.min(score, 100),
                matched_board_types: matchedBoardTypes,
                matched_status_keys: matchedStatusKeys,
                matched_board_style_keys: matchedBoardStyleKeys,
                matched_personal_style_keys: matchedPersonalStyleKeys,
                matched_project_signals: matchedProjectSignals,
            } satisfies RecommendedBoardTemplate;
        })
        .sort((left, right) => {
            if (right.score !== left.score) {
                return right.score - left.score;
            }
            return left.template?.name.localeCompare(right.template?.name ?? '') ?? 0;
        });
};


// --- Файлы проектов ---
const initialFiles: ProjectFile[] = [
    {
        id: 'f-1',
        file_name: 'Requirements.pdf',
        project_id: 'p-1',
        uploaded_at: new Date().toISOString(),
        file_type: 'application/pdf',
        file_url: '#'
    },
    {
        id: 'f-2',
        file_name: 'Design.fig',
        project_id: 'p-1',
        uploaded_at: new Date().toISOString(),
        file_type: 'application/octet-stream',
        file_url: '#'
    }
];

const filesStr = localStorage.getItem('mock_files');
let files: (ProjectFile | BoardFile)[] = initialFiles;
try {
    const parsed = filesStr ? JSON.parse(filesStr) : null;
    if (Array.isArray(parsed) && parsed.length > 0) {
        files = parsed;
    }
} catch (e) {
    console.error('Не удалось разобрать файлы из localStorage', e);
}

const saveFiles = () => {
    localStorage.setItem('mock_files', JSON.stringify(files));
};

const isBoardFile = (file: ProjectFile | BoardFile): file is BoardFile => 'board_id' in file;


// --- Данные колонок и задач ---
interface MockColumn {
    /** Уникальный идентификатор сущности. */
    id: string;
    /** Идентификатор связанной доски. */
    board_id: string;
    /** Заголовок или название сущности. */
    title: string;
    /** Цветовое представление сущности. */
    color?: Record<string, unknown>;
    /** Позиция элемента в отсортированном списке. */
    position: number;
    /** Текстовый комментарий или пояснение. */
    comment?: string;
    /** Текущее состояние или статус сущности. */
    status?: Record<string, unknown>;
}

interface MockTask {
    /** Уникальный идентификатор сущности. */
    id: string;
    /** Идентификатор связанной доски. */
    board_id: string;
    /** Идентификатор связанной колонки. */
    column_id: string;
    /** Заголовок или название сущности. */
    title: string;
    /** Текстовое описание сущности. */
    description?: string;
    /** Позиция элемента в отсортированном списке. */
    position: number;
    /** Приоритет сущности. */
    priority?: string;
    /** Оценка сложности. */
    difficulty?: string;
    /** Флаг завершенности сущности. */
    done: boolean;
    /** Флаг добавления в избранное. */
    favorite: boolean;
    /** Значение поля `color_indication`. */
    color_indication?: string;
    /** Список назначенных исполнителей. */
    assignees?: string[];
    /** Дата начала. */
    start_date?: string;
    /** Дата окончания. */
    end_date?: string;
    /** Текстовый комментарий или пояснение. */
    comment?: string;
    /** Список идентификаторов родительских задач. */
    parent_task_ids?: string[];
    /** Идентификатор связанного подпроекта. */
    sub_project_id?: string;
    /** Дата и время создания сущности. */
    created_at?: string;
    /** Дата и время последнего обновления сущности. */
    updated_at?: string;
}

const initialColumns: MockColumn[] = [
    { id: 'col-1', board_id: 'b-1', title: 'Бэклог', color: { hex: '#6366f1' }, position: 0, status: { name: 'backlog' } },
    { id: 'col-2', board_id: 'b-1', title: 'В работе', color: { hex: '#f59e0b' }, position: 1, status: { name: 'in_progress' } },
    { id: 'col-3', board_id: 'b-1', title: 'Ревью', color: { hex: '#8b5cf6' }, position: 2, status: { name: 'review' } },
    { id: 'col-4', board_id: 'b-1', title: 'Готово', color: { hex: '#10b981' }, position: 3, status: { name: 'done' } },
    // Доска b-2 (Ретроспектива)
    { id: 'col-r1', board_id: 'b-2', title: 'Что прошло хорошо', color: { hex: '#22c55e' }, position: 0, status: { name: 'good' } },
    { id: 'col-r2', board_id: 'b-2', title: 'Что можно улучшить', color: { hex: '#f97316' }, position: 1, status: { name: 'improve' } },
    { id: 'col-r3', board_id: 'b-2', title: 'Действия', color: { hex: '#3b82f6' }, position: 2, status: { name: 'actions' } },
];

const initialTasks: MockTask[] = [
    { id: 't-1', board_id: 'b-1', column_id: 'col-1', title: 'Настроить CI/CD пайплайн', description: 'Настроить автоматическую сборку и деплой через GitHub Actions', position: 0, priority: 'high', difficulty: 'hard', done: false, favorite: true, color_indication: '#ef4444', assignees: ['u-1'], start_date: '2026-02-10', end_date: '2026-02-20', created_at: '2026-02-08T10:00:00Z' },
    { id: 't-2', board_id: 'b-1', column_id: 'col-1', title: 'Написать документацию API', description: 'Создать Swagger-документацию для всех эндпоинтов', position: 1, priority: 'medium', done: false, favorite: false, color_indication: '#f59e0b', parent_task_ids: ['t-1'], created_at: '2026-02-08T11:00:00Z' },
    { id: 't-3', board_id: 'b-1', column_id: 'col-1', title: 'Добавить валидацию форм', description: 'Реализовать клиентскую валидацию на всех формах', position: 2, priority: 'low', done: false, favorite: false, parent_task_ids: ['t-1'], created_at: '2026-02-09T09:00:00Z' },
    { id: 't-4', board_id: 'b-1', column_id: 'col-2', title: 'Редизайн главной страницы', description: 'Обновить UI главной страницы согласно новым макетам', position: 0, priority: 'high', difficulty: 'medium', done: false, favorite: true, color_indication: '#3b82f6', assignees: ['u-1'], start_date: '2026-02-11', end_date: '2026-02-15', created_at: '2026-02-07T14:00:00Z' },
    { id: 't-5', board_id: 'b-1', column_id: 'col-2', title: 'Интеграция уведомлений', description: 'Подключить push-уведомления через WebSocket', position: 1, priority: 'medium', done: false, favorite: false, color_indication: '#8b5cf6', parent_task_ids: ['t-4'], created_at: '2026-02-09T16:00:00Z' },
    { id: 't-6', board_id: 'b-1', column_id: 'col-3', title: 'Оптимизация запросов к БД', description: 'Проанализировать и оптимизировать медленные SQL-запросы', position: 0, priority: 'critical', difficulty: 'hard', done: false, favorite: false, color_indication: '#ef4444', start_date: '2026-02-05', end_date: '2026-02-12', created_at: '2026-02-05T08:00:00Z' },
    { id: 't-7', board_id: 'b-1', column_id: 'col-4', title: 'Настройка логирования', description: 'Внедрить структурированное логирование через Winston', position: 0, priority: 'medium', done: true, favorite: false, color_indication: '#10b981', created_at: '2026-02-03T10:00:00Z' },
    { id: 't-8', board_id: 'b-1', column_id: 'col-4', title: 'Создать seed-данные', description: 'Подготовить тестовые данные для локальной разработки', position: 1, priority: 'low', done: true, favorite: false, created_at: '2026-02-02T12:00:00Z' },
    // Доска b-2 (Ретроспектива)
    { id: 't-r1', board_id: 'b-2', column_id: 'col-r1', title: 'Командная коммуникация', position: 0, priority: 'medium', done: false, favorite: false, color_indication: '#22c55e', created_at: '2026-02-10T10:00:00Z' },
    { id: 't-r2', board_id: 'b-2', column_id: 'col-r1', title: 'Быстрое прототипирование', position: 1, priority: 'low', done: false, favorite: false, color_indication: '#22c55e', created_at: '2026-02-10T10:05:00Z' },
    { id: 't-r3', board_id: 'b-2', column_id: 'col-r2', title: 'Код-ревью медленное', position: 0, priority: 'high', done: false, favorite: true, color_indication: '#f97316', created_at: '2026-02-10T10:10:00Z' },
    { id: 't-r4', board_id: 'b-2', column_id: 'col-r2', title: 'Документация отстаёт', position: 1, priority: 'medium', done: false, favorite: false, color_indication: '#f97316', created_at: '2026-02-10T10:15:00Z' },
    { id: 't-r5', board_id: 'b-2', column_id: 'col-r3', title: 'Внедрить автоматические ревью', position: 0, priority: 'high', done: false, favorite: false, color_indication: '#3b82f6', created_at: '2026-02-10T10:20:00Z' },
];

const columnsStr = localStorage.getItem('mock_columns');
let columns: MockColumn[] = [...initialColumns];
try {
    const parsed = columnsStr ? JSON.parse(columnsStr) : null;
    if (Array.isArray(parsed) && parsed.length > 0) {
        columns = parsed;
    }
} catch (e) {
    console.error('Не удалось разобрать колонки из localStorage', e);
}

const saveColumns = () => {
    localStorage.setItem('mock_columns', JSON.stringify(columns));
};

const tasksStr = localStorage.getItem('mock_tasks');
let tasks: MockTask[] = [...initialTasks];
try {
    const parsed = tasksStr ? JSON.parse(tasksStr) : null;
    if (Array.isArray(parsed) && parsed.length > 0) {
        tasks = parsed;
    }
} catch (e) {
    console.error('Не удалось разобрать задачи из localStorage', e);
}

const saveTasks = () => {
    localStorage.setItem('mock_tasks', JSON.stringify(tasks));
};


// Начальные мок-данные проектов
const initialProjects: Project[] = [
    {
        id: 'p-1',
        title: 'Website Redesign',
        favorite: true,
        created_at: new Date().toISOString(),
        owner_id: 'u-1',
        icon: 'https://cdn-icons-png.flaticon.com/512/3214/3214746.png',
    },
    {
        id: 'p-2',
        title: 'Mobile App',
        favorite: false,
        created_at: new Date().toISOString(),
        owner_id: 'u-1',
        icon: 'https://cdn-icons-png.flaticon.com/512/5738/5738031.png',
    },
    {
        id: 'p-3',
        title: 'Marketing Campaign',
        favorite: false,
        created_at: new Date().toISOString(),
        owner_id: 'u-1',
        // Иконка отсутствует — тест запасного отображения
    },
];

const projectsStr = localStorage.getItem('mock_projects');
let projects: Project[] = initialProjects;
try {
    const parsed = projectsStr ? JSON.parse(projectsStr) : null;
    if (Array.isArray(parsed) && parsed.length > 0) {
        projects = parsed;
    }
} catch (e) {
    console.error('Не удалось разобрать проекты из localStorage', e);
}

const saveProjects = () => {
    localStorage.setItem('mock_projects', JSON.stringify(projects));
};

// ─── Task Files ───
interface MockTaskFile {
    /** Уникальный идентификатор сущности. */
    id: string;
    /** Идентификатор связанной задачи. */
    task_id: string;
    /** URL загруженного файла. */
    file_url: string;
    /** MIME-тип или общий тип файла. */
    file_type: string;
    /** Дата и время загрузки файла. */
    uploaded_at: string;
    /** Имя файла для отображения. */
    file_name: string;
}

interface MockSplitTask {
    /** Идентификатор задачи разделения в mock split-сервисе. */
    task_id: string;
    /** Текущий статус обработки. */
    status: 'PENDING' | 'DONE' | 'ERROR';
    /** Исходный текст, отправленный на разделение. */
    original_text: string;
    /** Определённый язык текста. */
    language?: string;
    /** Подготовленные части описания. */
    parts?: string[];
    /** Текст ошибки обработки. */
    error?: string;
}

interface LoginPayload {
    /** Email, связанный с сущностью. */
    email?: string;
    /** Пароль или его новое значение. */
    password?: string;
}

interface RegisterPayload {
    /** Email, связанный с сущностью. */
    email?: string;
    /** Человекочитаемое имя сущности. */
    name?: string;
    /** Пароль или его новое значение. */
    password?: string;
}

interface CreateBoardPayload {
    /** Заголовок или название сущности. */
    title?: string;
    /** Текстовый комментарий или пояснение. */
    comment?: string;
    /** Тип доски. */
    board_type?: string;
    /** Идентификатор используемого шаблона. */
    template_id?: string;
    /** Текущее состояние или статус сущности. */
    status?: Record<string, unknown>;
    /** Персональные настройки отображения. */
    personal_style?: Record<string, unknown>;
}

interface CreateColumnPayload {
    /** Заголовок или название сущности. */
    title?: string;
    /** Цветовое представление сущности. */
    color?: Record<string, unknown>;
    /** Текстовый комментарий или пояснение. */
    comment?: string;
    /** Текущее состояние или статус сущности. */
    status?: Record<string, unknown>;
}

interface TaskSearchPayload {
    /** Идентификатор связанной колонки. */
    column_id?: string;
    /** Список идентификаторов колонок. */
    column_ids?: string[];
    /** Приоритет сущности. */
    priority?: string;
    /** Флаг завершенности сущности. */
    done?: boolean;
    /** Флаг добавления в избранное. */
    favorite?: boolean;
    /** Поисковая строка или фильтрующее значение. */
    query?: string;
    /** Смещение для пагинации. */
    offset?: number;
    /** Максимальное количество элементов в ответе. */
    limit?: number;
}

interface CreateTaskPayload {
    /** Идентификатор связанной колонки. */
    column_id: string;
    /** Заголовок или название сущности. */
    title?: string;
    /** Текстовое описание сущности. */
    description?: string;
    /** Приоритет сущности. */
    priority?: string;
    /** Оценка сложности. */
    difficulty?: string;
    /** Флаг завершенности сущности. */
    done?: boolean;
    /** Флаг добавления в избранное. */
    favorite?: boolean;
    /** Значение поля `color_indication`. */
    color_indication?: string;
    /** Список назначенных исполнителей. */
    assignees?: string[];
    /** Дата начала. */
    start_date?: string;
    /** Дата окончания. */
    end_date?: string;
    /** Текстовый комментарий или пояснение. */
    comment?: string;
}

interface NotificationSettingsPayload extends Record<string, unknown> {
    user_id: string;
}

interface MockUserNotice {
    /** Уникальный идентификатор notice. */
    id: string;
    /** Тип notice. */
    notice_type: string;
    /** Заголовок notice. */
    title: string;
    /** Текст notice. */
    message: string;
    /** Дополнительные данные notice. */
    payload?: Record<string, unknown>;
    /** Дата создания notice. */
    created_at: string;
    /** Дата подтверждения прочтения notice. */
    acknowledged_at?: string | null;
}

const getNotificationScopesKey = (userId: string) => `mock_notif_scopes_${userId}`;
const getNotificationNoticesKey = (userId: string) => `mock_notif_notices_${userId}`;

const getMockScopePreferences = (userId: string): Array<Record<string, unknown>> => {
    const saved = localStorage.getItem(getNotificationScopesKey(userId));
    return saved ? JSON.parse(saved) : [];
};

const getMockNotices = (userId: string): MockUserNotice[] => {
    const saved = localStorage.getItem(getNotificationNoticesKey(userId));

    if (saved) {
        return JSON.parse(saved);
    }

    const now = Date.now();
    const defaults: MockUserNotice[] = [
        {
            id: `notice-${userId}-1`,
            notice_type: 'task_due_soon',
            title: 'Срочная задача',
            message: 'У задачи "Подготовить релиз" скоро истекает срок.',
            payload: { task_id: 'task-1' },
            created_at: new Date(now - 25 * 60 * 1000).toISOString(),
            acknowledged_at: null,
        },
        {
            id: `notice-${userId}-2`,
            notice_type: 'task_overdue',
            title: 'Незакрытая задача',
            message: 'Задача "Проверить backlog" осталась открытой после дедлайна.',
            payload: { task_id: 'task-2' },
            created_at: new Date(now - 3 * 60 * 60 * 1000).toISOString(),
            acknowledged_at: null,
        },
    ];

    localStorage.setItem(getNotificationNoticesKey(userId), JSON.stringify(defaults));
    return defaults;
};

const saveMockNotices = (userId: string, notices: MockUserNotice[]) => {
    localStorage.setItem(getNotificationNoticesKey(userId), JSON.stringify(notices));
};

let taskFileStore: MockTaskFile[] = [];

const saveTaskFiles = () => {
    localStorage.setItem('mock_task_files', JSON.stringify(taskFileStore));
};

try {
    const parsed = localStorage.getItem('mock_task_files');
    if (parsed) taskFileStore = JSON.parse(parsed);
} catch (e) {
    console.error('Не удалось разобрать файлы задач из localStorage', e);
}

const getAccessToken = () => localStorage.getItem('mock_access_token');
const setAccessToken = (token: string) => localStorage.setItem('mock_access_token', token);
const clearAccessToken = () => localStorage.removeItem('mock_access_token');
const mockSplitTasks: Record<string, MockSplitTask> = {};
const MOCK_SPLIT_DELAY_MS = 700;

/**
 * Определяет язык mock-задачи по наличию кириллицы.
 * @param text - Исходное описание задачи
 * @returns Код языка для ответа split-сервиса
 */
const resolveMockSplitLanguage = (text: string): string => (
    /[а-яё]/i.test(text) ? 'ru' : 'en'
);

/**
 * Делит описание на несколько частей для локального MSW-сценария.
 * @param text - Исходное описание задачи
 * @returns Минимум две части, похожие на ответ ML-сервиса
 */
const buildMockSplitParts = (text: string): string[] => {
    const directParts = text
        .split(/(?:[.;\n]+|\s+и\s+)/i)
        .map((part) => part.trim())
        .filter((part) => part.length > 0);

    if (directParts.length >= 2) {
        return directParts;
    }

    const words = text.split(/\s+/).filter(Boolean);
    if (words.length >= 6) {
        const middleIndex = Math.ceil(words.length / 2);
        return [
            words.slice(0, middleIndex).join(' '),
            words.slice(middleIndex).join(' '),
        ];
    }

    return [
        `Подготовить: ${text}`,
        `Проверить результат: ${text}`,
    ];
};

/**
 * Завершает mock split-задачу и отправляет результат подключенным WebSocket-клиентам.
 * @param taskId - Идентификатор mock split-задачи
 */
const completeMockSplitTask = (taskId: string) => {
    const currentTask = mockSplitTasks[taskId];

    if (!currentTask || currentTask.status !== 'PENDING') {
        return;
    }

    const completedTask: MockSplitTask = {
        ...currentTask,
        status: 'DONE',
        language: resolveMockSplitLanguage(currentTask.original_text),
        parts: buildMockSplitParts(currentTask.original_text),
    };

    mockSplitTasks[taskId] = completedTask;
    splitTaskWs.broadcast(JSON.stringify(completedTask));
};

/**
 * Публичный экспорт handlers.
 */
export const handlers: Array<HttpHandler | WebSocketHandler> = [
    // --- Хендлеры аутентификации ---

    // POST /api/users/auth/login
    http.post('*/api/users/auth/login', async ({ request }) => {
        const body = await request.json() as LoginPayload;
        if (body.email === 'user@example.com' && body.password === 'password') {
            const token = 'mock-jwt-token-' + Date.now();
            setAccessToken(token);
            return HttpResponse.json({ accessToken: token });
        }
        if (body.email === 'pending@example.com' && body.password === 'password') {
            return HttpResponse.json(
                {
                    error: 'Email не подтверждён. Проверьте почту и завершите регистрацию',
                    code: 'EMAIL_NOT_CONFIRMED',
                },
                { status: 403 },
            );
        }
        if (body.email === 'throttle@example.com') {
            return HttpResponse.json(
                {
                    error: 'Слишком много попыток входа. Повторите позже',
                    code: 'AUTH_THROTTLED',
                    retry_after_seconds: 30,
                },
                {
                    status: 429,
                    headers: {
                        'Retry-After': '30',
                    },
                },
            );
        }
        return HttpResponse.json({ error: 'Неверный email или пароль' }, { status: 401 });
    }),

    // POST /api/users/auth/refresh
    http.post('*/api/users/auth/refresh', () => {
        const token = 'mock-jwt-token-refreshed-' + Date.now();
        setAccessToken(token);
        return HttpResponse.json({ accessToken: token });
    }),

    // POST /api/users/auth/logout
    http.post('*/api/users/auth/logout', () => {
        clearAccessToken();
        return new HttpResponse(null, { status: 200 });
    }),

    // POST /split-api/api/v1/tasks — постановка mock-задачи в split-сервис
    http.post('*/split-api/api/v1/tasks', async ({ request }) => {
        const body = await request.json() as { text?: string };
        const text = body.text?.trim() ?? '';

        if (!text) {
            return HttpResponse.json({ error: 'text is required' }, { status: 400 });
        }

        const taskId = typeof crypto !== 'undefined' && typeof crypto.randomUUID === 'function'
            ? crypto.randomUUID()
            : `mock-split-${Date.now()}`;

        const splitTask: MockSplitTask = {
            task_id: taskId,
            status: 'PENDING',
            original_text: text,
        };

        mockSplitTasks[taskId] = splitTask;

        window.setTimeout(() => {
            completeMockSplitTask(taskId);
        }, MOCK_SPLIT_DELAY_MS);

        return HttpResponse.json({
            task_id: taskId,
            status: splitTask.status,
        }, { status: 202 });
    }),

    // GET /split-api/api/v1/tasks/:taskId — polling-статус mock split-задачи
    http.get('*/split-api/api/v1/tasks/:taskId', ({ params }) => {
        const taskId = String(params.taskId);
        const splitTask = mockSplitTasks[taskId];

        if (!splitTask) {
            return HttpResponse.json({ detail: 'Task not found' }, { status: 404 });
        }

        return HttpResponse.json(splitTask);
    }),

    // POST /api/users/register
    http.post('*/api/users/register', async ({ request }) => {
        const body = await request.json() as RegisterPayload;
        if (!body.name || !body.name.trim()) {
            return new HttpResponse('Имя не может быть пустым', { status: 400 });
        }
        if (body.name.length < 2 || body.name.length > 50) {
            return new HttpResponse('Имя должно быть от 2 до 50 символов', { status: 400 });
        }
        if (!/^[a-zA-Zа-яА-ЯёЁ0-9_\-\s]+$/.test(body.name)) {
            return new HttpResponse('Имя содержит недопустимые символы', { status: 400 });
        }
        if (!body.email || !/^[A-Za-z0-9+_.-]+@(.+)$/.test(body.email)) {
            return new HttpResponse('Неверный email', { status: 400 });
        }
        if (body.email === 'occupied@example.com') {
            return new HttpResponse('Email занят', { status: 409 });
        }
        const passwordError = validateMockPassword(body.password);
        if (passwordError) {
            return new HttpResponse(passwordError, { status: 400 });
        }
        return HttpResponse.json({ message: 'Регистрация успешна, подтвердите email' });
    }),

    // GET /api/users/profile/me
    http.get('*/api/users/profile/me', () => {
        const token = getAccessToken();
        if (!token) {
            return HttpResponse.json({ message: 'Unauthorized' }, { status: 401 });
        }
        return HttpResponse.json(mockUser);
    }),

    // PUT /api/users/profile/update
    http.put('*/api/users/profile/update', async ({ request }) => {
        const token = getAccessToken();
        if (!token) {
            return HttpResponse.json({ message: 'Unauthorized' }, { status: 401 });
        }

        const contentType = request.headers.get('content-type') ?? '';
        if (contentType.includes('multipart/form-data')) {
            const formData = await request.formData();
            const userPart = formData.get('user');
            const avatarPart = formData.get('avatar');
            const userPayload = userPart instanceof Blob
                ? await userPart.text()
                : typeof userPart === 'string'
                    ? userPart
                    : null;
            let profileUpdatePayload: Partial<UpdateUserRequest> = {};

            if (userPayload) {
                try {
                    profileUpdatePayload = (JSON.parse(userPayload) ?? {}) as Partial<UpdateUserRequest>;
                } catch {
                    return HttpResponse.json({
                        success: false,
                        message: 'Некорректный формат запроса на обновление профиля',
                        code: 'PROFILE_UPDATE_VALIDATION_FAILED',
                        accessToken: null,
                    }, { status: 400 });
                }
            }

            const validationError = validateMockProfileUpdate(profileUpdatePayload);
            if (validationError) {
                return HttpResponse.json({
                    success: false,
                    message: validationError,
                    code: 'PROFILE_UPDATE_VALIDATION_FAILED',
                    accessToken: null,
                }, { status: 400 });
            }

            applyMockProfileUpdate(profileUpdatePayload);

            if (avatarPart instanceof File) {
                mockUser.avatarUrl = `/avatars/${mockUser.id}/mock-${Date.now()}.png`;
            }
        } else {
            const body = (await request.json() ?? {}) as Partial<UpdateUserRequest>;
            const validationError = validateMockProfileUpdate(body);

            if (validationError) {
                return HttpResponse.json({
                    success: false,
                    message: validationError,
                    code: 'PROFILE_UPDATE_VALIDATION_FAILED',
                    accessToken: null,
                }, { status: 400 });
            }

            applyMockProfileUpdate(body);
        }

        const refreshedToken = `mock-profile-token-${Date.now()}`;
        setAccessToken(refreshedToken);

        return HttpResponse.json({
            success: true,
            message: 'Профиль обновлен',
            code: 'PROFILE_UPDATED',
            accessToken: refreshedToken,
        });
    }),

    // DELETE /api/users/profile/avatar
    http.delete('*/api/users/profile/avatar', () => {
        const token = getAccessToken();
        if (!token) {
            return HttpResponse.json({ message: 'Unauthorized' }, { status: 401 });
        }

        mockUser.avatarUrl = undefined;
        return new HttpResponse(null, { status: 204 });
    }),

    // POST /api/users/forgot-password
    http.post('*/api/users/forgot-password', async ({ request }) => {
        const body = await request.json() as { email?: string };
        if (!body.email) {
            return HttpResponse.json({ message: 'Email обязателен' }, { status: 400 });
        }
        // Генерируем тестовый токен и сохраняем
        const token = `reset-token-${Date.now()}`;
        mockResetTokens.add(token);
        console.info(`[MSW] Forgot-password: mock reset token = ${token}`);
        return HttpResponse.json({ message: 'Письмо отправлено' });
    }),

    // POST /api/users/reset-password
    http.post('*/api/users/reset-password', async ({ request }) => {
        const body = await request.json() as { token?: string; password?: string };
        if (!body.token || !body.password) {
            return HttpResponse.json({ message: 'Token и password обязательны' }, { status: 400 });
        }
        if (!mockResetTokens.has(body.token)) {
            return HttpResponse.json({ message: 'Недействительный или истёкший токен' }, { status: 400 });
        }
        mockResetTokens.delete(body.token);
        return HttpResponse.json({ message: 'Пароль успешно изменён' });
    }),

    // GET /api/users/confirm?token=
    http.get('*/api/users/confirm', ({ request }) => {
        const url = new URL(request.url);
        const token = url.searchParams.get('token');
        if (!token) {
            return HttpResponse.json({ message: 'Token обязателен' }, { status: 400 });
        }
        // В моке считаем любой не-пустой токен валидным (тест: используй "invalid" для ошибки)
        if (token === 'invalid') {
            return HttpResponse.json({ message: 'Недействительный токен' }, { status: 400 });
        }
        mockUser = { ...mockUser, enable: true };
        return new HttpResponse(null, { status: 200 });
    }),

    // GET /api/users/profile/sessions
    http.get('*/api/users/profile/sessions', () => {
        const token = getAccessToken();
        if (!token) {
            return HttpResponse.json({ message: 'Unauthorized' }, { status: 401 });
        }
        return HttpResponse.json({
            success: true,
            message: 'Сессии успешно загружены',
            code: 'ACTIVE_SESSIONS_LOADED',
            activeSessionCount: mockSessions.length,
            maxActiveSessions: 5,
            sessions: mockSessions,
        });
    }),

    // DELETE /api/users/profile/sessions/:sessionId
    http.delete('*/api/users/profile/sessions/:sessionId', ({ params }) => {
        const token = getAccessToken();
        if (!token) {
            return HttpResponse.json({ message: 'Unauthorized' }, { status: 401 });
        }
        const { sessionId } = params;
        const idx = mockSessions.findIndex(s => s.id === sessionId);
        if (idx === -1) {
            return HttpResponse.json({ message: 'Сессия не найдена', code: 'SESSION_NOT_FOUND' }, { status: 404 });
        }
        // Нельзя завершить текущую сессию через этот хендлер (бэкенд возвращает 403)
        if (mockSessions[idx].current) {
            return HttpResponse.json({ message: 'Нельзя завершить текущую сессию', code: 'CANNOT_TERMINATE_CURRENT' }, { status: 403 });
        }
        mockSessions = mockSessions.filter(s => s.id !== sessionId);
        return new HttpResponse(null, { status: 204 });
    }),

    // --- Хендлеры проектов ---
    http.get('*/api/projects', () => {
        return HttpResponse.json({
            projects: projects,
            total: projects.length,
        });
    }),

    // GET /api/projects/:id
    http.get('*/api/projects/:id', ({ params }) => {
        const { id } = params;
        const project = projects.find(p => p.id === id);
        if (!project) {
            return new HttpResponse(null, { status: 404 });
        }
        return HttpResponse.json(project);
    }),

    // POST /api/projects — создание проекта
    http.post('*/api/projects', async ({ request }) => {
        const body = await request.json() as Partial<Project>;
        const newProject: Project = {
            id: `p-${Date.now()}`,
            title: body.title || 'Untitled',
            comment: body.comment || '', // Поле description маппится в comment
            favorite: body.favorite || false,
            task_reminder_frequency: body.task_reminder_frequency || 'daily',
            created_at: new Date().toISOString(),
            owner_id: 'u-1', // Владелец по умолчанию
            icon: body.icon // Сохраняем base64-иконку
        };
        projects.unshift(newProject); // Добавляем в начало списка
        saveProjects();
        return HttpResponse.json(newProject, { status: 201 });
    }),

    // PUT /projects/reorder
    http.put('*/api/projects/reorder', async ({ request }) => {
        const body = await request.json() as { project_ids: string[] };
        const { project_ids } = body;

        if (!project_ids || !Array.isArray(project_ids)) {
            return new HttpResponse(null, { status: 400 });
        }

        // Пересобираем массив согласно переданному порядку ID
        const newProjects: Project[] = [];
        project_ids.forEach((id) => {
            const p = projects.find((proj) => proj.id === id);
            if (p) newProjects.push(p);
        });

        // Добавляем отсутствующие проекты (на случай рассинхронизации)
        projects.forEach(p => {
            if (!newProjects.find(np => np.id === p.id)) {
                newProjects.push(p);
            }
        })

        projects = newProjects;
        saveProjects();

        return new HttpResponse(null, { status: 204 });
    }),

    // PUT /projects/:id (Update)
    http.put('*/api/projects/:id', async ({ request, params }) => {
        const { id } = params;
        const body = await request.json() as Partial<Project>;

        const projectIndex = projects.findIndex(p => p.id === id);
        if (projectIndex === -1) {
            return new HttpResponse(null, { status: 404 });
        }

        projects[projectIndex] = { ...projects[projectIndex], ...body };
        saveProjects();
        return HttpResponse.json(projects[projectIndex]);
    }),

    // DELETE /projects/:id
    http.delete('*/api/projects/:id', ({ params }) => {
        const { id } = params;
        projects = projects.filter((p) => p.id !== id);
        saveProjects();
        return new HttpResponse(null, { status: 204 });
    }),

    // POST /projects/:id/avatar
    http.post('*/api/projects/:id/avatar', async ({ params, request }) => {
        const { id } = params;
        const formData = await request.formData();
        const file = formData.get('file') as File;
        if (!file) {
            return new HttpResponse(null, { status: 400 });
        }
        const idx = projects.findIndex(p => p.id === id);
        if (idx === -1) {
            return new HttpResponse(null, { status: 404 });
        }
        // Эмулируем поведение реального бэка: отдаём URL изображения через /projects/:id/avatar,
        // а также кладём object URL локально для мгновенного предпросмотра.
        const objectUrl = URL.createObjectURL(file);
        projects[idx] = { ...projects[idx], icon: objectUrl, avatar_url: objectUrl };
        saveProjects();
        return HttpResponse.json({ avatar_url: `/projects/${id}/avatar` });
    }),

    // DELETE /projects/:id/avatar
    http.delete('*/api/projects/:id/avatar', ({ params }) => {
        const { id } = params;
        const idx = projects.findIndex(p => p.id === id);
        if (idx === -1) {
            return new HttpResponse(null, { status: 404 });
        }
        // Сброс UI-полей аватара в моках, реальный backend удаляет файл и очищает поле avatar_path.
        projects[idx] = { ...projects[idx], icon: undefined, avatar_url: undefined };
        saveProjects();
        return new HttpResponse(null, { status: 204 });
    }),

    // POST /projects/:projectId/invitations
    http.post('*/api/projects/:projectId/invitations', async ({ request }) => {
        const body = await request.json() as { email?: string; access_rights?: unknown };
        if (!body.email) {
            return HttpResponse.json({ message: 'Email обязателен' }, { status: 400 });
        }
        return HttpResponse.json({ message: 'Приглашение отправлено', email: body.email }, { status: 201 });
    }),

    // POST /projects/invitations/confirm
    http.post('*/api/projects/invitations/confirm', async ({ request }) => {
        const body = await request.json() as { token?: string };
        if (!body.token) {
            return HttpResponse.json({ message: 'Токен обязателен' }, { status: 400 });
        }
        if (projects.length === 0) {
            return HttpResponse.json({ message: 'Проект не найден' }, { status: 404 });
        }
        return HttpResponse.json(projects[0], { status: 200 });
    }),

    // DEBUG: Сброс всех мок-данных к начальному состоянию
    // Команда для консоли браузера: fetch('/api/debug/reset', { method: 'POST' });
    http.post('*/api/debug/reset', () => {
        // Сброс переменных в памяти
        projects = [...initialProjects];
        boards = [...initialBoards];
        boardTemplates = [...initialBoardTemplates];
        files = [...initialFiles];
        columns = [...initialColumns];
        tasks = [...initialTasks];
        taskAnalysis = {};
        taskFileStore = [];
        Object.keys(mockSplitTasks).forEach((taskId) => {
            delete mockSplitTasks[taskId];
        });

        // Сброс чатов к начальному состоянию
        mockChatStore = createInitialMockChatStore();
        for (const key of Object.keys(mockChatAttachmentStore)) {
            delete mockChatAttachmentStore[key];
        }
        seedMockChatAttachmentStore();

        // Очистка localStorage, чтобы при перезагрузке использовались initialXxx
        const keysToRemove = [
            'mock_projects',
            'mock_boards',
            'mock_board_templates',
            'mock_files',
            'mock_columns',
            'mock_tasks',
            'mock_task_analysis',
            'mock_task_files',
        ];
        keysToRemove.forEach(key => localStorage.removeItem(key));

        // Очистка настроек уведомлений (ключи вида mock_notif_settings_<userId>)
        Object.keys(localStorage)
            .filter(k => k.startsWith('mock_notif_settings_'))
            .forEach(k => localStorage.removeItem(k));

        return HttpResponse.json({ message: 'Мок-данные сброшены к начальному состоянию' });
    }),

    // --- Хендлеры досок ---

    // GET /api/projects/boards/templates
    http.get('*/api/projects/boards/templates', () => {
        const templates = [...boardTemplates].sort((left, right) => left.name.localeCompare(right.name));
        return HttpResponse.json({
            templates,
            total: templates.length,
        });
    }),

    // POST /api/projects/:projectId/boards/templates/recommended
    http.post('*/api/projects/:projectId/boards/templates/recommended', async ({ params, request }) => {
        const { projectId } = params;
        const body = await request.json() as RecommendBoardTemplatesPayload;
        const recommended = buildRecommendedBoardTemplates(projectId as string, body);
        const limit = typeof body.limit === 'number' && body.limit > 0
            ? body.limit
            : recommended.length;

        return HttpResponse.json({
            templates: recommended.slice(0, limit),
            total: recommended.length,
        });
    }),

    // GET /projects/:projectId/boards
    http.get('*/api/projects/:projectId/boards', ({ params }) => {
        const { projectId } = params;
        const projectBoards = boards.filter(b => b.project_id === projectId);
        return HttpResponse.json({ boards: projectBoards });
    }),

    // GET одна доска
    http.get('*/api/projects/:projectId/boards/:boardId', ({ params }) => {
        const { boardId } = params;
        const board = boards.find(b => b.id === boardId);
        if (!board) return new HttpResponse(null, { status: 404 });
        return HttpResponse.json(board);
    }),

    // POST /api/projects/:projectId/boards — создание доски
    http.post('*/api/projects/:projectId/boards', async ({ params, request }) => {
        const { projectId } = params;
        const body = await request.json() as CreateBoardPayload;
        const template = body.template_id
            ? boardTemplates.find(item => item.id === body.template_id)
            : undefined;

        if (body.template_id && !template) {
            return HttpResponse.json({ error: 'Шаблон доски не найден' }, { status: 404 });
        }

        const projectBoards = boards.filter(board => board.project_id === projectId);
        const templateTitle = typeof template?.structure?.title === 'string'
            ? template.structure.title.trim()
            : '';
        const templateComment = typeof template?.structure?.comment === 'string'
            ? template.structure.comment.trim()
            : '';
        const templateBoardType = typeof template?.structure?.board_type === 'string'
            ? template.structure.board_type.trim()
            : '';
        const templateStatus = template?.structure?.status;
        const templatePersonalStyle = template?.structure?.personal_style;
        const nextPosition = projectBoards.reduce((maxPosition, board) => (
            Math.max(maxPosition, board.position)
        ), 0) + 1;
        const resolvedBoardType = body.board_type?.trim() || templateBoardType || 'kanban';
        const resolvedStatus = {
            ...(templateStatus ?? {}),
            ...(body.status ?? {}),
            type: resolvedBoardType,
        };

        const newBoard: Board = {
            id: `board-${Date.now()}`,
            title: body.title?.trim() || templateTitle || 'Untitled',
            project_id: projectId as string,
            position: nextPosition,
            is_deleted: false,
            board_type: resolvedBoardType,
            user_id: 'user-1',
            comment: body.comment?.trim() || templateComment || undefined,
            template_id: template?.id,
            status: resolvedStatus,
            personal_style: {
                ...(templatePersonalStyle ?? {}),
                ...(body.personal_style ?? {}),
            }
        };
        boards.push(newBoard);
        saveBoards();
        return HttpResponse.json(newBoard, { status: 201 });
    }),

    // PUT /projects/:projectId/boards/reorder
    http.put('*/api/projects/:projectId/boards/reorder', async ({ request }) => {
        await request.json();
        // В реальном приложении здесь обновлялись бы индексы; пока просто подтверждаем запрос.
        saveBoards();
        return new HttpResponse(null, { status: 204 });
    }),

    // PUT /projects/:projectId/boards/:boardId (Update Board)
    http.put('*/api/projects/:projectId/boards/:boardId', async ({ params, request }) => {
        const { boardId } = params;
        const body = await request.json() as Partial<Board>;
        const idx = boards.findIndex(b => b.id === boardId);
        if (idx === -1) return new HttpResponse(null, { status: 404 });
        boards[idx] = { ...boards[idx], ...body };
        saveBoards();
        return HttpResponse.json(boards[idx]);
    }),

    // DELETE /projects/:projectId/boards/:boardId
    http.delete('*/api/projects/:projectId/boards/:boardId', ({ params }) => {
        const { boardId } = params;
        boards = boards.filter(b => b.id !== boardId);
        saveBoards();
        return new HttpResponse(null, { status: 204 });
    }),

    // --- Хендлеры колонок ---

    // GET колонки доски
    http.get('*/api/projects/:projectId/boards/:boardId/columns', ({ params }) => {
        const { boardId } = params;
        const boardCols = columns
            .filter(c => c.board_id === boardId)
            .sort((a, b) => a.position - b.position);
        return HttpResponse.json({ columns: boardCols, total: boardCols.length });
    }),

    // POST создание колонки
    http.post('*/api/projects/:projectId/boards/:boardId/columns', async ({ params, request }) => {
        const { boardId } = params;
        const body = await request.json() as CreateColumnPayload;
        const boardCols = columns.filter(c => c.board_id === boardId);
        const newCol: MockColumn = {
            id: `col-${Date.now()}`,
            board_id: boardId as string,
            title: body.title || 'Новая колонка',
            color: body.color || { hex: '#6366f1' },
            position: boardCols.length,
            comment: body.comment,
            status: body.status,
        };
        columns.push(newCol);
        saveColumns();
        return HttpResponse.json(newCol, { status: 201 });
    }),

    // PUT обновление колонки
    http.put('*/api/projects/:projectId/boards/:boardId/columns/:columnId', async ({ params, request }) => {
        const { columnId } = params;
        const body = await request.json() as Partial<MockColumn>;
        const idx = columns.findIndex(c => c.id === columnId);
        if (idx === -1) return new HttpResponse(null, { status: 404 });
        columns[idx] = { ...columns[idx], ...body };
        saveColumns();
        return HttpResponse.json(columns[idx]);
    }),

    // DELETE удаление колонки
    http.delete('*/api/projects/:projectId/boards/:boardId/columns/:columnId', ({ params }) => {
        const { columnId } = params;
        // Удаляем и все задачи в этой колонке
        tasks = tasks.filter(t => t.column_id !== columnId);
        columns = columns.filter(c => c.id !== columnId);
        saveColumns();
        saveTasks();
        return new HttpResponse(null, { status: 204 });
    }),

    // PUT изменение порядка колонок
    http.put('*/api/projects/:projectId/boards/:boardId/columns/reorder', async ({ request }) => {
        const body = await request.json() as { column_ids: string[] };
        body.column_ids.forEach((id, index) => {
            const col = columns.find(c => c.id === id);
            if (col) col.position = index;
        });
        saveColumns();
        return new HttpResponse(null, { status: 204 });
    }),

    // --- Хендлеры задач ---

    // POST поиск задач
    http.post('*/api/projects/:projectId/boards/:boardId/tasks/search', async ({ params, request }) => {
        const { boardId } = params;
        const body = await request.json() as TaskSearchPayload;
        let filtered = tasks.filter(t => t.board_id === boardId);

        if (body.column_id) filtered = filtered.filter(t => t.column_id === body.column_id);
        const columnIds = body.column_ids;
        if (columnIds?.length) filtered = filtered.filter(t => columnIds.includes(t.column_id));
        if (body.priority) filtered = filtered.filter(t => t.priority === body.priority);
        if (body.done !== undefined) filtered = filtered.filter(t => t.done === body.done);
        if (body.favorite !== undefined) filtered = filtered.filter(t => t.favorite === body.favorite);
        if (body.query) {
            const q = body.query.toLowerCase();
            filtered = filtered.filter(t =>
                t.title.toLowerCase().includes(q) ||
                (t.description && t.description.toLowerCase().includes(q))
            );
        }

        filtered.sort((a, b) => a.position - b.position);

        const offset = body.offset ?? 0;
        const limit = body.limit ?? 100;
        const paged = filtered.slice(offset, offset + limit);

        return HttpResponse.json({ tasks: paged, total: filtered.length });
    }),

    // POST создание задачи
    http.post('*/api/projects/:projectId/boards/:boardId/tasks', async ({ params, request }) => {
        const { boardId } = params;
        const body = await request.json() as CreateTaskPayload;
        const colTasks = tasks.filter(t => t.board_id === boardId && t.column_id === body.column_id);
        const newTask: MockTask = {
            id: `t-${Date.now()}`,
            board_id: boardId as string,
            column_id: body.column_id,
            title: body.title || 'Без названия',
            description: body.description,
            position: colTasks.length,
            priority: body.priority || 'medium',
            difficulty: body.difficulty,
            done: body.done || false,
            favorite: body.favorite || false,
            color_indication: body.color_indication,
            assignees: body.assignees,
            start_date: body.start_date,
            end_date: body.end_date,
            comment: body.comment,
            created_at: new Date().toISOString(),
            updated_at: new Date().toISOString(),
        };
        tasks.push(newTask);
        saveTasks();
        return HttpResponse.json(newTask, { status: 201 });
    }),

    // GET одна задача
    http.get('*/api/projects/:projectId/boards/:boardId/tasks/:taskId', ({ params }) => {
        const { taskId } = params;
        const task = tasks.find(t => t.id === taskId);
        if (!task) return new HttpResponse(null, { status: 404 });
        return HttpResponse.json(task);
    }),

    // PUT обновление задачи
    http.put('*/api/projects/:projectId/boards/:boardId/tasks/:taskId', async ({ params, request }) => {
        const { taskId } = params;
        const body = await request.json() as Partial<MockTask>;
        const idx = tasks.findIndex(t => t.id === taskId);
        if (idx === -1) return new HttpResponse(null, { status: 404 });
        tasks[idx] = { ...tasks[idx], ...body, updated_at: new Date().toISOString() };
        saveTasks();
        return HttpResponse.json(tasks[idx]);
    }),

    // DELETE удаление задачи
    http.delete('*/api/projects/:projectId/boards/:boardId/tasks/:taskId', ({ params }) => {
        const { taskId } = params;
        tasks = tasks.filter(t => t.id !== taskId);
        saveTasks();
        return new HttpResponse(null, { status: 204 });
    }),

    // POST перемещение задачи
    http.post('*/api/projects/:projectId/boards/:boardId/tasks/:taskId/move', async ({ params, request }) => {
        const { taskId } = params;
        const body = await request.json() as { to_column_id: string; position: number };
        const idx = tasks.findIndex(t => t.id === taskId);
        if (idx === -1) return new HttpResponse(null, { status: 404 });
        tasks[idx].column_id = body.to_column_id;
        tasks[idx].position = body.position;
        tasks[idx].updated_at = new Date().toISOString();
        saveTasks();
        return HttpResponse.json(tasks[idx]);
    }),

    // --- Хендлер подпроекта задачи ---

    // POST /api/projects/:projectId/boards/:boardId/tasks/:taskId/subproject
    http.post('*/api/projects/:projectId/boards/:boardId/tasks/:taskId/subproject', async ({ params, request }) => {
        const { projectId, taskId } = params;
        const body = await request.json() as { title?: string; comment?: string };
        const taskIdx = tasks.findIndex(t => t.id === taskId);
        if (taskIdx === -1) return new HttpResponse(null, { status: 404 });

        const task = tasks[taskIdx];
        const subProjectId = `sp-${Date.now()}`;
        const subBoardId = `sb-${Date.now()}`;

        // Создаем подпроект (parent_id указывает на родительский проект)
        const subProject: Project = {
            id: subProjectId,
            title: body.title || task.title,
            user_id: 'u-1',
            favorite: false,
            comment: body.comment,
            parent_id: projectId as string,
            created_at: new Date().toISOString(),
            owner_id: 'u-1',
        };
        projects.push(subProject);
        saveProjects();

        // Создаем доску для подпроекта (parent_id указывает на родительский проект для навигации «назад»)
        const subBoard: Board = {
            id: subBoardId,
            project_id: subProjectId,
            title: body.title || task.title,
            position: 0,
            is_deleted: false,
            parent_id: projectId as string,
        };
        boards.push(subBoard);
        saveBoards();

        // Создаем стандартные колонки для доски подпроекта
        const defaultColumns: MockColumn[] = [
            { id: `col-sp-${Date.now()}-1`, board_id: subBoardId, title: 'Бэклог', color: { hex: '#6366f1' }, position: 0, status: { name: 'backlog' } },
            { id: `col-sp-${Date.now()}-2`, board_id: subBoardId, title: 'В работе', color: { hex: '#f59e0b' }, position: 1, status: { name: 'in_progress' } },
            { id: `col-sp-${Date.now()}-3`, board_id: subBoardId, title: 'Готово', color: { hex: '#10b981' }, position: 2, status: { name: 'done' } },
        ];
        columns.push(...defaultColumns);
        saveColumns();

        // Обновляем задачу — проставляем sub_project_id
        tasks[taskIdx].sub_project_id = subProjectId;
        tasks[taskIdx].updated_at = new Date().toISOString();
        saveTasks();

        return HttpResponse.json(subProject, { status: 201 });
    }),

    // --- Хендлеры файлов задач ---

    // GET /api/projects/:projectId/boards/:boardId/tasks/:taskId/files
    http.get('*/api/projects/:projectId/boards/:boardId/tasks/:taskId/files', ({ params }) => {
        const { taskId } = params;
        const taskFiles = taskFileStore.filter(f => f.task_id === taskId);
        return HttpResponse.json(taskFiles);
    }),

    // POST /api/projects/:projectId/boards/:boardId/tasks/:taskId/files
    http.post('*/api/projects/:projectId/boards/:boardId/tasks/:taskId/files', async ({ params, request }) => {
        const { taskId } = params;
        const formData = await request.formData();
        const file = formData.get('file') as File;
        if (!file) {
            return new HttpResponse(null, { status: 400 });
        }
        const newFile: MockTaskFile = {
            id: `tf-${Date.now()}`,
            task_id: taskId as string,
            file_url: URL.createObjectURL(file),
            file_type: file.type,
            uploaded_at: new Date().toISOString(),
            file_name: file.name,
        };
        taskFileStore.push(newFile);
        saveTaskFiles();
        return HttpResponse.json(newFile, { status: 201 });
    }),

    // GET /api/projects/boards/tasks/files/:fileId (Download)
    http.get('*/api/projects/boards/tasks/files/:fileId', ({ params }) => {
        const { fileId } = params;
        const file = taskFileStore.find(f => f.id === fileId);
        if (!file) {
            return new HttpResponse(null, { status: 404 });
        }
        return new HttpResponse(
            `Content of task file ${file.file_name}`,
            {
                headers: {
                    'Content-Disposition': `attachment; filename="${file.file_name}"`,
                    'Content-Type': file.file_type || 'application/octet-stream',
                },
            }
        );
    }),

    // DELETE /api/projects/boards/tasks/files/:fileId
    http.delete('*/api/projects/boards/tasks/files/:fileId', ({ params }) => {
        const { fileId } = params;
        taskFileStore = taskFileStore.filter(f => f.id !== fileId);
        saveTaskFiles();
        return new HttpResponse(null, { status: 204 });
    }),

    // --- Хендлеры файлов проекта ---

    // Список файлов проекта
    http.get('*/api/projects/:projectId/files', ({ params }) => {
        const { projectId } = params;
        const filteredFiles = files.filter(f => f.project_id === projectId);
        return HttpResponse.json(filteredFiles);
    }),

    // GET /api/projects/files/:fileId (Download)
    http.get('*/api/projects/files/:fileId', ({ params }) => {
        const { fileId } = params;
        const file = files.find(f => f.id === fileId);

        if (!file) {
            return new HttpResponse(null, { status: 404 });
        }

        // Возвращаем заглушку содержимого файла
        return new HttpResponse(
            `Content of file ${file.file_name}`,
            {
                headers: {
                    'Content-Disposition': `attachment; filename="${file.file_name}"`,
                    'Content-Type': file.file_type || 'text/plain'
                }
            }
        );
    }),

    // Загрузка файла проекта
    http.post('*/api/projects/:projectId/files', async ({ params, request }) => {
        const { projectId } = params;
        const formData = await request.formData();
        const file = formData.get('file') as File;

        if (!file) {
            return new HttpResponse(null, { status: 400 });
        }

        const newFile: ProjectFile = {
            id: `file-${Date.now()}`,
            project_id: projectId as string,
            file_url: URL.createObjectURL(file),
            file_type: file.type,
            uploaded_at: new Date().toISOString(),
            file_name: file.name
        };

        files.push(newFile);
        saveFiles();
        return HttpResponse.json(newFile, { status: 201 });
    }),

    // DELETE /projects/files/:fileId
    http.delete('*/api/projects/files/:fileId', ({ params }) => {
        const { fileId } = params;
        files = files.filter(f => f.id !== fileId);
        saveFiles();
        return new HttpResponse(null, { status: 204 });
    }),
    // ─── Board Files Handlers ───

    // GET /projects/:projectId/boards/:boardId/files
    http.get('*/api/projects/:projectId/boards/:boardId/files', ({ params }) => {
        const { boardId } = params;
        const boardFiles = files.filter((file): file is BoardFile => isBoardFile(file) && file.board_id === boardId);
        return HttpResponse.json(boardFiles);
    }),

    // POST /projects/:projectId/boards/:boardId/files (Upload)
    http.post('*/api/projects/:projectId/boards/:boardId/files', async ({ params, request }) => {
        const { boardId, projectId } = params;
        const formData = await request.formData();
        const file = formData.get('file') as File;

        if (!file) {
            return new HttpResponse(null, { status: 400 });
        }

        const newFile: BoardFile = {
            id: `bf-${Date.now()}`,
            board_id: boardId as string,
            project_id: projectId as string,
            file_url: URL.createObjectURL(file), // Мок-URL для созданного объекта
            file_type: file.type,
            uploaded_at: new Date().toISOString(),
            file_name: file.name,
            size: file.size,
            mime_type: file.type
        };

        files.push(newFile);
        saveFiles();
        return HttpResponse.json(newFile, { status: 201 });
    }),

    // DELETE /projects/boards/files/:fileId
    http.delete('*/api/projects/boards/files/:fileId', ({ params }) => {
        const { fileId } = params;
        files = files.filter(f => f.id !== fileId);
        saveFiles();
        return new HttpResponse(null, { status: 204 });
    }),

    // GET /projects/boards/files/:fileId (Download)
    http.get('*/api/projects/boards/files/:fileId', ({ params }) => {
        const { fileId } = params;
        const file = files.find((candidate): candidate is BoardFile => isBoardFile(candidate) && candidate.id === fileId);

        if (!file) {
            return new HttpResponse(null, { status: 404 });
        }

        return new HttpResponse(
            `Content of board file ${file.file_name}`,
            {
                headers: {
                    'Content-Disposition': `attachment; filename="${file.file_name}"`,
                    'Content-Type': file.file_type || 'text/plain'
                }
            }
        );
    }),

    // ─── Chat Handlers (universal for all chat types: kanban, project, task, user) ───

    // GET /api/chats/user/people — глобальный поиск людей для DM
    http.get('*/api/chats/user/people', ({ request }) => {
        const url = new URL(request.url);
        const query = (url.searchParams.get('query') || '').toLowerCase();
        const limit = Math.min(Number(url.searchParams.get('limit') || '20'), 100);

        const allPeople = [
            { user_id: 'u-2', display_name: 'Анна К.', avatar_url: 'https://i.pravatar.cc/80?img=5', email: 'anna@example.com', chat_id: 'dm-u2', shared_projects: [{ project_id: 'p-1', title: 'FlexiKanban' }] },
            { user_id: 'u-3', display_name: 'Максим Д.', avatar_url: 'https://i.pravatar.cc/80?img=68', email: 'max@example.com', chat_id: 'dm-u3', shared_projects: [{ project_id: 'p-1', title: 'FlexiKanban' }] },
            { user_id: 'u-4', display_name: 'Елена С.', avatar_url: 'https://i.pravatar.cc/80?img=32', email: 'elena@example.com', chat_id: 'dm-u4', shared_projects: [] },
            { user_id: 'u-5', display_name: 'Дмитрий В.', avatar_url: 'https://i.pravatar.cc/80?img=57', email: 'dmitry@example.com', chat_id: 'dm-u5', shared_projects: [{ project_id: 'p-2', title: 'Мобильное приложение' }] },
            { user_id: 'u-6', display_name: 'Ольга П.', avatar_url: 'https://i.pravatar.cc/80?img=47', email: 'olga@example.com', chat_id: 'dm-u6', shared_projects: [] },
            { user_id: 'u-7', display_name: 'Сергей Н.', avatar_url: 'https://i.pravatar.cc/80?img=60', email: 'sergey@example.com', chat_id: 'dm-u7', shared_projects: [{ project_id: 'p-1', title: 'FlexiKanban' }] },
        ];

        const filtered = query
            ? allPeople.filter(p =>
                p.display_name.toLowerCase().includes(query) ||
                p.email.toLowerCase().includes(query) ||
                p.user_id.toLowerCase().includes(query)
            )
            : allPeople;

        return HttpResponse.json(filtered.slice(0, limit));
    }),

    // GET /api/chats/user/recent — недавние глобальные DM текущего пользователя
    http.get('*/api/chats/user/recent', () => {
        const now = Date.now();
        return HttpResponse.json({
            items: [
                {
                    chat_id: 'dm-u3',
                    user_id: 'u-3',
                    display_name: 'Максим Д.',
                    avatar_url: 'https://i.pravatar.cc/80?img=68',
                    email: 'max@example.com',
                    last_activity_at: new Date(now - (5 * 60 * 1000)).toISOString(),
                },
                {
                    chat_id: 'dm-u2',
                    user_id: 'u-2',
                    display_name: 'Анна К.',
                    avatar_url: 'https://i.pravatar.cc/80?img=5',
                    email: 'anna@example.com',
                    last_activity_at: new Date(now - (18 * 60 * 1000)).toISOString(),
                },
                {
                    chat_id: 'dm-u5',
                    user_id: 'u-5',
                    display_name: 'Дмитрий В.',
                    avatar_url: 'https://i.pravatar.cc/80?img=57',
                    email: 'dmitry@example.com',
                    last_activity_at: new Date(now - (42 * 60 * 1000)).toISOString(),
                },
            ],
        });
    }),

    // GET /api/chats/user/people/:userId — информация о пользователе
    http.get('*/api/chats/user/people/:userId', ({ params }) => {
        const { userId } = params;
        const people: Record<string, { display_name: string; avatar_url: string; email: string }> = {
            'u-2': { display_name: 'Анна К.', avatar_url: 'https://i.pravatar.cc/80?img=5', email: 'anna@example.com' },
            'u-3': { display_name: 'Максим Д.', avatar_url: 'https://i.pravatar.cc/80?img=68', email: 'max@example.com' },
            'u-4': { display_name: 'Елена С.', avatar_url: 'https://i.pravatar.cc/80?img=32', email: 'elena@example.com' },
            'u-5': { display_name: 'Дмитрий В.', avatar_url: 'https://i.pravatar.cc/80?img=57', email: 'dmitry@example.com' },
        };
        const person = people[userId as string];
        if (!person) {
            return HttpResponse.json({ error: 'Пользователь не найден' }, { status: 404 });
        }
        return HttpResponse.json({ user_id: userId, chat_id: buildMockGlobalUserChatId(userId as string), ...person, shared_projects: [] });
    }),

    // GET /api/projects/:projectId/user-chats/interlocutors — собеседники для DM внутри проекта
    // GET /api/projects/:projectId/users — список участников проекта для выбора команды задачи
    http.get('*/api/projects/:projectId/users', ({ request, params }) => {
        const url = new URL(request.url);
        const query = (url.searchParams.get('query') || '').toLowerCase();
        const limit = Math.min(Number(url.searchParams.get('limit') || '20'), 100);
        const { projectId } = params;

        const participants = [
            {
                user_id: mockUser.id,
                display_name: mockUser.name,
                avatar_url: mockUser.avatarUrl || 'https://i.pravatar.cc/80?img=12',
                email: mockUser.email,
                shared_projects: [{ project_id: projectId, title: 'FlexiKanban' }],
            },
            {
                user_id: 'u-2',
                display_name: 'РђРЅРЅР° Рљ.',
                avatar_url: 'https://i.pravatar.cc/80?img=5',
                email: 'anna@example.com',
                shared_projects: [{ project_id: projectId, title: 'FlexiKanban' }],
            },
            {
                user_id: 'u-3',
                display_name: 'РњР°РєСЃРёРј Р”.',
                avatar_url: 'https://i.pravatar.cc/80?img=68',
                email: 'max@example.com',
                shared_projects: [{ project_id: projectId, title: 'FlexiKanban' }],
            },
            {
                user_id: 'u-4',
                display_name: 'Р•Р»РµРЅР° РЎ.',
                avatar_url: 'https://i.pravatar.cc/80?img=32',
                email: 'elena@example.com',
                shared_projects: [{ project_id: projectId, title: 'FlexiKanban' }],
            },
        ];

        const filtered = query
            ? participants.filter((participant) =>
                (participant.display_name || '').toLowerCase().includes(query)
                || (participant.email || '').toLowerCase().includes(query)
                || participant.user_id.toLowerCase().includes(query)
            )
            : participants;

        return HttpResponse.json({
            items: filtered.slice(0, limit),
        });
    }),

    // GET /api/projects/:projectId/user-chats/interlocutors — собеседники для DM внутри проекта
    http.get('*/api/projects/:projectId/user-chats/interlocutors', ({ request }) => {
        const url = new URL(request.url);
        const query = (url.searchParams.get('query') || '').toLowerCase();
        const interlocutors = [
            { user_id: 'u-2', display_name: 'Анна К.', avatar_url: 'https://i.pravatar.cc/80?img=5', email: 'anna@example.com', chat_id: 'dm-u2', shared_projects: [] },
            { user_id: 'u-3', display_name: 'Максим Д.', avatar_url: 'https://i.pravatar.cc/80?img=68', email: 'max@example.com', chat_id: 'dm-u3', shared_projects: [] },
        ];
        const filtered = query
            ? interlocutors.filter(p => p.display_name.toLowerCase().includes(query) || p.email.toLowerCase().includes(query))
            : interlocutors;
        return HttpResponse.json(filtered);
    }),

    // GET /api/chat/user-chats/interlocutors — глобальные собеседники (chat-service proxy)
    http.get('*/api/chat/user-chats/interlocutors', ({ request }) => {
        const url = new URL(request.url);
        const query = url.searchParams.get('query')?.toLowerCase() ?? '';
        const allInterlocutors = [
            { chat_id: 'dm-u2', user_id: 'u-2', display_name: 'Анна К.', avatar_url: 'https://i.pravatar.cc/80?img=5', role: 'member' },
            { chat_id: 'dm-u3', user_id: 'u-3', display_name: 'Максим Д.', avatar_url: 'https://i.pravatar.cc/80?img=68', role: 'member' },
        ];
        const filtered = query
            ? allInterlocutors.filter(p => p.display_name.toLowerCase().includes(query))
            : allInterlocutors;
        return HttpResponse.json({ items: filtered });
    }),

    // POST /api/projects/:projectId/user-chats/direct — project-scoped DM
    http.post('*/api/projects/:projectId/user-chats/direct', async ({ params, request }) => {
        const { projectId } = params;
        // Backend ожидает user_id (не target_user_id) для project-scoped DM
        const body = await request.json() as { user_id?: string; target_user_id?: string };
        const targetUserId = body.user_id || body.target_user_id || '';
        const chatId = `dm-project-${projectId}-${targetUserId}`;
        return HttpResponse.json({
            token: `dm-token-${Date.now()}`,
            expires_at: new Date(Date.now() + 5 * 60 * 1000).toISOString(),
            chat_id: chatId,
            chat_type: 'user',
            project_id: projectId,
            participant: {
                user_id: targetUserId,
                display_name: `Пользователь ${String(targetUserId).slice(0, 6)}`,
                avatar_url: undefined,
            },
        }, { status: 201 });
    }),

    // GET /api/chats/user/self-invite — данные своего глобального invite
    http.get('*/api/chats/user/self-invite', () => {
        const userId = 'u-1';
        return HttpResponse.json({
            user_id: userId,
            display_name: 'Вы (FlexiKanban)',
            avatar_url: 'https://i.pravatar.cc/160?img=12',
            invite_link: `/friends/invite?source=chat&user_id=${userId}`,
            qr_payload: `/friends/invite?source=chat&user_id=${userId}`,
        });
    }),

    // GET /api/projects/:projectId/user-chats/self-invite — данные своего project-scoped invite
    http.get('*/api/projects/:projectId/user-chats/self-invite', ({ params }) => {
        const { projectId } = params;
        const userId = 'u-1';
        return HttpResponse.json({
            project_id: projectId,
            user_id: userId,
            display_name: 'Вы (FlexiKanban)',
            avatar_url: 'https://i.pravatar.cc/160?img=12',
            invite_link: `/friends/invite?source=project_chat&project_id=${projectId}&user_id=${userId}`,
            qr_payload: `/friends/invite?source=project_chat&project_id=${projectId}&user_id=${userId}`,
        });
    }),

    // POST /api/chats/user/invitations/resolve — resolve глобального invite
    http.post('*/api/chats/user/invitations/resolve', async ({ request }) => {
        const body = await request.json() as { user_id?: string; target_user_id?: string };
        const targetId = body.user_id || body.target_user_id || '';
        if (!targetId) {
            return HttpResponse.json({ error: 'user_id обязателен' }, { status: 400 });
        }
        if (targetId === 'u-1') {
            return HttpResponse.json({ error: 'Нельзя открыть чат с самим собой' }, { status: 409 });
        }
        const knownContacts: Record<string, { display_name: string; avatar_url: string; email: string }> = {
            'u-2': { display_name: 'Анна К.', avatar_url: 'https://i.pravatar.cc/80?img=5', email: 'anna@example.com' },
            'u-3': { display_name: 'Максим Д.', avatar_url: 'https://i.pravatar.cc/80?img=68', email: 'max@example.com' },
            'u-4': { display_name: 'Елена С.', avatar_url: 'https://i.pravatar.cc/80?img=32', email: 'elena@example.com' },
            'u-5': { display_name: 'Дмитрий В.', avatar_url: 'https://i.pravatar.cc/80?img=57', email: 'dmitry@example.com' },
        };
        const known = knownContacts[targetId];
        return HttpResponse.json({
            token: `dm-token-${Date.now()}`,
            expires_at: new Date(Date.now() + 5 * 60 * 1000).toISOString(),
            chat_id: buildMockGlobalUserChatId(targetId),
            chat_type: 'user',
            participant: {
                user_id: targetId,
                display_name: known?.display_name ?? `Пользователь ${targetId.slice(0, 6)}`,
                avatar_url: known?.avatar_url,
                email: known?.email,
            },
        });
    }),

    // POST /api/projects/:projectId/user-chats/invitations/resolve — resolve project-scoped invite
    http.post('*/api/projects/:projectId/user-chats/invitations/resolve', async ({ params, request }) => {
        const { projectId } = params;
        const body = await request.json() as { user_id?: string };
        const targetId = body.user_id || '';
        if (!targetId) {
            return HttpResponse.json({ error: 'user_id обязателен' }, { status: 400 });
        }
        if (targetId === 'u-1') {
            return HttpResponse.json({ error: 'Нельзя открыть чат с самим собой' }, { status: 409 });
        }
        const knownContacts: Record<string, { display_name: string; avatar_url: string; email: string }> = {
            'u-2': { display_name: 'Анна К.', avatar_url: 'https://i.pravatar.cc/80?img=5', email: 'anna@example.com' },
            'u-3': { display_name: 'Максим Д.', avatar_url: 'https://i.pravatar.cc/80?img=68', email: 'max@example.com' },
            'u-4': { display_name: 'Елена С.', avatar_url: 'https://i.pravatar.cc/80?img=32', email: 'elena@example.com' },
        };
        const known = knownContacts[targetId];
        if (!known) {
            return HttpResponse.json({ error: 'Пользователь недоступен в проекте' }, { status: 404 });
        }
        return HttpResponse.json({
            token: `dm-token-${Date.now()}`,
            expires_at: new Date(Date.now() + 5 * 60 * 1000).toISOString(),
            chat_id: `dm-project-${projectId}-${targetId}`,
            chat_type: 'user',
            project_id: projectId,
            participant: {
                user_id: targetId,
                display_name: known.display_name,
                avatar_url: known.avatar_url,
                email: known.email,
            },
        });
    }),

    // GET /api/v1/chats/user/contacts — legacy endpoint (для обратной совместимости)
    http.get('*/api/v1/chats/user/contacts', () => {
        return HttpResponse.json([]);
    }),

    // POST /api/projects/:projectId/ws/token — WS-токен для комнаты проекта
    http.post('*/api/projects/:projectId/ws/token', ({ params }) => {
        const { projectId } = params;
        const token = `project-ws-token-${Date.now()}`;
        return HttpResponse.json({
            token,
            expires_at: new Date(Date.now() + 60 * 1000).toISOString(),
            ws_url: `/projects/${projectId}/ws`,
        });
    }),

    // POST /api/projects/:projectId/boards/:boardId/ws/token — WS-токен для комнаты доски
    http.post('*/api/projects/:projectId/boards/:boardId/ws/token', ({ params }) => {
        const { projectId, boardId } = params;
        const token = `board-ws-token-${Date.now()}`;
        return HttpResponse.json({
            token,
            expires_at: new Date(Date.now() + 60 * 1000).toISOString(),
            ws_url: `/projects/${projectId}/boards/${boardId}/ws`,
        });
    }),

    // POST /api/projects/:projectId/chats/:chatId/token (kanban/project/task чаты)
    http.post('*/api/projects/:projectId/chats/:chatId/token', ({ params }) => {
        const { chatId } = params;
        const token = `chat-token-${Date.now()}`;
        return HttpResponse.json({
            token,
            chat_id: chatId,
            expires_at: new Date(Date.now() + 5 * 60 * 1000).toISOString(),
        });
    }),

    // POST /api/chats/user/:chatId/token — WS-токен для DM-чатов
    http.post('*/api/chats/user/:chatId/token', ({ params }) => {
        const { chatId } = params;
        const token = `dm-token-${Date.now()}`;
        return HttpResponse.json({
            token,
            chat_id: chatId,
            chat_type: 'user',
            expires_at: new Date(Date.now() + 60 * 1000).toISOString(),
        });
    }),

    // POST /api/chats/user — создание/переиспользование глобального DM-чата
    http.post('*/api/chats/user', async ({ request }) => {
        const body = await request.json() as { target_user_id: string };
        const targetId = body.target_user_id;
        const knownContacts: Record<string, { display_name: string; avatar_url: string; email: string }> = {
            'u-2': { display_name: 'Анна К.', avatar_url: 'https://i.pravatar.cc/80?img=5', email: 'anna@example.com' },
            'u-3': { display_name: 'Максим Д.', avatar_url: 'https://i.pravatar.cc/80?img=68', email: 'max@example.com' },
            'u-4': { display_name: 'Елена С.', avatar_url: 'https://i.pravatar.cc/80?img=32', email: 'elena@example.com' },
            'u-5': { display_name: 'Дмитрий В.', avatar_url: 'https://i.pravatar.cc/80?img=57', email: 'dmitry@example.com' },
            'u-6': { display_name: 'Ольга П.', avatar_url: 'https://i.pravatar.cc/80?img=47', email: 'olga@example.com' },
            'u-7': { display_name: 'Сергей Н.', avatar_url: 'https://i.pravatar.cc/80?img=60', email: 'sergey@example.com' },
        };
        const known = knownContacts[targetId];
        const chatId = buildMockGlobalUserChatId(targetId);
        return HttpResponse.json({
            token: `dm-token-${Date.now()}`,
            expires_at: new Date(Date.now() + 5 * 60 * 1000).toISOString(),
            chat_id: chatId,
            chat_type: 'user',
            participant: {
                user_id: targetId,
                display_name: known?.display_name ?? `Пользователь ${targetId.slice(0, 6)}`,
                avatar_url: known?.avatar_url,
                email: known?.email,
            },
        }, { status: 201 });
    }),

    // GET /api/v1/chats/:chatType/:chatId/messages
    http.get('*/api/v1/chats/:chatType/:chatId/messages', ({ params }) => {
        const { chatType, chatId } = params;
        const messages = getChatMessages(chatType as string, chatId as string);
        return HttpResponse.json({ messages });
    }),

    // POST /api/v1/chats/:chatType/:chatId/messages
    http.post('*/api/v1/chats/:chatType/:chatId/messages', async ({ params, request }) => {
        const { chatType, chatId } = params;
        const messages = getChatMessages(chatType as string, chatId as string);
        const contentType = request.headers.get('content-type') || '';
        let content = '';
        let attachments: MockChatAttachment[] | undefined;

        if (contentType.includes('multipart/form-data')) {
            const formData = await request.formData();
            content = String(formData.get('content') || '');
            const incomingFiles = formData.getAll('attachments').filter((item): item is File => item instanceof File);
            attachments = buildMockChatAttachments(chatType as string, chatId as string, incomingFiles);
        } else {
            const body = await request.json() as { content: string };
            content = body.content || '';
        }

        if (!content.trim() && (!attachments || attachments.length === 0)) {
            return HttpResponse.json({ error: 'Нужно передать текст сообщения или хотя бы один файл' }, { status: 400 });
        }

        const newMsg: MockChatMessage = {
            id: `msg-${Date.now()}`,
            chat_id: chatId as string,
            chat_type: chatType as string,
            content,
            created_at: new Date().toISOString(),
            sender: {
                user_id: 'u-1',
                display_name: 'Вы',
                avatar_url: 'https://i.pravatar.cc/80?img=12',
                role: 'member',
            },
            attachments,
        };
        messages.push(newMsg);
        return HttpResponse.json(newMsg, { status: 201 });
    }),

    // GET /api/v1/chats/:chatType/:chatId/attachments/:storageName
    http.get('*/api/v1/chats/:chatType/:chatId/attachments/:storageName', ({ params }) => {
        const key = buildMockChatAttachmentKey(
            params.chatType as string,
            params.chatId as string,
            params.storageName as string,
        );
        const storedAttachment = mockChatAttachmentStore[key];

        if (!storedAttachment) {
            return HttpResponse.json({ error: 'Вложение не найдено' }, { status: 404 });
        }

        const contentTypeHeader = storedAttachment.attachment.content_type || storedAttachment.file.type || 'application/octet-stream';
        const disposition = contentTypeHeader.startsWith('image/') ? 'inline' : 'attachment';

        return new HttpResponse(storedAttachment.file, {
            status: 200,
            headers: {
                'Content-Type': contentTypeHeader,
                'Content-Disposition': `${disposition}; filename="${storedAttachment.attachment.file_name || 'attachment.bin'}"`,
                'Cache-Control': 'private, no-store',
                'X-Content-Type-Options': 'nosniff',
            },
        });
    }),

    // PUT /api/v1/chats/messages/:messageId
    http.put('*/api/v1/chats/messages/:messageId', async ({ params, request }) => {
        const { messageId } = params;
        const body = await request.json() as { content: string };
        // Ищем сообщение во всех чатах
        for (const key of Object.keys(mockChatStore)) {
            const messages = mockChatStore[key];
            const idx = messages.findIndex(m => m.id === messageId);
            if (idx !== -1) {
                messages[idx] = {
                    ...messages[idx],
                    content: body.content,
                    edited_at: new Date().toISOString(),
                };
                return HttpResponse.json(messages[idx]);
            }
        }
        return HttpResponse.json({ error: 'Сообщение не найдено' }, { status: 404 });
    }),

    // ─── Notification Handlers ───

    // GET /api/notifications/settings/grid
    http.get('*/api/notifications/settings/grid', () => {
        const slotBase = '2026-01-01T00:00:00Z';
        const slots = [
            { id: 'slot-1', hour: 9, minute: 0, label: 'Утро', created_at: slotBase, updated_at: slotBase },
            { id: 'slot-2', hour: 12, minute: 0, label: 'Полдень', created_at: slotBase, updated_at: slotBase },
            { id: 'slot-3', hour: 18, minute: 0, label: 'Вечер', created_at: slotBase, updated_at: slotBase },
            { id: 'slot-4', hour: 22, minute: 0, label: 'Ночь', created_at: slotBase, updated_at: slotBase },
        ];
        return HttpResponse.json({ slots, total: slots.length });
    }),

    // GET /api/notifications/settings/:userId
    http.get('*/api/notifications/settings/:userId', ({ params }) => {
        const { userId } = params;
        const saved = localStorage.getItem(`mock_notif_settings_${userId}`);
        const defaults = {
            user_id: userId,
            email_enabled: true,
            consent_granted: true,
            timezone: 'Europe/Moscow',
            delivery_hour: 9,
            delivery_slot_id: 'slot-1',
            updated_at: new Date().toISOString(),
        };
        const global_settings = saved ? { ...defaults, ...JSON.parse(saved) } : defaults;
        return HttpResponse.json({
            global_settings,
            scope_preferences: getMockScopePreferences(String(userId)),
        });
    }),

    // PUT /api/notifications/settings/global
    http.put('*/api/notifications/settings/global', async ({ request }) => {
        const body = await request.json() as NotificationSettingsPayload;
        const { user_id } = body;
        const updated = { ...body, updated_at: new Date().toISOString() };
        localStorage.setItem(`mock_notif_settings_${user_id}`, JSON.stringify(updated));
        return HttpResponse.json(updated);
    }),

    // PUT /api/notifications/settings/:scopeType/:scopeId
    http.put('*/api/notifications/settings/:scopeType/:scopeId', async ({ params, request }) => {
        const body = await request.json() as NotificationSettingsPayload;
        const { scopeType, scopeId } = params;
        const updated = {
            ...body,
            scope_type: scopeType,
            scope_id: scopeId,
            updated_at: new Date().toISOString(),
        };
        const preferences = getMockScopePreferences(body.user_id);
        const nextPreferences = [
            updated,
            ...preferences.filter((preference) => (
                preference.scope_type !== scopeType || preference.scope_id !== scopeId
            )),
        ];
        localStorage.setItem(getNotificationScopesKey(body.user_id), JSON.stringify(nextPreferences));
        return HttpResponse.json(updated);
    }),

    // DELETE /api/notifications/settings/:scopeType/:scopeId
    http.delete('*/api/notifications/settings/:scopeType/:scopeId', ({ params, request }) => {
        const { scopeType, scopeId } = params;
        const url = new URL(request.url);
        const userId = url.searchParams.get('user_id') || mockUser.id;
        const preferences = getMockScopePreferences(userId);
        const nextPreferences = preferences.filter((preference) => (
            preference.scope_type !== scopeType || preference.scope_id !== scopeId
        ));

        localStorage.setItem(getNotificationScopesKey(userId), JSON.stringify(nextPreferences));
        return HttpResponse.json({ deleted: nextPreferences.length !== preferences.length });
    }),

    // GET /api/notifications/notices/:userId
    http.get('*/api/notifications/notices/:userId', ({ params, request }) => {
        const userId = String(params.userId);
        const url = new URL(request.url);
        const onlyActive = url.searchParams.get('only_active') === 'true';
        const notices = getMockNotices(userId)
            .filter((notice) => !onlyActive || !notice.acknowledged_at);

        return HttpResponse.json({
            user_id: userId,
            notices,
            total: notices.length,
        });
    }),

    // POST /api/notifications/notices/:noticeId/ack
    http.post('*/api/notifications/notices/:noticeId/ack', ({ params, request }) => {
        const noticeId = String(params.noticeId);
        const url = new URL(request.url);
        const userId = url.searchParams.get('user_id') || mockUser.id;
        const notices = getMockNotices(userId).map((notice) => (
            notice.id === noticeId
                ? { ...notice, acknowledged_at: notice.acknowledged_at ?? new Date().toISOString() }
                : notice
        ));

        saveMockNotices(userId, notices);
        return HttpResponse.json({ acknowledged: true });
    }),

    // ─── Task Analysis Handlers ───

    // GET /api/projects/:projectId/boards/:boardId/tasks/:taskId/analysis
    http.get('*/api/projects/:projectId/boards/:boardId/tasks/:taskId/analysis', ({ params, request }) => {
        try {
            const { boardId, taskId } = params;
            const url = new URL(request.url);
            const includeSubtasks = url.searchParams.get('include_subtasks') === 'true';
            const extraTaskIds = url.searchParams
                .getAll('task_ids')
                .flatMap(value => value.split(','))
                .map(value => value.trim())
                .filter(Boolean);

            const scopeTaskIds = resolveAnalysisScope(
                taskId as string,
                boardId as string,
                extraTaskIds,
                includeSubtasks
            );

            return HttpResponse.json(
                buildAnalysisReport(taskId as string, scopeTaskIds, includeSubtasks),
                { status: 200 }
            );
        } catch (error) {
            if (error instanceof Error && error.message === 'task_not_found') {
                return HttpResponse.json({ message: 'task not found' }, { status: 404 });
            }
            return HttpResponse.json({ message: 'invalid analysis query' }, { status: 400 });
        }
    }),

    // PUT /api/projects/:projectId/boards/:boardId/tasks/:taskId/analysis
    http.put('*/api/projects/:projectId/boards/:boardId/tasks/:taskId/analysis', async ({ params, request }) => {
        try {
            const { boardId, taskId } = params;
            const body = await request.json() as {
                include_subtasks?: boolean;
                task_ids?: string[];
                kano?: { status?: string; rating?: number; comment?: string };
                moscow?: { status?: string; rating?: number; comment?: string };
            };

            if (!body.kano && !body.moscow) {
                return HttpResponse.json({ message: 'analysis payload is empty' }, { status: 400 });
            }

            const scopeTaskIds = resolveAnalysisScope(
                taskId as string,
                boardId as string,
                body.task_ids ?? [],
                Boolean(body.include_subtasks)
            );

            const normalizedKano = body.kano ? {
                status: body.kano.status ? normalizeKanoStatus(body.kano.status) : (() => { throw new Error('invalid_kano_status'); })(),
                rating: normalizeAnalysisRating(body.kano.rating),
                comment: normalizeAnalysisComment(body.kano.comment),
            } : undefined;

            const normalizedMoscow = body.moscow ? {
                status: body.moscow.status ? normalizeMoscowStatus(body.moscow.status) : (() => { throw new Error('invalid_moscow_status'); })(),
                rating: normalizeAnalysisRating(body.moscow.rating),
                comment: normalizeAnalysisComment(body.moscow.comment),
            } : undefined;

            for (const scopeTaskId of scopeTaskIds) {
                const current = taskAnalysis[scopeTaskId] ?? {};

                if (normalizedKano) {
                    current.kano = {
                        ...(current.kano ?? {}),
                        status: normalizedKano.status,
                        rating: normalizedKano.rating ?? current.kano?.rating,
                        comment: normalizedKano.comment ?? current.kano?.comment,
                    };
                }

                if (normalizedMoscow) {
                    current.moscow = {
                        ...(current.moscow ?? {}),
                        status: normalizedMoscow.status,
                        rating: normalizedMoscow.rating ?? current.moscow?.rating,
                        comment: normalizedMoscow.comment ?? current.moscow?.comment,
                    };
                }

                taskAnalysis[scopeTaskId] = current;
            }

            saveTaskAnalysis();
            return HttpResponse.json(
                buildAnalysisReport(taskId as string, scopeTaskIds, Boolean(body.include_subtasks))
            );
        } catch (error) {
            if (error instanceof Error && error.message === 'task_not_found') {
                return HttpResponse.json({ message: 'task not found' }, { status: 404 });
            }
            return HttpResponse.json({ message: 'invalid analysis payload' }, { status: 400 });
        }
    }),
];

// ─── WebSocket Handlers ───
/**
 * Публичный экспорт chatWs.
 */
export const chatWs = ws.link('ws://*/api/v1/chats/:chatType/:chatId/ws');

handlers.push(
    chatWs.addEventListener('connection', ({ client, params }) => {
        const { chatType, chatId } = params;

        client.addEventListener('message', (event) => {
            try {
                // Извлекаем контент, как отправляет useWebSocketChat: { content: string }
                // Имитация бэкенда ws_handlers.go
                const body = JSON.parse(event.data as string) as { content: string };
                if (!body.content) return;

                const messages = getChatMessages(chatType as string, chatId as string);
                const now = new Date().toISOString();
                const newMsg: MockChatMessage = {
                    id: `msg-${Date.now()}`,
                    chat_id: chatId as string,
                    chat_type: chatType as string,
                    content: body.content,
                    created_at: now,
                    sender: {
                        user_id: 'u-1',
                        display_name: 'Вы',
                        avatar_url: 'https://i.pravatar.cc/80?img=12',
                        role: 'member',
                    },
                };
                messages.push(newMsg);

                // Рассылаем всем подключенным клиентам в формате Event (type = message.created)
                const eventPayload = {
                    type: 'message.created',
                    message: newMsg,
                };
                chatWs.broadcast(JSON.stringify(eventPayload));
            } catch (err) {
                console.error('[Mock WS] Не удалось обработать сообщение', err);
            }
        });
    })
);

// ─── Split service WebSocket ───
/**
 * Публичный экспорт splitTaskWs.
 */
export const splitTaskWs = ws.link('ws://*/split-ws/:taskId');

handlers.push(
    splitTaskWs.addEventListener('connection', ({ client, params }) => {
        const taskId = String(params.taskId);
        const splitTask = mockSplitTasks[taskId];

        if (splitTask?.status === 'DONE' || splitTask?.status === 'ERROR') {
            client.send(JSON.stringify(splitTask));
        }

        client.addEventListener('message', () => {
            // Mock-сервер принимает keepalive-сообщения так же молча, как реальный split endpoint.
        });
    })
);

// ─── Project / Board WebSocket (read-only, события от project-service) ───
/**
 * Публичный экспорт projectWs.
 */
export const projectWs = ws.link('ws://*/api/projects/:projectId/ws');
/**
 * Публичный экспорт boardWs.
 */
export const boardWs = ws.link('ws://*/api/projects/:projectId/boards/:boardId/ws');

handlers.push(
    // Проект: клиент только получает события, ничего не отправляет
    projectWs.addEventListener('connection', ({ client, params }) => {
        const { projectId } = params;
        console.log(`[Mock WS] Подключен клиент к project:${projectId}`);

        client.addEventListener('close', () => {
            console.log(`[Mock WS] Отключен клиент от project:${projectId}`);
        });
    }),

    // Доска: клиент только получает события, ничего не отправляет
    boardWs.addEventListener('connection', ({ client, params }) => {
        const { projectId, boardId } = params;
        console.log(`[Mock WS] Подключен клиент к board:${boardId} (project:${projectId})`);

        client.addEventListener('close', () => {
            console.log(`[Mock WS] Отключен клиент от board:${boardId}`);
        });
    })
);

