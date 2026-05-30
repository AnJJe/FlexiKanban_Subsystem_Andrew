# IDEF0-функциональная схема подсистемы коллективного управления задачами

## Формат визуализации

В качестве рабочего формата выбрана связка `Markdown + Mermaid`.

Почему именно так:

- диаграммы сразу открываются в markdown preview внутри Codex и в большинстве редакторов;
- иерархию `A0`, `A1`, `A11`, `A12` удобно править без ручного перерисовывания;
- Mermaid-версию потом легко перенести в draw.io, Visio или PlantUML, если понадобится кафедральное оформление.

> Примечание: в строгом IDEF0 обычно есть контекстная диаграмма `A-0`, а затем декомпозиция `A0`, `A1`, `A2` и далее. Ниже я оставил `A-0` для полноты, но если вам в итоговой РПЗ нужен старт именно с `A0`, можно брать схему начиная с соответствующего раздела.

## Как читать схему

- `Input` — входные данные и действия пользователя, поступающие в функцию.
- `Control` — правила, ограничения и контракты, управляющие выполнением функции.
- `Output` — результат работы функции.
- `Mechanism` — программные модули и технические средства, за счёт которых функция реализуется.

## A-0. Контекстная диаграмма

```mermaid
flowchart TB
  classDef input fill:#e8f5e9,stroke:#2e7d32,color:#1b5e20
  classDef control fill:#fff8e1,stroke:#f9a825,color:#6d4c41
  classDef output fill:#e3f2fd,stroke:#1565c0,color:#0d47a1
  classDef mechanism fill:#f3e5f5,stroke:#8e24aa,color:#4a148c
  classDef func fill:#ffffff,stroke:#37474f,stroke-width:2px,color:#111827

  subgraph CTRL["Управление (Control)"]
    direction LR
    C1["C1. Бизнес-правила работы с проектами,<br/>досками, задачами и чатами"]:::control
    C2["C2. Права доступа, маршрутизация,<br/>правила авторизации"]:::control
    C3["C3. Контракты REST / WebSocket / Kafka,<br/>форматы сообщений и DTO"]:::control
    C4["C4. Правила анализа и декомпозиции задач,<br/>ограничения ML-контура"]:::control
  end

  subgraph MID[" "]
    direction LR
    subgraph IN["Входы (Input)"]
      direction TB
      I1["I1. Действия пользователя в интерфейсе"]:::input
      I2["I2. Данные проекта, доски, задачи,<br/>файлов и участников"]:::input
      I3["I3. Сообщения, вложения,<br/>события realtime-обновлений"]:::input
    end

    A0["A-0. Обеспечить коллективное управление задачами<br/>веб-приложения FlexiKanban"]:::func

    subgraph OUT["Выходы (Output)"]
      direction TB
      O1["O1. Актуальное состояние доски,<br/>колонок, задач и файлов"]:::output
      O2["O2. История и текущее состояние чатов,<br/>сообщений и вложений"]:::output
      O3["O3. Результаты анализа и декомпозиции задач,<br/>готовые к применению в интерфейсе"]:::output
    end
  end

  subgraph MECH["Механизмы (Mechanism)"]
    direction LR
    M1["M1. Frontend:<br/>React + TypeScript + Vite"]:::mechanism
    M2["M2. Project backend:<br/>project-service-main"]:::mechanism
    M3["M3. Chat backend:<br/>chat-service"]:::mechanism
    M4["M4. Split service:<br/>FastAPI + Kafka + ML worker"]:::mechanism
    M5["M5. Инфраструктура:<br/>PostgreSQL, Cassandra, WebSocket"]:::mechanism
  end

  I1 --> A0
  I2 --> A0
  I3 --> A0

  C1 --> A0
  C2 --> A0
  C3 --> A0
  C4 --> A0

  A0 --> O1
  A0 --> O2
  A0 --> O3

  M1 --> A0
  M2 --> A0
  M3 --> A0
  M4 --> A0
  M5 --> A0
```

Опорные материалы:

- [Зона ответственности](../my-scope.md)
- [Frontend routes](../../src/scripts/components/layouts/animated-routes/views/animated-routes.tsx)
- [Frontend API client](../../src/scripts/api/apiClient.ts)
- [Project-service entry point](../../../FlexiKanbanBackend/project-service-main/cmd/project-service/main.go)
- [Chat-service server](../../../FlexiKanbanBackend/chat-service/internal/adapters/http/server.go)
- [Split service API](../../../FlexiKanbanSplitModel/api/server.py)

## A0. Декомпозиция подсистемы

```mermaid
flowchart TB
  classDef input fill:#e8f5e9,stroke:#2e7d32,color:#1b5e20
  classDef control fill:#fff8e1,stroke:#f9a825,color:#6d4c41
  classDef output fill:#e3f2fd,stroke:#1565c0,color:#0d47a1
  classDef mechanism fill:#f3e5f5,stroke:#8e24aa,color:#4a148c
  classDef func fill:#ffffff,stroke:#37474f,stroke-width:2px,color:#111827

  subgraph CTRL["Управление (Control)"]
    direction LR
    C1["C1. Правила маршрутизации и доступа"]:::control
    C2["C2. Бизнес-правила доски, задач и чатов"]:::control
    C3["C3. Контракты REST / WebSocket / Kafka"]:::control
    C4["C4. Правила анализа и split-декомпозиции"]:::control
  end

  subgraph MID[" "]
    direction LR
    subgraph IN["Входы (Input)"]
      direction TB
      I1["I1. Запрос пользователя на работу<br/>с проектом, доской или чатом"]:::input
      I2["I2. Текст задачи и её атрибуты"]:::input
      I3["I3. События и данные от backend-сервисов"]:::input
    end

    subgraph DECOMP["Декомпозиция A0"]
      direction LR
      A1["A1. Управлять доступом и входом<br/>в рабочую область"]:::func
      A2["A2. Управлять структурой доски,<br/>задачами и файлами"]:::func
      A3["A3. Обеспечивать коммуникацию<br/>участников"]:::func
      A4["A4. Выполнять интеллектуальную<br/>декомпозицию задач"]:::func
    end

    subgraph OUT["Выходы (Output)"]
      direction TB
      O1["O1. Открытая рабочая область<br/>проекта и доски"]:::output
      O2["O2. Актуальное состояние доски,<br/>задач и файлов"]:::output
      O3["O3. Актуальные чаты и сообщения"]:::output
      O4["O4. Результаты декомпозиции задачи"]:::output
    end
  end

  subgraph MECH["Механизмы (Mechanism)"]
    direction LR
    M1["M1. Frontend-модули и hooks"]:::mechanism
    M2["M2. project-service-main"]:::mechanism
    M3["M3. chat-service"]:::mechanism
    M4["M4. split-service"]:::mechanism
    M5["M5. PostgreSQL / Cassandra / Kafka / WebSocket"]:::mechanism
  end

  I1 --> A1
  I1 --> A2
  I1 --> A3
  I2 --> A4
  I3 --> A2
  I3 --> A3
  I3 --> A4

  C1 --> A1
  C1 --> A2
  C1 --> A3
  C2 --> A2
  C2 --> A3
  C3 --> A3
  C3 --> A4
  C4 --> A4

  A1 -->|"контекст проекта и доски"| A2
  A2 -->|"контекст задач, участников и вложений"| A3
  A2 -->|"текст и атрибуты задачи"| A4
  A4 -->|"подзадачи и структура работ"| A2

  A1 --> O1
  A2 --> O2
  A3 --> O3
  A4 --> O4

  M1 --> A1
  M1 --> A2
  M1 --> A3
  M1 --> A4
  M2 --> A1
  M2 --> A2
  M3 --> A3
  M4 --> A4
  M5 --> A2
  M5 --> A3
  M5 --> A4
```

## A1. Доступ и вход в рабочую область

```mermaid
flowchart TB
  classDef input fill:#e8f5e9,stroke:#2e7d32,color:#1b5e20
  classDef control fill:#fff8e1,stroke:#f9a825,color:#6d4c41
  classDef output fill:#e3f2fd,stroke:#1565c0,color:#0d47a1
  classDef mechanism fill:#f3e5f5,stroke:#8e24aa,color:#4a148c
  classDef func fill:#ffffff,stroke:#37474f,stroke-width:2px,color:#111827

  subgraph CTRL["Управление (Control)"]
    direction LR
    C11["C11. Правила маршрутизации и охраны маршрутов"]:::control
    C12["C12. Политика авторизации и проверки членства в проекте"]:::control
    C13["C13. Форматы URL и параметры projectId / boardId"]:::control
  end

  subgraph MID[" "]
    direction LR
    subgraph IN["Входы (Input)"]
      direction TB
      I11["I11. Переход пользователя по URL<br/>или действие в меню"]:::input
      I12["I12. JWT-токен, состояние сессии,<br/>данные текущего пользователя"]:::input
    end

    subgraph DECOMP["Декомпозиция A1"]
      direction LR
      A11["A11. Отобразить публичные и служебные<br/>страницы интерфейса"]:::func
      A12["A12. Проверить сессию и права доступа"]:::func
      A13["A13. Загрузить проект и выбрать доску"]:::func
      A14["A14. Открыть рабочую область и подготовить<br/>realtime-каналы"]:::func
    end

    subgraph OUT["Выходы (Output)"]
      direction TB
      O11["O11. Активный маршрут и контекст пользователя"]:::output
      O12["O12. Загруженный контекст проекта/доски<br/>и подготовленные токены для realtime"]:::output
    end
  end

  subgraph MECH["Механизмы (Mechanism)"]
    direction LR
    M11["M11. AnimatedRoutes, layout-компоненты,<br/>landing/about/contacts"]:::mechanism
    M12["M12. AuthContext, apiClient,<br/>защищённые маршруты"]:::mechanism
    M13["M13. project-service endpoints для<br/>доски и токенов WebSocket / chat"]:::mechanism
  end

  I11 --> A11
  I12 --> A12

  C11 --> A11
  C11 --> A12
  C12 --> A12
  C12 --> A13
  C13 --> A13
  C13 --> A14

  A11 -->|"маршрут и выбранный экран"| A12
  A12 -->|"авторизованный контекст"| A13
  A13 -->|"projectId, boardId, состав проекта"| A14

  A12 --> O11
  A14 --> O12

  M11 --> A11
  M12 --> A12
  M12 --> A13
  M13 --> A13
  M13 --> A14
```

Опорные исходники для A1:

- [Animated routes](../../src/scripts/components/layouts/animated-routes/views/animated-routes.tsx)
- [Auth context](../../src/scripts/context/AuthContext.tsx)
- [Frontend API client](../../src/scripts/api/apiClient.ts)
- [Board page root](../../src/scripts/pages/board/index.tsx)
- [Project-service entry point](../../../FlexiKanbanBackend/project-service-main/cmd/project-service/main.go)
- [Project-service WS handlers](../../../FlexiKanbanBackend/project-service-main/internal/adapters/http/ws_handlers.go)

## A2. Управление доской, задачами и файлами

```mermaid
flowchart TB
  classDef input fill:#e8f5e9,stroke:#2e7d32,color:#1b5e20
  classDef control fill:#fff8e1,stroke:#f9a825,color:#6d4c41
  classDef output fill:#e3f2fd,stroke:#1565c0,color:#0d47a1
  classDef mechanism fill:#f3e5f5,stroke:#8e24aa,color:#4a148c
  classDef func fill:#ffffff,stroke:#37474f,stroke-width:2px,color:#111827

  subgraph CTRL["Управление (Control)"]
    direction LR
    C21["C21. Предметные правила доски,<br/>колонок и задач"]:::control
    C22["C22. Контракты HTTP API, DTO,<br/>валидация входных данных"]:::control
    C23["C23. Правила drag-and-drop, поиска,<br/>файлов и анализа задач"]:::control
  end

  subgraph MID[" "]
    direction LR
    subgraph IN["Входы (Input)"]
      direction TB
      I21["I21. Контекст проекта и выбранной доски"]:::input
      I22["I22. Действия пользователя над колонками,<br/>карточками, файлами и модальными окнами"]:::input
      I23["I23. Данные от project-service и board WebSocket"]:::input
    end

    subgraph DECOMP["Декомпозиция A2"]
      direction LR
      A21["A21. Загрузить текущее состояние доски,<br/>колонок и задач"]:::func
      A22["A22. Выполнить операции над колонками<br/>и задачами"]:::func
      A23["A23. Выполнить поиск, анализ задачи<br/>и работу с файлами"]:::func
      A24["A24. Отобразить детали задачи и синхронизировать<br/>изменения в интерфейсе"]:::func
    end

    subgraph OUT["Выходы (Output)"]
      direction TB
      O21["O21. Актуализированное состояние колонок,<br/>карточек и порядка элементов"]:::output
      O22["O22. Файлы, результаты анализа,<br/>данные детальной карточки задачи"]:::output
      O23["O23. События синхронизации рабочей области"]:::output
    end
  end

  subgraph MECH["Механизмы (Mechanism)"]
    direction LR
    M21["M21. useBoard, useBoardData, useBoardDnd,<br/>useBoardTaskActions, useBoardColumnActions"]:::mechanism
    M22["M22. useBoardFileActions, useBoardDetailTask,<br/>useTaskAnalysis, views и modals страницы доски"]:::mechanism
    M23["M23. boardsApi, tasksApi, columnsApi,<br/>analysisApi, boardFilesApi"]:::mechanism
    M24["M24. project-service-main,<br/>PostgreSQL, board WebSocket"]:::mechanism
  end

  I21 --> A21
  I22 --> A22
  I22 --> A23
  I23 --> A21
  I23 --> A24

  C21 --> A21
  C21 --> A22
  C22 --> A22
  C22 --> A23
  C23 --> A23
  C23 --> A24

  A21 -->|"текущее состояние доски"| A22
  A22 -->|"изменённые сущности"| A23
  A22 -->|"выбранная задача"| A24
  A23 -->|"файлы и аналитические данные"| A24

  A24 --> O21
  A24 --> O22
  A24 --> O23

  M21 --> A21
  M21 --> A22
  M22 --> A23
  M22 --> A24
  M23 --> A21
  M23 --> A22
  M23 --> A23
  M24 --> A21
  M24 --> A22
  M24 --> A24
```

Опорные исходники для A2:

- [Board page root](../../src/scripts/pages/board/index.tsx)
- [useBoard](../../src/scripts/pages/board/hooks/useBoard.ts)
- [useBoardData](../../src/scripts/pages/board/hooks/useBoardData.ts)
- [useBoardTaskActions](../../src/scripts/pages/board/hooks/useBoardTaskActions.ts)
- [useBoardColumnActions](../../src/scripts/pages/board/hooks/useBoardColumnActions.ts)
- [useBoardDnd](../../src/scripts/pages/board/hooks/useBoardDnd.ts)
- [useBoardFileActions](../../src/scripts/pages/board/hooks/useBoardFileActions.ts)
- [useBoardDetailTask](../../src/scripts/pages/board/hooks/useBoardDetailTask.ts)
- [useTaskAnalysis](../../src/scripts/pages/board/hooks/useTaskAnalysis.ts)
- [Board page views](../../src/scripts/pages/board/views)
- [Board components](../../src/scripts/pages/board/components)
- [Project-service handlers](../../../FlexiKanbanBackend/project-service-main/internal/adapters/http/handlers.go)
- [Project-service task use case](../../../FlexiKanbanBackend/project-service-main/internal/app/task_usecase.go)
- [Project-service column use case](../../../FlexiKanbanBackend/project-service-main/internal/app/column_usecase.go)

## A3. Коммуникация участников в чатах

```mermaid
flowchart TB
  classDef input fill:#e8f5e9,stroke:#2e7d32,color:#1b5e20
  classDef control fill:#fff8e1,stroke:#f9a825,color:#6d4c41
  classDef output fill:#e3f2fd,stroke:#1565c0,color:#0d47a1
  classDef mechanism fill:#f3e5f5,stroke:#8e24aa,color:#4a148c
  classDef func fill:#ffffff,stroke:#37474f,stroke-width:2px,color:#111827

  subgraph CTRL["Управление (Control)"]
    direction LR
    C31["C31. Правила доступа к chat-room,<br/>проектным, task и user chats"]:::control
    C32["C32. Форматы сообщений, вложений,<br/>редактирования и удаления"]:::control
    C33["C33. Протокол WebSocket и правила HTTP fallback"]:::control
  end

  subgraph MID[" "]
    direction LR
    subgraph IN["Входы (Input)"]
      direction TB
      I31["I31. Контекст чата:<br/>project / board / task / user"]:::input
      I32["I32. Сообщения, вложения и действия пользователя"]:::input
      I33["I33. Входящие realtime-события<br/>и история сообщений"]:::input
    end

    subgraph DECOMP["Декомпозиция A3"]
      direction LR
      A31["A31. Получить chat-token и открыть<br/>канал связи"]:::func
      A32["A32. Загрузить историю диалога<br/>и список участников"]:::func
      A33["A33. Выполнить операции над сообщениями,<br/>вложениями и DM-сценариями"]:::func
      A34["A34. Синхронизировать UI через WebSocket<br/>и HTTP fallback"]:::func
    end

    subgraph OUT["Выходы (Output)"]
      direction TB
      O31["O31. Актуальная лента сообщений<br/>и список активных чатов"]:::output
      O32["O32. Статусы отправки, редактирования,<br/>удаления и доставки"]:::output
      O33["O33. Загруженные вложения и данные<br/>о собеседниках/участниках"]:::output
    end
  end

  subgraph MECH["Механизмы (Mechanism)"]
    direction LR
    M31["M31. ChatPanel, DirectMessagesModal,<br/>ShareInviteModal"]:::mechanism
    M32["M32. useWebSocketChat, chatApi,<br/>userChats, wsTokenApi"]:::mechanism
    M33["M33. chat-service, Cassandra,<br/>WebSocket hub и attachments"]:::mechanism
  end

  I31 --> A31
  I32 --> A33
  I33 --> A32
  I33 --> A34

  C31 --> A31
  C31 --> A32
  C32 --> A33
  C33 --> A31
  C33 --> A34

  A31 -->|"token и параметры подключения"| A32
  A32 -->|"история и состав участников"| A33
  A33 -->|"новые сообщения и изменения"| A34

  A34 --> O31
  A34 --> O32
  A34 --> O33

  M31 --> A33
  M31 --> A34
  M32 --> A31
  M32 --> A32
  M32 --> A33
  M32 --> A34
  M33 --> A31
  M33 --> A32
  M33 --> A33
  M33 --> A34
```

Опорные исходники для A3:

- [ChatPanel](../../src/scripts/components/chat/ChatPanel.tsx)
- [DirectMessagesModal](../../src/scripts/components/chat/DirectMessagesModal.tsx)
- [ShareInviteModal](../../src/scripts/components/chat/ShareInviteModal.tsx)
- [useWebSocketChat](../../src/scripts/hooks/useWebSocketChat.ts)
- [Chat API](../../src/scripts/api/chatApi.ts)
- [User chats API](../../src/scripts/api/userChats.ts)
- [WS token API](../../src/scripts/api/wsTokenApi.ts)
- [Project-service user chat routes](../../../FlexiKanbanBackend/project-service-main/internal/adapters/http/user_chat_handlers.go)
- [Project-service WS handlers](../../../FlexiKanbanBackend/project-service-main/internal/adapters/http/ws_handlers.go)
- [Chat-service HTTP server](../../../FlexiKanbanBackend/chat-service/internal/adapters/http/server.go)
- [Chat-service WS handlers](../../../FlexiKanbanBackend/chat-service/internal/adapters/http/ws_handlers.go)
- [Chat-service hub](../../../FlexiKanbanBackend/chat-service/internal/adapters/websocket/hub.go)

## A4. Интеллектуальная декомпозиция задач

```mermaid
flowchart TB
  classDef input fill:#e8f5e9,stroke:#2e7d32,color:#1b5e20
  classDef control fill:#fff8e1,stroke:#f9a825,color:#6d4c41
  classDef output fill:#e3f2fd,stroke:#1565c0,color:#0d47a1
  classDef mechanism fill:#f3e5f5,stroke:#8e24aa,color:#4a148c
  classDef func fill:#ffffff,stroke:#37474f,stroke-width:2px,color:#111827

  subgraph CTRL["Управление (Control)"]
    direction LR
    C41["C41. Схема split-запроса,<br/>правила авторизации и валидации"]:::control
    C42["C42. Настройки моделей, prompt-логика,<br/>языковые и доменные ограничения"]:::control
    C43["C43. Политика получения статуса:<br/>polling как текущий frontend-путь, WS как расширение"]:::control
  end

  subgraph MID[" "]
    direction LR
    subgraph IN["Входы (Input)"]
      direction TB
      I41["I41. Текст составной задачи,<br/>метаданные и атрибуты карточки"]:::input
      I42["I42. Команда пользователя на запуск split<br/>и подтверждение применения результата"]:::input
      I43["I43. Статусы обработки и готовые результаты<br/>из split-service"]:::input
    end

    subgraph DECOMP["Декомпозиция A4"]
      direction LR
      A41["A41. Сформировать split-запрос<br/>из данных задачи"]:::func
      A42["A42. Создать split-job и получить<br/>идентификатор обработки"]:::func
      A43["A43. Выполнить асинхронную ML-декомпозицию<br/>через Kafka worker"]:::func
      A44["A44. Получить результат и применить<br/>его в рабочей области"]:::func
    end

    subgraph OUT["Выходы (Output)"]
      direction TB
      O41["O41. task_id и статус выполнения split-задачи"]:::output
      O42["O42. Набор подзадач, объяснение и структура<br/>для дальнейшей работы"]:::output
      O43["O43. Применённый результат декомпозиции<br/>в интерфейсе доски"]:::output
    end
  end

  subgraph MECH["Механизмы (Mechanism)"]
    direction LR
    M41["M41. TaskSplitSection, useTaskSplit,<br/>taskSplitApi"]:::mechanism
    M42["M42. Split API server,<br/>PostgreSQL-хранилище статусов"]:::mechanism
    M43["M43. Kafka, ML worker,<br/>модели T5 / ruT5 / flan-t5"]:::mechanism
  end

  I41 --> A41
  I42 --> A41
  I43 --> A44

  C41 --> A41
  C41 --> A42
  C42 --> A43
  C43 --> A44

  A41 -->|"нормализованный запрос"| A42
  A42 -->|"task_id и запись о задаче"| A43
  A43 -->|"результат декомпозиции"| A44

  A42 --> O41
  A44 --> O42
  A44 --> O43

  M41 --> A41
  M41 --> A44
  M42 --> A42
  M42 --> A44
  M43 --> A43
```

Опорные исходники для A4:

- [Task split API](../../src/scripts/pages/board/api/taskSplitApi.ts)
- [useTaskSplit](../../src/scripts/pages/board/hooks/useTaskSplit.ts)
- [TaskSplitSection](../../src/scripts/pages/board/components/TaskSplitSection.tsx)
- [Frontend API client](../../src/scripts/api/apiClient.ts)
- [Split service API server](../../../FlexiKanbanSplitModel/api/server.py)
- [Split service Kafka client](../../../FlexiKanbanSplitModel/api/kafka_client.py)
- [Split service DB](../../../FlexiKanbanSplitModel/api/db.py)
- [Split service worker](../../../FlexiKanbanSplitModel/ml/worker.py)
- [Split service inference](../../../FlexiKanbanSplitModel/ml/inference.py)

## Как использовать этот файл дальше

- Для РПЗ можно брать `A0` как основную функциональную схему, а `A1`–`A4` использовать как декомпозицию по подпунктам.
- Для технического задания удобно использовать названия блоков `A1`–`A4` как разделы подсистемы и привязывать к ним требования.
- Для финального оформления в draw.io или Visio лучше сохранить текущую структуру блоков и только заменить визуальный стиль на более строгий IDEF0-шаблон.
