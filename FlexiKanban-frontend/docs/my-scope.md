# Зона ответственности по ВКР — FlexiKanban

> Шашков А. И., ИУ6-85Б, ВКРБ 2026
>
> Тема: «Разработка компонентов подсистемы коллективного управления задачами
> веб-приложения управления проектами».

## Зачем нужен этот файл

Это рабочая карта моей зоны ответственности.

Её удобно использовать как:

- опорный документ для расчётно-пояснительной записки;
- черновую карту для технического задания;
- навигатор по исходникам при рисовании схем, диаграмм и таблиц;
- быстрый список ссылок на нужные репозитории, сервисные документы и ключевые файлы.

## Короткая граница ответственности

| Контур | Статус | Что входит в мою зону |
|---|---|---|
| Frontend: информационные страницы | Входит | Landing для гостя, `/about`, `/contacts`, общий публичный UI-контур |
| Frontend: рабочая область доски | Входит | экран доски, колонки, задачи, модальные окна задачи, файлы, анализ, декомпозиция задачи |
| Frontend: чаты | Входит | board/project/task/user chat UI, DM, invite-сценарии, WebSocket/HTTP-логика на клиенте |
| Backend: `project-service-main` | Входит частично | домен досок/колонок/задач, анализ задач, файлы, board/project WebSocket, выдача chat-token, project-scoped user chats |
| Backend: `chat-service` | Входит | хранение и доставка сообщений, вложения, WebSocket, direct/user/project/task/kanban chats |
| Split service | Входит полностью | API, Kafka-контур, ML worker, T5-модели, PostgreSQL-схема, тесты |
| Auth / user / profile / email / admin / moderation / notification | Не входит | соседние подсистемы, могут фигурировать только на общей структурной схеме |
| Frontend: `/projects`, `/projects/:projectId` | Смежно | это вход в рабочую область, но не основной объект моей реализации |

## Корневые пути и быстрые ссылки

### Локальные корни

```text
C:\Users\AnJJe-Zenbook\Documents\GitHub\FlexiKanban-frontend
C:\Users\AnJJe-Zenbook\Documents\GitHub\FlexiKanbanBackend
C:\Users\AnJJe-Zenbook\Documents\GitHub\FlexiKanbanSplitModel
```

### Основные репозитории

- [Frontend root](..)
- [Backend root](../../FlexiKanbanBackend)
- [project-service-main](../../FlexiKanbanBackend/project-service-main)
- [chat-service](../../FlexiKanbanBackend/chat-service)
- [Split service root](../../FlexiKanbanSplitModel)

### Полезные сервисные документы

- [Frontend `CLAUDE.md`](../CLAUDE.md)
- [Frontend `AGENTS.md`](../AGENTS.md)
- [Project rules](../docs/PROJECT-RULES.md)
- [Styles rules](../docs/agent-instructions/STYLES-AI.md)
- [Backend `CLAUDE.md`](../../FlexiKanbanBackend/CLAUDE.md)
- [Split `CLAUDE.md`](../../FlexiKanbanSplitModel/CLAUDE.md)
- [Split `AGENTS.md`](../../FlexiKanbanSplitModel/AGENTS.md)
- [Split `README.md`](../../FlexiKanbanSplitModel/README.md)
- [IDEF0 functional model](./diagrams/idef0-functional-model.md)

### Backend docs, на которые удобно ссылаться в РПЗ

- [Project-service README](../../FlexiKanbanBackend/docs/services/project-service/README.md)
- [Project-service API](../../FlexiKanbanBackend/docs/services/project-service/api.md)
- [Project-service architecture](../../FlexiKanbanBackend/docs/services/project-service/architecture.md)
- [Project-service business](../../FlexiKanbanBackend/docs/services/project-service/business.md)
- [Project-service data](../../FlexiKanbanBackend/docs/services/project-service/data.md)
- [Project-service chat-sync](../../FlexiKanbanBackend/docs/services/project-service/chat-sync.md)
- [Project-service technical](../../FlexiKanbanBackend/docs/services/project-service/technical.md)
- [Project-service testing](../../FlexiKanbanBackend/docs/services/project-service/testing-ci.md)
- [Chat-service README](../../FlexiKanbanBackend/docs/services/chat-service/README.md)
- [Chat-service API](../../FlexiKanbanBackend/docs/services/chat-service/api.md)
- [Chat-service config](../../FlexiKanbanBackend/docs/services/chat-service/config.md)
- [Chat-service data](../../FlexiKanbanBackend/docs/services/chat-service/data.md)
- [Backend architecture flows](../../FlexiKanbanBackend/docs/architecture/flows.md)
- [Backend infrastructure](../../FlexiKanbanBackend/docs/architecture/infrastructure.md)

## Пользовательские сценарии в моей зоне

### Сценарии frontend

1. Гость открывает информационные страницы:
   `/` для гостя, `/about`, `/contacts`.
2. Пользователь переходит к доске:
   `/projects/:projectId/boards/:boardId`.
3. Пользователь работает с колонками и задачами:
   создание, редактирование, перенос между колонками, поиск, файлы.
4. Пользователь открывает полную карточку задачи:
   описание, исполнители, теги, файлы, Kano/MoSCoW, создание дочерней доски.
5. Пользователь запускает декомпозицию задачи через split-сервис и применяет результат.
6. Пользователь работает с чатами:
   board/project/task/user chat, отправка и редактирование сообщений, вложения, DM и invite-сценарии.

### Сценарии backend и ML

1. `project-service-main` обслуживает доску, задачи, анализ, файлы и WebSocket-события.
2. `project-service-main` выдаёт короткоживущие токены для чатов и проектных/board WebSocket-комнат.
3. `chat-service` хранит и рассылает сообщения, вложения и события чата.
4. Split service принимает текст составной задачи, публикует запрос в Kafka, ML worker строит разбиение и API возвращает результат через polling или WebSocket.

## Frontend: точные файлы и модули

### Маршрутизация и общий каркас

- [Animated routes](../src/scripts/components/layouts/animated-routes/views/animated-routes.tsx)
- [Header layout](../src/scripts/components/layouts/header)
- [Footer layout](../src/scripts/components/layouts/footer)
- [Auth context](../src/scripts/context/AuthContext.tsx)
- [Toast context](../src/scripts/context/ToastContext.tsx)
- [API client](../src/scripts/api/apiClient.ts)

Ключевой факт для записки:

- `/about`, `/contacts`, `/invite`, `/friends/invite` доступны всегда;
- `/` у гостя ведёт на landing;
- `/`, `/projects`, `/projects/:projectId`, `/projects/:projectId/boards/:boardId`, `/profile` доступны после авторизации.

### Информационные страницы

- [Landing](../src/scripts/pages/landing)
- [About](../src/scripts/pages/about)
- [Contacts](../src/scripts/pages/contacts)

Это входит в мою публичную frontend-зону, но не является самой сложной частью проекта.

### Рабочая область доски

#### Точка входа и структура

- [Board page root](../src/scripts/pages/board)
- [Board container `index.tsx`](../src/scripts/pages/board/index.tsx)
- [Board types](../src/scripts/pages/board/types/board.ts)

#### Ключевые hooks

- [useBoard](../src/scripts/pages/board/hooks/useBoard.ts)
- [useBoardData](../src/scripts/pages/board/hooks/useBoardData.ts)
- [useBoardNavigation](../src/scripts/pages/board/hooks/useBoardNavigation.ts)
- [useBoardTaskActions](../src/scripts/pages/board/hooks/useBoardTaskActions.ts)
- [useBoardColumnActions](../src/scripts/pages/board/hooks/useBoardColumnActions.ts)
- [useBoardDnd](../src/scripts/pages/board/hooks/useBoardDnd.ts)
- [useBoardSearch](../src/scripts/pages/board/hooks/useBoardSearch.ts)
- [useBoardFileActions](../src/scripts/pages/board/hooks/useBoardFileActions.ts)
- [useBoardDetailTask](../src/scripts/pages/board/hooks/useBoardDetailTask.ts)
- [useTaskAnalysis](../src/scripts/pages/board/hooks/useTaskAnalysis.ts)
- [useTaskSplit](../src/scripts/pages/board/hooks/useTaskSplit.ts)

#### Ключевые views

- [BoardPage](../src/scripts/pages/board/views/BoardPage.tsx)
- [BoardPageHeader](../src/scripts/pages/board/views/BoardPageHeader.tsx)
- [BoardColumnsSection](../src/scripts/pages/board/views/BoardColumnsSection.tsx)
- [KanbanColumn](../src/scripts/pages/board/views/KanbanColumn.tsx)
- [TaskCard](../src/scripts/pages/board/views/TaskCard.tsx)
- [BoardFilesWidget](../src/scripts/pages/board/views/BoardFilesWidget.tsx)

#### Ключевые компоненты карточки задачи

- [TaskDetailModal](../src/scripts/pages/board/components/TaskDetailModal.tsx)
- [TaskAnalysisSection](../src/scripts/pages/board/components/TaskAnalysisSection.tsx)
- [TaskSplitSection](../src/scripts/pages/board/components/TaskSplitSection.tsx)
- [TaskFilesPanel](../src/scripts/pages/board/components/TaskFilesPanel.tsx)
- [CreateSubProjectModal](../src/scripts/pages/board/components/CreateSubProjectModal.tsx)
- [AddColumnModal](../src/scripts/pages/board/components/AddColumnModal.tsx)
- [QuickAddTaskModal](../src/scripts/pages/board/components/QuickAddTaskModal.tsx)

#### API-модули, реально участвующие в этом контуре

- [Global boards API](../src/scripts/api/boards.ts)
- [Global tasks API](../src/scripts/api/tasks.ts)
- [Board analysis API](../src/scripts/pages/board/api/analysisApi.ts)
- [Board files API](../src/scripts/pages/board/api/boardFilesApi.ts)
- [Columns API](../src/scripts/pages/board/api/columnsApi.ts)
- [Task split API](../src/scripts/pages/board/api/taskSplitApi.ts)

### Чаты на frontend

#### Общие чат-компоненты

- [ChatPanel](../src/scripts/components/chat/ChatPanel.tsx)
- [DirectMessagesModal](../src/scripts/components/chat/DirectMessagesModal.tsx)
- [ShareInviteModal](../src/scripts/components/chat/ShareInviteModal.tsx)
- [Chat styles](../src/scripts/components/chat/chat.module.scss)

#### Чатовая логика и контракты

- [useWebSocketChat](../src/scripts/hooks/useWebSocketChat.ts)
- [Chat API](../src/scripts/api/chatApi.ts)
- [User chats API](../src/scripts/api/userChats.ts)
- [WS token API](../src/scripts/api/wsTokenApi.ts)
- [Chat types](../src/scripts/types/chat.ts)
- [User chat types](../src/scripts/types/userChat.ts)
- [WS event types](../src/scripts/types/wsEvents.ts)

#### Важная реализационная деталь

На клиенте чаты используют:

- REST для загрузки истории и fallback-операций;
- WebSocket для realtime-обновлений;
- отдельный `chat token`, который выдаёт backend до подключения к `chat-service`.

### Интеграция split-сервиса на frontend

- [Task split API](../src/scripts/pages/board/api/taskSplitApi.ts)
- [useTaskSplit](../src/scripts/pages/board/hooks/useTaskSplit.ts)
- [TaskSplitSection](../src/scripts/pages/board/components/TaskSplitSection.tsx)
- [API client с `/split-api`](../src/scripts/api/apiClient.ts)

Ключевой факт для схем:

- frontend сейчас использует polling через `GET /api/v1/tasks/{task_id}` внутри `useTaskSplit`;
- сам split-сервис дополнительно поддерживает `WS /ws/{task_id}`, но этот путь на клиенте пока не является основным.

## Backend: `project-service-main`

### Точка входа и сборка зависимостей

- [Entry point `main.go`](../../FlexiKanbanBackend/project-service-main/cmd/project-service/main.go)

Важные для диаграмм акценты:

- сервис собирает use case-слой для досок, колонок, задач, файлов и чатов;
- для интеграции с `chat-service` сначала пытается использовать gRPC, затем HTTP fallback;
- поднимает собственные board/project WebSocket-комнаты;
- обслуживает project-scoped user chats и выдаёт chat-token.

### HTTP-маршруты и WebSocket

- [Main HTTP routes](../../FlexiKanbanBackend/project-service-main/internal/adapters/http/handlers.go)
- [WebSocket and chat-token routes](../../FlexiKanbanBackend/project-service-main/internal/adapters/http/ws_handlers.go)
- [User chat routes](../../FlexiKanbanBackend/project-service-main/internal/adapters/http/user_chat_handlers.go)

### Ключевые endpoints в моей зоне

#### Доски, колонки, задачи

- `/projects/{id}/boards/{boardID}`
- `/projects/{id}/boards/{boardID}/columns`
- `/projects/{id}/boards/{boardID}/columns/reorder`
- `/projects/{id}/boards/{boardID}/tasks`
- `/projects/{id}/boards/{boardID}/tasks/search`
- `/projects/{id}/boards/{boardID}/tasks/{taskID}`
- `/projects/{id}/boards/{boardID}/tasks/{taskID}/move`
- `/projects/{id}/boards/{boardID}/tasks/{taskID}/analysis`
- `/projects/{id}/boards/{boardID}/tasks/{taskID}/subproject`
- `/projects/{id}/boards/{boardID}/tasks/{taskID}/files`
- `/projects/{id}/boards/{boardID}/files`

#### Realtime и чаты

- `/projects/{id}/ws/token`
- `/projects/{id}/boards/{boardID}/ws/token`
- `/projects/{id}/boards/{boardID}/ws`
- `/projects/{id}/chats/{chatID}/token`
- `/chats/user/{chatID}/token`
- `/chats/user`
- `/chats/user/people`
- `/chats/user/recent`
- `/chats/user/self-invite`
- `/chats/user/invitations/resolve`
- `/projects/{id}/user-chats/direct`
- `/projects/{id}/user-chats/interlocutors`
- `/projects/{id}/user-chats/self-invite`
- `/projects/{id}/user-chats/invitations/resolve`

### Use case-слой

- [Task use case](../../FlexiKanbanBackend/project-service-main/internal/app/task_usecase.go)
- [Column use case](../../FlexiKanbanBackend/project-service-main/internal/app/column_usecase.go)
- [Chat link use case](../../FlexiKanbanBackend/project-service-main/internal/app/chat_link_usecase.go)
- [Project-scoped direct chats](../../FlexiKanbanBackend/project-service-main/internal/app/user_chat_usecase.go)
- [Global direct chats](../../FlexiKanbanBackend/project-service-main/internal/app/global_user_chat_usecase.go)

### Хранилище и данные

- [Task repository](../../FlexiKanbanBackend/project-service-main/internal/adapters/db/task_repository.go)
- [Column repository](../../FlexiKanbanBackend/project-service-main/internal/adapters/db/column_repository.go)
- [Chat link repository](../../FlexiKanbanBackend/project-service-main/internal/adapters/db/chat_link_repository.go)
- [Global user chat repository](../../FlexiKanbanBackend/project-service-main/internal/adapters/db/global_user_chat_repository.go)
- [Project-service migrations](../../FlexiKanbanBackend/project-service-main/migrations)
- [Generated DB description](../../FlexiKanbanBackend/project-service-main/docs/db.txt)

## Backend: `chat-service`

### Точка входа и серверный контур

- [chat-service root](../../FlexiKanbanBackend/chat-service)
- [HTTP server](../../FlexiKanbanBackend/chat-service/internal/adapters/http/server.go)
- [WebSocket handlers](../../FlexiKanbanBackend/chat-service/internal/adapters/http/ws_handlers.go)
- [Attachments](../../FlexiKanbanBackend/chat-service/internal/adapters/http/attachments.go)
- [Auth](../../FlexiKanbanBackend/chat-service/internal/adapters/http/auth.go)

### Домен и use case

- [Chat domain](../../FlexiKanbanBackend/chat-service/internal/domain/chat.go)
- [User profile domain](../../FlexiKanbanBackend/chat-service/internal/domain/user_profile.go)
- [Chat use case](../../FlexiKanbanBackend/chat-service/internal/app/chat_usecase.go)

### WebSocket и события

- [WS hub](../../FlexiKanbanBackend/chat-service/internal/adapters/websocket/hub.go)
- [WS events](../../FlexiKanbanBackend/chat-service/internal/adapters/websocket/events.go)
- [WS client](../../FlexiKanbanBackend/chat-service/internal/adapters/websocket/client.go)

### Cassandra-слой

- [Cassandra repository](../../FlexiKanbanBackend/chat-service/internal/adapters/repository/cassandra/chat_repository.go)
- [Cassandra session factory](../../FlexiKanbanBackend/chat-service/internal/adapters/repository/cassandra/session.go)

### Что именно брать для записки

- API и маршруты: [Chat-service API doc](../../FlexiKanbanBackend/docs/services/chat-service/api.md)
- Конфигурация: [Chat-service config](../../FlexiKanbanBackend/docs/services/chat-service/config.md)
- Модель хранения: [Chat-service data](../../FlexiKanbanBackend/docs/services/chat-service/data.md)
- Краткое описание: [Chat-service README](../../FlexiKanbanBackend/docs/services/chat-service/README.md)

## Split service: полный мой контур

### Главные документы

- [Split README](../../FlexiKanbanSplitModel/README.md)
- [Split AGENTS](../../FlexiKanbanSplitModel/AGENTS.md)
- [Split CLAUDE](../../FlexiKanbanSplitModel/CLAUDE.md)
- [Split INSTRUCTIONS](../../FlexiKanbanSplitModel/INSTRUCTIONS.md)

### API-слой

- [FastAPI server](../../FlexiKanbanSplitModel/api/server.py)
- [Authentication](../../FlexiKanbanSplitModel/api/auth.py)
- [Database models](../../FlexiKanbanSplitModel/api/db.py)
- [Kafka client](../../FlexiKanbanSplitModel/api/kafka_client.py)

### ML-слой

- [ML worker](../../FlexiKanbanSplitModel/ml/worker.py)
- [Inference](../../FlexiKanbanSplitModel/ml/inference.py)
- [Training](../../FlexiKanbanSplitModel/ml/train.py)
- [Dataset utilities](../../FlexiKanbanSplitModel/ml/data.py)
- [Dataset export](../../FlexiKanbanSplitModel/ml/export_dataset.py)
- [Generation tuning](../../FlexiKanbanSplitModel/ml/tune_generation.py)

### Модели и датасеты

- [Models directory](../../FlexiKanbanSplitModel/models)
- [English dataset](../../FlexiKanbanSplitModel/kanban_dataset_en.csv)
- [Russian dataset](../../FlexiKanbanSplitModel/kanban_dataset_ru.csv)

### Контракты и endpoints

- `POST /api/v1/tasks`
- `GET /api/v1/tasks/{task_id}`
- `WS /ws/{task_id}`
- `GET /health`
- `GET /metrics`

### Kafka-контур

- request topic: `kanban.ml.split.request`
- result topic: `kanban.ml.split.result`

### База данных split-сервиса

Основные сущности определены в [api/db.py](../../FlexiKanbanSplitModel/api/db.py):

- `Task`
- `TextPart`
- `MergeResult`
- `DatasetEntry`

### Тесты split-сервиса

- [ML unit tests](../../FlexiKanbanSplitModel/tests/test_ml.py)
- [Auth tests](../../FlexiKanbanSplitModel/tests/test_auth.py)
- [Integration tests](../../FlexiKanbanSplitModel/tests/test_integration.py)
- [Load tests](../../FlexiKanbanSplitModel/tests/load_test.py)

## Основные сущности, которые удобно брать в диаграммы

| Сущность | Где смотреть каноническое описание |
|---|---|
| Маршруты frontend | [animated-routes.tsx](../src/scripts/components/layouts/animated-routes/views/animated-routes.tsx) |
| Доска frontend | [boards.ts](../src/scripts/api/boards.ts), [board types](../src/scripts/pages/board/types/board.ts) |
| Колонка frontend | [board types](../src/scripts/pages/board/types/board.ts) |
| Задача frontend | [tasks.ts](../src/scripts/api/tasks.ts), [board types](../src/scripts/pages/board/types/board.ts) |
| Анализ задачи | [analysisApi.ts](../src/scripts/pages/board/api/analysisApi.ts), [TaskAnalysisSection](../src/scripts/pages/board/components/TaskAnalysisSection.tsx) |
| Дочерняя доска | [CreateSubProjectModal](../src/scripts/pages/board/components/CreateSubProjectModal.tsx), [task use case](../../FlexiKanbanBackend/project-service-main/internal/app/task_usecase.go) |
| Чат, сообщение, вложение | [chat-service domain](../../FlexiKanbanBackend/chat-service/internal/domain/chat.go), [chat repository](../../FlexiKanbanBackend/chat-service/internal/adapters/repository/cassandra/chat_repository.go) |
| Связь сущности с чатом | [chat_link_repository.go](../../FlexiKanbanBackend/project-service-main/internal/adapters/db/chat_link_repository.go) |
| Project-scoped DM | [user_chat_usecase.go](../../FlexiKanbanBackend/project-service-main/internal/app/user_chat_usecase.go) |
| Global DM | [global_user_chat_usecase.go](../../FlexiKanbanBackend/project-service-main/internal/app/global_user_chat_usecase.go) |
| Split task | [api/server.py](../../FlexiKanbanSplitModel/api/server.py), [api/db.py](../../FlexiKanbanSplitModel/api/db.py) |
| Части split-результата | [api/db.py](../../FlexiKanbanSplitModel/api/db.py), [ml/worker.py](../../FlexiKanbanSplitModel/ml/worker.py) |

## Что брать для конкретных схем

### Структурная схема программного обеспечения

Использовать:

- [Animated routes](../src/scripts/components/layouts/animated-routes/views/animated-routes.tsx)
- [Board root](../src/scripts/pages/board)
- [project-service main](../../FlexiKanbanBackend/project-service-main/cmd/project-service/main.go)
- [chat-service HTTP server](../../FlexiKanbanBackend/chat-service/internal/adapters/http/server.go)
- [split API server](../../FlexiKanbanSplitModel/api/server.py)
- [split worker](../../FlexiKanbanSplitModel/ml/worker.py)

### Диаграмма деятельности

Лучшие сценарии:

1. Работа с задачей на доске.
2. Отправка сообщения в чат.
3. Декомпозиция задачи через split-сервис.

Исходники:

- [TaskDetailModal](../src/scripts/pages/board/components/TaskDetailModal.tsx)
- [useWebSocketChat](../src/scripts/hooks/useWebSocketChat.ts)
- [useTaskSplit](../src/scripts/pages/board/hooks/useTaskSplit.ts)
- [split API server](../../FlexiKanbanSplitModel/api/server.py)
- [ML worker](../../FlexiKanbanSplitModel/ml/worker.py)

### Функциональная диаграмма ПО

Разделять на три основные подсистемы:

- frontend рабочей области;
- backend collaborative/task/chat services;
- split ML subsystem.

Опорные файлы:

- [BoardPage](../src/scripts/pages/board/views/BoardPage.tsx)
- [ChatPanel](../src/scripts/components/chat/ChatPanel.tsx)
- [project-service routes](../../FlexiKanbanBackend/project-service-main/internal/adapters/http/handlers.go)
- [chat-service server](../../FlexiKanbanBackend/chat-service/internal/adapters/http/server.go)
- [split README](../../FlexiKanbanSplitModel/README.md)

### Схема взаимодействия модулей

Если делать, то лучше узко:

- либо только `board` на frontend;
- либо только chat-контур;
- либо только split-контур.

Опорные точки:

- [Board hooks directory](../src/scripts/pages/board/hooks)
- [Board components directory](../src/scripts/pages/board/components)
- [Chat components directory](../src/scripts/components/chat)
- [project-service handlers](../../FlexiKanbanBackend/project-service-main/internal/adapters/http)
- [split API + worker](../../FlexiKanbanSplitModel/api), [split ML](../../FlexiKanbanSplitModel/ml)

### Диаграмма взаимодействия клиента и сервера

Самые удачные сценарии:

1. `Board UI -> project-service -> chat-service`.
2. `Board UI -> split API -> Kafka -> ML worker -> Kafka -> split API`.

Опорные файлы:

- [apiClient.ts](../src/scripts/api/apiClient.ts)
- [chatApi.ts](../src/scripts/api/chatApi.ts)
- [useWebSocketChat](../src/scripts/hooks/useWebSocketChat.ts)
- [Task split API](../src/scripts/pages/board/api/taskSplitApi.ts)
- [useTaskSplit](../src/scripts/pages/board/hooks/useTaskSplit.ts)
- [project-service main](../../FlexiKanbanBackend/project-service-main/cmd/project-service/main.go)
- [split server](../../FlexiKanbanSplitModel/api/server.py)
- [split Kafka client](../../FlexiKanbanSplitModel/api/kafka_client.py)
- [split worker](../../FlexiKanbanSplitModel/ml/worker.py)

### Схемы данных

Использовать:

- [Project-service data doc](../../FlexiKanbanBackend/docs/services/project-service/data.md)
- [Project-service db.txt](../../FlexiKanbanBackend/project-service-main/docs/db.txt)
- [Chat-service data doc](../../FlexiKanbanBackend/docs/services/chat-service/data.md)
- [Split database models](../../FlexiKanbanSplitModel/api/db.py)

### Таблицы тестов

Источники:

- [Split integration tests](../../FlexiKanbanSplitModel/tests/test_integration.py)
- [Split ML tests](../../FlexiKanbanSplitModel/tests/test_ml.py)
- [Split load tests](../../FlexiKanbanSplitModel/tests/load_test.py)
- [project-service testing doc](../../FlexiKanbanBackend/docs/services/project-service/testing-ci.md)

Для frontend помнить:

- отдельного test framework сейчас нет;
- для UI-части нужны ручные сценарии проверки.

## Что явно не считать моей основной зоной

- `user-service`
- login / register / password reset
- профиль пользователя
- email-service / email-sender
- moderation-service
- notification-service
- admin-panel
- мониторинг и эксплуатационная обвязка как самостоятельная часть темы

Эти подсистемы можно упоминать только на верхнеуровневой структурной схеме как внешнее окружение.

## Практическая пометка для будущих диаграмм

Для split-контура не надо автоматически выносить «fallback polling» в отдельную самостоятельную схему.

Причина:

- на текущем frontend polling уже является фактическим основным клиентским сценарием;
- WebSocket поддерживается самим split-сервисом, но пока не является главным путём в UI;
- поэтому polling логичнее показывать внутри общей диаграммы взаимодействия клиента и split-сервиса, а не как отдельную изолированную схему.
