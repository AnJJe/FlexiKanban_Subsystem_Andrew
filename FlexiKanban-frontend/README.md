# FlexiKanban Frontend

Веб-приложение для управления проектами по методологии Kanban. Позволяет создавать проекты, доски, колонки и задачи с drag-and-drop, real-time синхронизацией через WebSocket, встроенным чатом, файловым менеджером и аналитикой задач (Kano / MoSCoW).

**Целевая аудитория:** команды и индивидуальные пользователи, которым нужен гибкий инструмент для визуального управления задачами.

### Ключевые возможности

- Канбан-доски с перетаскиванием колонок и задач (drag-and-drop)
- Real-time обновления через WebSocket (изменения других участников отображаются мгновенно)
- Система проектов с приглашениями участников
- Встроенный чат (личные сообщения, чаты задач/досок/проектов)
- Файловый менеджер для задач и досок
- Аналитика задач по моделям Kano и MoSCoW
- Тегирование задач
- Разделение задач на части с помощью внешнего ML-сервиса
- Управление активными сессиями в профиле (просмотр и завершение)
- Профиль пользователя с аватаром и настройками уведомлений
- Светлая и тёмная темы
- Анимированные переходы между страницами
- Интерактивный Three.js фон (с возможностью переключения на оптимизированный CSS-градиент)
- Splash-экран при загрузке приложения
- Полный auth-цикл: регистрация, подтверждение email, вход, восстановление пароля
- Автоматический refresh JWT-токенов

---

## Оглавление

1. [Стек технологий](#стек-технологий)
2. [Требования](#требования)
3. [Установка и запуск](#установка-и-запуск)
4. [Переменные окружения](#переменные-окружения)
5. [Архитектура проекта](#архитектура-проекта)
6. [Структура проекта](#структура-проекта)
7. [Маршрутизация](#маршрутизация)
8. [Работа с API](#работа-с-api)
9. [Управление состоянием](#управление-состоянием)
10. [UI, стили и дизайн-система](#ui-стили-и-дизайн-система)
11. [Код-стайл и соглашения](#код-стайл-и-соглашения)
12. [Тестирование и мокирование](#тестирование-и-мокирование)
13. [Качество кода](#качество-кода)
14. [CI/CD](#cicd)
15. [Документация и инструменты](#документация-и-инструменты)
16. [Процесс разработки](#процесс-разработки)
17. [Частые проблемы и решения](#частые-проблемы-и-решения)

---

## Стек технологий

### Основные технологии

| Технология | Версия | Назначение |
|---|---|---|
| React | 18.3 | UI-библиотека (SPA) |
| TypeScript | ~5.6 | Статическая типизация |
| Vite | 6.x | Сборщик и dev-сервер с HMR |
| React Router | 7.x | Клиентская маршрутизация (SPA) |

### UI и стилизация

| Технология | Версия | Назначение |
|---|---|---|
| MUI (Material UI) | 6.4 | Компонентная библиотека (Dialog, Icons, Autocomplete и др.) |
| Emotion | 11.x | CSS-in-JS движок для MUI |
| Sass (SCSS) | 1.83 | Препроцессор стилей, CSS Modules |
| Framer Motion | 12.x | Анимации переходов страниц, тостов, модалок |
| GSAP | 3.12 | Продвинутые анимации (splash-экран) |
| Three.js | 0.173 | Интерактивный 3D-фон (LiquidEther) |

### Сетевой слой и данные

| Технология | Версия | Назначение |
|---|---|---|
| Axios | 1.13 | HTTP-клиент с interceptors и refresh-токенами |
| WebSocket (native) | — | Real-time обновления досок и проектов |

### Drag-and-Drop

| Технология | Версия | Назначение |
|---|---|---|
| @dnd-kit/core | 6.3 | Ядро drag-and-drop |
| @dnd-kit/sortable | 10.x | Сортировка колонок и задач |
| array-move | 4.x | Утилита перемещения элементов в массиве |

### Разработка и качество

| Технология | Версия | Назначение |
|---|---|---|
| ESLint | 9.x | Линтинг (flat config + typescript-eslint) |
| MSW | 2.x | Mock Service Worker для автономной разработки без бэкенда |
| vite-tsconfig-paths | 5.x | Поддержка path aliases из tsconfig |

---

## Требования

| Компонент | Минимальная версия | Рекомендуемая |
|---|---|---|
| Node.js | 18+ | 22.x (используется в CI) |
| npm | 9+ | 10+ |
| Браузер | Любой современный (Chrome, Firefox, Safari, Edge) | — |

> Пакетный менеджер — **npm** (в CI используется `npm ci`). Lockfile: `package-lock.json`.

---

## Установка и запуск

### Клонирование

```bash
git clone <repository-url>
cd FlexiKanban-frontend
```

### Установка зависимостей

```bash
npm install
```

### Настройка окружения

```bash
cp .env.example .env
```

Отредактируйте `.env` — подробности в разделе [Переменные окружения](#переменные-окружения).

### Команды

| Команда | Описание |
|---|---|
| `npm run dev` | Запуск dev-сервера Vite с HMR |
| `npm run host` | Dev-сервер, доступный по сети (`--host`) |
| `npm run build` | Проверка типов (`tsc -b`) + продакшн-сборка Vite |
| `npm run typecheck` | Только проверка типов (`tsc -b --pretty false`) |
| `npm run lint` | Запуск ESLint |
| `npm run preview` | Предпросмотр собранного билда локально |

### Быстрый старт (с моками, без бэкенда)

```bash
# 1. Установить зависимости
npm install

# 2. Включить моки в .env
echo "VITE_USE_MOCKS=true" > .env

# 3. Запустить dev-сервер
npm run dev
```

Тестовые учётные данные для MSW: `user@example.com` / `password`.

---

## Переменные окружения

Файл `.env` в корне проекта (шаблон — `.env.example`).

| Переменная | Обязательна | Пример | Назначение |
|---|---|---|---|
| `VITE_USE_MOCKS` | Нет | `true` | Включает MSW (Mock Service Worker). При `true` все API-запросы перехватываются локальными хендлерами |
| `VITE_API_URL` | Нет | `http://192.168.0.2` | URL основного бэкенда. Vite dev-сервер проксирует `/api/*` на этот адрес. По умолчанию: `http://localhost:8080` |
| `VITE_SPLIT_SERVICE_URL` | Нет | `http://127.0.0.1:8000` | URL ML-сервиса разделения задач. Vite проксирует `/split-api/*` на этот адрес. По умолчанию: `http://127.0.0.1:8000` |

> Все переменные должны начинаться с `VITE_` — это требование Vite для доступа через `import.meta.env`.

### Пример `.env`

```env
VITE_USE_MOCKS=true
VITE_API_URL=http://192.168.0.2
VITE_SPLIT_SERVICE_URL=http://127.0.0.1:8000
```

---

## Архитектура проекта

### Общий подход

Приложение построено как **SPA (Single Page Application)** на React с клиентской маршрутизацией. Архитектурный паттерн — **MVP (Model-View-Presenter)** на уровне каждой страницы:

```
index.tsx (Container) → hooks/usePageName.ts (Presenter) → views/PageName.view.tsx (View)
```

- **Container** (`index.tsx`) — точка входа страницы, связывает presenter и view.
- **Presenter** (`hooks/use*.ts`) — вся бизнес-логика, вызовы API, управление состоянием.
- **View** (`views/*.tsx`) — чистый UI-компонент, получает данные и колбеки через пропсы.

### Принципы организации

- **Колокация**: типы, API-модули и компоненты, специфичные для страницы, лежат рядом с ней.
- **Один источник истины для API**: один модуль на доменную сущность.
- **Context isolation**: провайдер, хук и типы контекста — в отдельных файлах (для корректного React Fast Refresh).
- **Code splitting**: все страницы загружаются через `React.lazy` + `Suspense`.
- **Preloading**: при авторизации заранее подгружаются рабочие страницы (projects, project, board, profile).
- **Design tokens first**: все цвета и отступы объявляются в SCSS-переменных до использования.

### Ключевые слои

```
src/
├── main.tsx                    # Точка входа: тема → MSW → AuthProvider → React render
├── App.tsx                     # Корневой компонент: провайдеры, роутер, layout
├── scripts/
│   ├── api/                    # Глобальные API-модули (apiClient, auth, boards, chat)
│   ├── context/                # React-контексты (Auth, Toast, Background)
│   ├── hooks/                  # Глобальные хуки (useWebSocket)
│   ├── types/                  # Глобальные типы (auth, board, chat, wsEvents)
│   ├── utils/                  # Утилиты (mediaUrl, authFormError)
│   ├── components/             # Переиспользуемые компоненты
│   ├── pages/                  # Страницы приложения (MVP-модули)
│   └── mocks/                  # MSW хендлеры и настройка
```

---

## Структура проекта

```
FlexiKanban-frontend/
├── .github/
│   └── workflows/
│       └── deploy-frontend.yml        # CI/CD: сборка и деплой на сервер
├── public/
│   ├── favicon.ico
│   ├── logo.jpg
│   ├── mockServiceWorker.js           # MSW service worker
│   └── pdf/                           # Публичные документы (политика, соглашение)
├── src/
│   ├── main.tsx                       # Точка входа приложения
│   ├── App.tsx                        # Корневой компонент
│   ├── before.ts                      # Splash-экран (анимация при загрузке)
│   ├── index.scss                     # Глобальные стили
│   ├── vite-env.d.ts                  # Типы Vite env
│   ├── css/
│   │   ├── notifications.scss         # Стили toast-уведомлений
│   │   └── parametrs/
│   │       ├── parametrs.scss         # Дизайн-токены: цвета, отступы, темы
│   │       ├── animations.scss        # Анимации
│   │       └── basic-mixins.scss      # SCSS миксины
│   └── scripts/
│       ├── api/                       # Глобальные API-модули
│       │   ├── apiClient.ts           # Axios-инстанс, interceptors, token refresh
│       │   ├── auth.ts                # Эндпоинты авторизации (/api/users)
│       │   ├── boards.ts             # API досок
│       │   ├── chatApi.ts            # API чат-сервиса
│       │   ├── wsTokenApi.ts         # Получение WS-токенов
│       │   ├── projectInvitations.ts # API приглашений в проект
│       ├── context/                   # React-контексты
│       │   ├── AuthContext.tsx         # Провайдер авторизации
│       │   ├── auth-context.ts        # Типы и createContext
│       │   ├── useAuth.ts             # Хук useAuth()
│       │   ├── ToastContext.tsx        # Провайдер уведомлений
│       │   ├── toast-context.ts       # Типы и createContext
│       │   ├── useToast.ts            # Хук useToast()
│       │   ├── BackgroundContext.tsx   # Провайдер фона
│       │   ├── background-context.ts  # Типы и createContext
│       │   └── useBackground.ts       # Хук useBackground()
│       ├── hooks/
│       │   └── useWebSocket.ts        # WebSocket-хук для real-time обновлений
│       ├── types/                     # Глобальные типы
│       │   ├── auth.ts                # UserProfile, UpdateUserRequest
│       │   ├── board.ts               # Board, BoardTemplate
│       │   ├── boardFile.ts           # Типы файлов доски
│       │   ├── projectFile.ts         # Типы файлов проекта
│       │   ├── chat.ts                # ChatMessageResponse, WSTokenResponse
│       │   └── wsEvents.ts            # Типы WebSocket-событий
│       ├── utils/
│       │   ├── mediaUrl.ts            # Нормализация URL медиафайлов
│       │   └── authFormError.ts       # Обработка ошибок auth-форм
│       ├── components/                # Переиспользуемые компоненты
│       │   ├── layouts/
│       │   │   ├── animated-routes/   # Маршрутизация с анимацией
│       │   │   ├── header/            # Хедер (навигация, тема, DM)
│       │   │   ├── footer/            # Футер
│       │   │   ├── main/              # Обёртка контента
│       │   │   └── page-transition/   # Анимация переходов
│       │   ├── modals/                # BaseModal, DeleteConfirmationModal
│       │   ├── chat/                  # DirectMessagesModal, ChatPanel
│       │   ├── files-widget/          # Виджет файлов
│       │   ├── background/            # LiquidEther (Three.js фон)
│       │   ├── auth/                  # Общие стили auth-страниц
│       │   ├── button/                # Компонент кнопки
│       │   ├── input-field/           # Компонент текстового поля
│       │   ├── themes/                # Система тем (light/dark)
│       │   ├── SecureAvatar.tsx        # Аватар с авторизованной загрузкой
│       │   ├── SecureImage.tsx         # Изображение с обработкой ошибок
│       │   ├── PageFallback.tsx        # Заглушка при lazy-загрузке
│       │   ├── SearchSuggestionsField.tsx # Поисковое поле с выпадающими подсказками
│       │   └── AnimatedAutocompletePopper.tsx
│       ├── mocks/
│       │   ├── browser.ts             # Инициализация MSW worker
│       │   └── handlers.ts            # Mock-хендлеры для всех API
│       └── pages/                     # Страницы приложения
│           ├── landing/               # Лендинг (неавторизованные)
│           ├── login/                 # Вход
│           ├── registration/          # Регистрация
│           ├── forgot-password/       # Запрос сброса пароля
│           ├── reset-password/        # Установка нового пароля
│           ├── email-confirmation/    # Подтверждение email
│           ├── projects/              # Список проектов
│           ├── project/               # Страница проекта (доски)
│           ├── project-invitation/    # Приглашение в проект
│           ├── board/                 # Канбан-доска
│           ├── profile/               # Профиль пользователя
│           ├── about/                 # О проекте
│           └── contacts/              # Контакты
├── .env.example                       # Шаблон переменных окружения
├── .gitignore
├── eslint.config.js                   # ESLint flat config
├── tsconfig.json                      # Корневой TS-конфиг
├── tsconfig.app.json                  # TS-конфиг приложения (strict)
├── vite.config.ts                     # Конфиг Vite (proxy, plugins)
└── package.json
```

### Структура страницы (на примере Board)

Каждая страница следует единому MVP-паттерну:

```
board/
├── index.tsx                  # Container: связывает presenter и view
├── hooks/
│   ├── useBoard.ts            # Presenter: загрузка данных, DnD-логика, CRUD
│   ├── useTaskAnalysis.ts     # Дополнительный хук: аналитика Kano/MoSCoW
│   └── useTaskSplit.ts        # Хук: разделение задачи через ML-сервис
├── views/
│   ├── BoardPage.tsx          # Основной view
│   ├── BoardPageHeader.tsx    # Заголовок доски, поиск
│   ├── BoardPageSkeleton.tsx  # Скелетон загрузки
│   ├── BoardColumnsSection.tsx# DnD-контекст колонок
│   ├── KanbanColumn.tsx       # Одна колонка с задачами
│   ├── TaskCard.tsx           # Карточка задачи (draggable)
│   └── BoardFilesWidget.tsx   # Виджет файлов доски
├── components/
│   ├── AddColumnModal.tsx     # Модалка создания колонки
│   ├── QuickAddTaskModal.tsx  # Быстрое создание задачи
│   ├── TaskDetailModal.tsx    # Детали задачи (файлы, backend-поля, аналитика)
│   ├── TaskFilesPanel.tsx     # Панель файлов задачи
│   ├── TaskSplitSection.tsx   # Секция разделения задачи (ML-сервис)
│   └── CreateSubProjectModal.tsx
├── types/
│   └── board.ts               # Типы: KanbanColumn, KanbanTask, TaskFile и др.
├── api/
│   ├── boardsApi.ts           # GET доски
│   ├── columnsApi.ts          # CRUD колонок
│   ├── tasksApi.ts            # Поиск, CRUD, перемещение задач
│   ├── boardFilesApi.ts       # Файлы доски
│   ├── analysisApi.ts         # Аналитика Kano/MoSCoW
│   ├── taskSplitApi.ts        # API ML-сервиса разделения задач
│   └── index.ts               # Barrel export
└── utils/
    └── boardDnd.ts            # Утилиты drag-and-drop
```

---

## Маршрутизация

Маршрутизация реализована через **React Router v7** с анимацией переходов через **Framer Motion** (`AnimatePresence`, mode `"wait"`).

### Категории маршрутов

#### Публичные (доступны всем)

| Маршрут | Страница |
|---|---|
| `/about` | О проекте |
| `/contacts` | Контакты |
| `/invite` | Приглашение в проект |

#### Auth-маршруты (только для неавторизованных; авторизованные перенаправляются на `/`)

| Маршрут | Страница |
|---|---|
| `/login` | Вход |
| `/register` | Регистрация |
| `/forgot-password` | Запрос сброса пароля |
| `/reset-password` | Установка нового пароля |
| `/email-confirmation` | Подтверждение email |

#### Защищённые (только для авторизованных)

| Маршрут | Страница |
|---|---|
| `/` | Список проектов |
| `/profile` | Профиль пользователя |
| `/projects` | Список проектов |
| `/projects/:projectId` | Страница проекта (доски) |
| `/projects/:projectId/boards/:boardId` | Канбан-доска |

#### Поведение по умолчанию

- **Неавторизованный** пользователь на `/` видит лендинг; любой неизвестный путь редиректит на `/`.
- **Авторизованный** пользователь на `/` видит список проектов; неизвестный путь редиректит на `/`.
- При авторизации предзагружаются: projects, project, board, profile.

### Code splitting

Все страницы загружаются через `React.lazy()` с `<Suspense fallback={<PageFallback />}>`. Это минимизирует размер начального бандла.

---

## Работа с API

### HTTP-клиент

Централизованный axios-инстанс в `src/scripts/api/apiClient.ts`:

- **Base URL**: `/api`
- **Проксирование**: Vite dev-сервер проксирует `/api/*` на `VITE_API_URL`
- **Credentials**: `withCredentials: true` (HttpOnly cookie для refresh-токена)

### Interceptors

#### Request interceptor
- Автоматически добавляет заголовок `Authorization: Bearer <token>` из `localStorage('access_token')`.
- Для эндпоинтов чат-сервиса JWT не добавляется (используется отдельный `X-Chat-Token`).

#### Response interceptor
- При получении **401/403** автоматически запускает обновление токена через `POST /api/users/auth/refresh`.
- Параллельные запросы во время обновления токена ставятся в очередь и повторяются после успешного refresh.
- При неудачном refresh — диспатчится событие `auth:logout`, пользователь разлогинивается.

### Поток авторизации

```
1. Логин:  POST /api/users/auth/login
           → accessToken сохраняется в localStorage
           → refreshToken устанавливается бэкендом как HttpOnly cookie

2. Refresh: при 401/403 → POST /api/users/auth/refresh
           → новый accessToken → повтор оригинального запроса

3. Логаут:  POST /api/users/auth/logout
           → access_token удаляется из localStorage
           → refresh cookie очищается на сервере
```

### API-модули

| Модуль | Base URL | Назначение |
|---|---|---|
| `auth.ts` | `/api/users` | Регистрация, логин, логаут, профиль, сброс пароля |
| `boards.ts` | `/api/projects` | Управление досками |
| `chatApi.ts` | `/api/v1/chats` | Чат-сервис (DM, сообщения, токены) |
| `wsTokenApi.ts` | `/api/projects` | Получение short-lived WebSocket-токенов |
| `projectInvitations.ts` | `/api/projects` | Приглашения в проект |

`apiClient.ts` экспортирует два axios-инстанса: `apiClient` (основной бэкенд, `/api`) и `splitApiClient` (ML-сервис разделения задач, `/split-api`). Оба используют общую очередь для refresh-токенов.

Каждая страница может содержать собственные API-модули в папке `api/` (например, `board/api/tasksApi.ts`).

### WebSocket

Хук `useWebSocket` (`src/scripts/hooks/useWebSocket.ts`):

1. Получает short-lived WS-токен через REST API.
2. Устанавливает WebSocket-соединение: `/api/projects/{id}/ws?token={token}` (проект) или `/api/projects/{id}/boards/{boardId}/ws?token={token}` (доска).
3. Фильтрует собственные события (обновления от текущего пользователя игнорируются — они уже применены оптимистично).
4. Автоматически переподключается через 5 секунд при разрыве соединения.

**Типы событий** (`src/scripts/types/wsEvents.ts`):
- Уровень проекта: `project.*`, `board.created/updated/deleted/reordered`
- Уровень доски: `board.*`, `column.*`, `task.*`

### Vite proxy

Dev-сервер проксирует:
- `/api/*` → `VITE_API_URL` (HTTP)
- `/api/projects/*/ws` → автоматически конвертируется в `ws://` / `wss://`
- `/api/v1/chats/*/ws` → WebSocket чат-сервиса
- `/avatars/*` → сервис пользователей (аватары)
- `/split-api/*` → `VITE_SPLIT_SERVICE_URL` (ML-сервис разделения задач; префикс `/split-api` обрезается при проксировании)

---

## Управление состоянием

### Подход

Проект **не использует** глобальный стейт-менеджер (Redux, Zustand, MobX). Вместо этого:

| Тип состояния | Решение | Примеры |
|---|---|---|
| **Глобальное** | React Context | Авторизация (`AuthContext`), уведомления (`ToastContext`), фон (`BackgroundContext`) |
| **Локальное (страницы)** | Custom hooks (presenter) | `useBoard`, `useProjects`, `useProfile` — useState/useEffect внутри хука |
| **Серверное** | Прямые axios-вызовы в presenter hooks | Загрузка данных при монтировании, оптимистичные обновления |
| **Кросс-табовое** | `localStorage` + `storage` event | Тема (light/dark), токен авторизации |

### Контексты

| Контекст | Файлы | Назначение |
|---|---|---|
| `AuthContext` | `AuthContext.tsx`, `auth-context.ts`, `useAuth.ts` | Пользователь, `isLoggedIn`, `isLoading`, `login()`, `logout()`, `updateUser()` |
| `ToastContext` | `ToastContext.tsx`, `toast-context.ts`, `useToast.ts` | `addToast(message, severity)` — стакающиеся уведомления с анимацией |
| `BackgroundContext` | `BackgroundContext.tsx`, `background-context.ts`, `useBackground.ts` | Переключение Three.js / CSS-градиент; на мобильных по умолчанию CSS |

### Иерархия провайдеров

```
<StrictMode>
  <StyledEngineProvider>        // MUI: порядок инъекции CSS-in-JS
    <AuthProvider>              // Авторизация (оборачивает всё)
      <App>
        <BackgroundProvider>    // Фон
          <ToastProvider>       // Уведомления
            <DndContext>        // Drag-and-drop (@dnd-kit)
              <BrowserRouter>   // Маршрутизация
                <Header />
                <AnimatedRoutes />
                <Footer />
              </BrowserRouter>
            </DndContext>
          </ToastProvider>
        </BackgroundProvider>
      </App>
    </AuthProvider>
  </StyledEngineProvider>
</StrictMode>
```

---

## UI, стили и дизайн-система

### Подход к стилизации

Используется комбинация:

| Инструмент | Где применяется |
|---|---|
| **SCSS** (plain) | Глобальные стили, auth-страницы (общий `.auth-container`), layout-компоненты |
| **SCSS Modules** (`*.module.scss`) | Страницы (profile, projects, registration, board views) — изоляция стилей |
| **MUI компоненты** | Диалоги, иконки, Autocomplete, переключатели, текстовые поля в модалках |
| **CSS-переменные** | Темизация (все цвета, тени, градиенты объявлены как `--var-name`) |
| **Framer Motion** | Анимации переходов страниц, тостов, модалок |

### Дизайн-токены

Все токены объявлены в `src/css/parametrs/parametrs.scss`:

- **Цвета**: палитра от `$primary-dark` (#1a0030) до `$quinary-light` (#fff5ff)
- **Отступы**: `$section-padding`, `$card-padding-sm/md`
- **Скругления**: `$border-radius-sm/md/lg` (8 / 12 / 16px)
- **Брейкпоинт**: `$breakpoint-md: 768px`
- **Переходы**: `$base-transition`, `--ease-out-quad`
- **Тени**: `--card-shadow`, `--card-hover-shadow`

### Темизация

Две темы: **light** (по умолчанию) и **dark**.

- Реализована через CSS-переменные в `:root` (light) и `[data-theme="dark"]`.
- Переключение: атрибут `data-theme` на `<html>`.
- Сохраняется в `localStorage`, синхронизируется между вкладками через `storage` event.
- Инициализируется **до** первого рендера React (`initializeTheme()` в `main.tsx`).

### Адаптивность

- Основной брейкпоинт: `768px` (мобильные устройства).
- Колонки канбан-доски: горизонтальная прокрутка на десктопе, стакаются вертикально на `<599px`.
- Фон: на мобильных автоматически включается CSS-градиент вместо Three.js.
- Viewport height: поддержка `svh` / `lvh`.

### Accessibility

`Нужно уточнить` — специализированный аудит a11y в проекте не обнаружен. MUI-компоненты обеспечивают базовый уровень доступности (ARIA-атрибуты, фокус-менеджмент).

---

## Код-стайл и соглашения

### Именование

| Сущность | Конвенция | Пример |
|---|---|---|
| Компонент (файл) | PascalCase или camelCase | `BoardPage.tsx`, `header.tsx` |
| Хук | `use` + PascalCase | `useBoard.ts`, `useWebSocket.ts` |
| Типы / интерфейсы | PascalCase | `KanbanTask`, `UserProfile` |
| CSS Module | `*.module.scss` | `profile.module.scss` |
| SCSS файл | kebab-case | `input-field.scss` |
| Контекст | разделение на 3 файла | `FooContext.tsx` + `foo-context.ts` + `useFoo.ts` |

### Правила компонентов

- Каждая страница — отдельная папка в `src/scripts/pages/`.
- Презентационная логика — в хуке (presenter), UI — во view.
- Локальные компоненты (используются только внутри страницы) — в папке `components/`.
- Переиспользуемые компоненты — в `src/scripts/components/`.

### Типизация

- TypeScript **strict mode** включён.
- `noUnusedLocals: true`, `noUnusedParameters: true`.
- `any` допускается только с обоснованием.
- Типы основаны на Swagger-схемах бэкенд-сервисов.

### Комментирование

- **Язык**: только русский.
- **Обязательно**: JSDoc на каждом файле (`@module`, `@description`), на экспортируемых функциях, хуках, компонентах, интерфейсах.
- **Inline-комментарии**: над строкой, для неочевидной логики.

### Антипаттерны (избегать)

- Бизнес-логика во view-компонентах.
- Неиспользуемый код (удалять немедленно).
- Глобальные стили без необходимости (предпочитать CSS Modules).

---

## Тестирование и мокирование

### Тестовый фреймворк

**Не настроен.** В проекте нет unit/integration/e2e тестов (jest, vitest, cypress, playwright не подключены).

### Mock Service Worker (MSW)

Для автономной разработки без бэкенда используется **MSW v2**.

| Файл | Назначение |
|---|---|
| `src/scripts/mocks/browser.ts` | Инициализация `setupWorker` |
| `src/scripts/mocks/handlers.ts` | HTTP-хендлеры для всех API |
| `public/mockServiceWorker.js` | Service Worker (генерируется MSW) |

**Активация**: `VITE_USE_MOCKS=true` в `.env`.

**Покрытие хендлерами**:
- Авторизация (логин, регистрация, логаут, профиль, refresh)
- Управление сессиями (получение списка и завершение сессии)
- Проекты и доски
- Колонки и задачи
- Теги, анализ (Kano, MoSCoW)
- Чат и WebSocket-токены
- Уведомления

**Тестовые учётные данные**: `user@example.com` / `password`.

**Хранение данных**: mock-данные персистятся в `localStorage`.

---

## Качество кода

### ESLint

Конфигурация: `eslint.config.js` (flat config формат ESLint 9).

Включает:
- `@eslint/js` — базовые JS-правила
- `typescript-eslint` — правила для TypeScript
- `eslint-plugin-react-hooks` — правила хуков React
- `eslint-plugin-react-refresh` — проверка совместимости с React Fast Refresh

```bash
npm run lint
```

### TypeScript strict mode

```bash
npm run typecheck
```

Включённые проверки (`tsconfig.app.json`):
- `strict: true`
- `noUnusedLocals: true`
- `noUnusedParameters: true`
- `noFallthroughCasesInSwitch: true`
- `noUncheckedSideEffectImports: true`

### Прочее

| Инструмент | Статус |
|---|---|
| Prettier | Не настроен |
| Stylelint | Не настроен |
| Husky / lint-staged | Не настроены |
| Commitlint | Не настроен |

> Проверка качества перед коммитом выполняется вручную: `npm run lint && npm run build`.

---

## CI/CD

### Pipeline

Файл: `.github/workflows/deploy-frontend.yml`

**Триггер**: push в ветку `main`.

### Этапы

```
1. Checkout repository
2. Setup Node.js 22.17.1
3. npm ci
4. npm run build (tsc + vite build)
5. Загрузка dist/ на сервер через SCP
6. Создание symlink current → новый релиз
7. Очистка старых релизов (оставляет 3 последних)
8. Верификация деплоя
```

### Серверная структура

```
/home/flexikanban/flexikanban-front/
├── releases/
│   ├── release_1/dist/
│   ├── release_2/dist/
│   └── release_3/dist/
├── current → releases/release_3/dist/    # Symlink на актуальный релиз
└── shared/
    └── .env                               # Серверный .env (копируется в релиз)
```

### Nginx (production)

Frontend отдаётся через Nginx с SPA fallback (`try_files $uri /index.html`).

Reverse proxy на микросервисы:

| Путь | Сервис | Порт |
|---|---|---|
| `/api/users/` | User Service | 8080 |
| `/api/email/` | Email Service | 8081 |
| `/api/projects/` | Project Service (HTTP + WS) | 8082 |
| `/api/v1/chats/` | Chat Service (HTTP + WS) | 8086 |
| `/avatars/` | User Service (файлы аватаров) | 8080 |
| `/admin/` | Admin Panel | 8090 |
| `/grafana/` | Grafana (мониторинг) | 3001 |

- `client_max_body_size: 20m`
- WebSocket upgrade поддерживается для project и chat сервисов.

### Окружения

| Окружение | Описание |
|---|---|
| **local** | `npm run dev` с Vite proxy или MSW-моками |
| **production** | Сервер с Nginx, автодеплой из `main` |

> Промежуточные окружения (dev, staging) в CI/CD не обнаружены.

---

## Документация и инструменты

| Инструмент | Статус |
|---|---|
| Storybook | Не подключён |
| Swagger / OpenAPI | Типы основаны на Swagger-схемах бэкенда, но клиент не генерируется автоматически |
| Figma | `Нужно уточнить` |
| Sentry / error tracking | Не подключён |
| Аналитика (GA, Amplitude) | Не подключена |
| i18n | Не подключён (интерфейс на русском) |
| PWA | Не настроен |
| Feature flags | Не обнаружены |
| Мониторинг | Grafana доступна на сервере (`/grafana/`) |

---

## Процесс разработки

### Ветвление

Основная ветка: `main`. Автодеплой при push в `main`.

> Стратегия ветвления (Git Flow, GitHub Flow и т.д.) — `Нужно уточнить`.

### Чеклист перед merge в main

1. `npm run lint` — без ошибок ESLint
2. `npm run typecheck` — без ошибок TypeScript
3. `npm run build` — сборка проходит успешно
4. Неиспользуемый код удалён
5. Комментарии на русском языке добавлены (JSDoc + inline)

---

## Частые проблемы и решения

### Dev-сервер не запускается

```
Error: Cannot find module 'vite'
```

**Решение**: `npm install`

### Ошибки прокси к бэкенду

```
[vite] http proxy error: ECONNREFUSED
```

**Решение**: убедитесь, что `VITE_API_URL` указывает на работающий бэкенд, либо включите моки: `VITE_USE_MOCKS=true`.

### MSW не запускается

```
[MSW] Не удалось запустить Mock Service Worker
```

**Решение**: убедитесь, что файл `public/mockServiceWorker.js` существует. Если нет — сгенерируйте: `npx msw init public/`.

### Ошибки TypeScript при сборке

```bash
npm run typecheck
```

Типичные причины: неиспользуемые переменные (`noUnusedLocals`), неиспользуемые параметры (`noUnusedParameters`). Удалите неиспользуемый код или используйте `_` prefix для параметров.

### WebSocket не подключается в dev-режиме

**Причина**: Vite proxy не находит маршрут WS.

**Решение**: проверьте, что URL соответствует regex-паттернам в `vite.config.ts`.

### 308 Redirect при запросе `/api/projects`

**Причина**: бэкенд требует trailing slash `/api/projects/`.

**Решение**: уже обработано в `vite.config.ts` — путь автоматически перезаписывается.
