# Схемы баз данных подсистемы

Дата среза: 2026-05-09.

Документ собирает таблицы, относящиеся к зоне подсистемы: доски, колонки, задачи, файлы досок и задач, чаты, привязки чатов и split-сервис декомпозиции задач.

## Источники

- `C:\Users\AnJJe-Zenbook\Documents\GitHub\FlexiKanbanBackend\project-service-main\migrations\*.sql`
- `C:\Users\AnJJe-Zenbook\Documents\GitHub\FlexiKanbanBackend\project-service-main\docs\db.txt`
- `C:\Users\AnJJe-Zenbook\Documents\GitHub\FlexiKanbanBackend\docs\services\project-service\data.md`
- `C:\Users\AnJJe-Zenbook\Documents\GitHub\FlexiKanbanBackend\chat-service\internal\adapters\repository\cassandra\session.go`
- `C:\Users\AnJJe-Zenbook\Documents\GitHub\FlexiKanbanBackend\docs\services\chat-service\data.md`
- `C:\Users\AnJJe-Zenbook\Documents\GitHub\FlexiKanbanSplitModel\api\db.py`
- `C:\Users\AnJJe-Zenbook\Documents\GitHub\FlexiKanbanSplitModel\README.md`

## Общая карта хранения

```mermaid
flowchart LR
    Frontend["Frontend\nдоска, файлы, чаты, декомпозиция"]
    ProjectAPI["project-service\nGo + PostgreSQL"]
    ProjectDB[("flexikanban_projects\nPostgreSQL")]
    ChatAPI["chat-service\nGo + Cassandra"]
    ChatDB[("flexikanban_chat\nCassandra")]
    ChatFiles[("CHAT_ATTACHMENTS_STORAGE_DIR\nфайловое хранилище вложений")]
    SplitAPI["FlexiKanbanSplitModel\nFastAPI + Worker"]
    SplitDB[("Split DB\nPostgreSQL")]
    Kafka["Kafka\nsplit request/result"]

    Frontend --> ProjectAPI
    Frontend --> ChatAPI
    Frontend --> SplitAPI
    ProjectAPI --> ProjectDB
    ProjectAPI -. chat_id / scope .-> ChatAPI
    ChatAPI --> ChatDB
    ChatAPI --> ChatFiles
    SplitAPI --> SplitDB
    SplitAPI --> Kafka
```

## Project-service: PostgreSQL `flexikanban_projects`

### Диаграмма ядра досок, задач и файлов

```mermaid
erDiagram
    USERS ||--o{ PROJECT : owns
    USERS ||--o{ PROJECT_USER_HIDDEN : hides
    PROJECT ||--o{ PROJECT_USER_HIDDEN : hidden_for
    PROJECT ||--|| PROJECT_STATUS : has
    PROJECT ||--|| PROJECT_POSITION : ordered_as
    PROJECT ||--o{ PROJECT_FILE : has
    PROJECT ||--o{ KANBAN : contains
    KANBAN_TEMPLATE ||--o{ KANBAN : creates
    KANBAN ||--o{ COLUMNS : contains
    KANBAN ||--o{ KANBAN_FILE : has
    KANBAN ||--o{ KANBAN_TASK : contains
    COLUMNS ||--o{ KANBAN_TASK_COLUMN : places
    KANBAN_TASK ||--|| KANBAN_TASK_COLUMN : current_column
    KANBAN_TASK ||--|| KANBAN_TASK_TIME : scheduled_as
    KANBAN_TASK ||--o{ KANBAN_TASK_FILES : has
    KANBAN_TASK ||--o{ TASK_NOTE : has
    ARCHITECTURE_LAYER ||--o{ ARCHITECTURE_ENTRY : groups

    USERS {
        UUID id PK
        TEXT name
        TEXT avatar_url
        TEXT email
        BOOLEAN safe_mode
        BOOLEAN enabled
        BOOLEAN locked
        BOOLEAN technical_newsletter_subscribed
    }

    PROJECT {
        UUID id PK
        UUID user_id
        TEXT title
        TEXT comment
        BOOLEAN is_deleted
        BOOLEAN is_favorite
        JSONB board_style
        TEXT_ARRAY visible_for_roles
        TIMESTAMP created_at
        TIMESTAMP updated_at
    }

    KANBAN {
        UUID id PK
        UUID project_id FK
        UUID user_id
        UUID template_id FK
        TEXT title
        JSONB status
        UUID parent_id
        JSONB board_style
        JSONB personal_style
    }

    COLUMNS {
        UUID id PK
        UUID kanban_id FK
        TEXT title
        JSONB color
        JSONB position
        JSONB status
        TEXT_ARRAY visible_for_roles
    }

    KANBAN_TASK {
        UUID id PK
        UUID kanban_id FK
        TEXT title
        TEXT description
        JSONB status
        UUID_ARRAY parent_tasks_id
        UUID sub_project_id
        TEXT priority
        JSONB sprint
    }
```

### Диаграмма анализа, шаблонов и рекомендаций

```mermaid
erDiagram
    USERS ||--o{ PROJECT_TEMPLATE : authors
    USERS ||--o{ KANBAN_TEMPLATE : authors
    USERS ||--o{ COLUMN_TEMPLATE : authors
    KANBAN ||--o{ KANO_TASK : analyzed_by
    KANBAN ||--o{ MOSCOW_TASK : analyzed_by
    COLUMNS ||--o{ KANO_TASK_COLUMN : places
    COLUMNS ||--o{ MOSCOW_TASK_COLUMN : places
    KANO_TASK ||--|| KANO_TASK_STATUS : has
    KANO_TASK ||--|| KANO_TASK_RATING : rated_as
    KANO_TASK ||--|| KANO_TASK_COLUMN : current_column
    MOSCOW_TASK ||--|| MOSCOW_TASK_STATUS : has
    MOSCOW_TASK ||--|| MOSCOW_TASK_RATING : rated_as
    MOSCOW_TASK ||--|| MOSCOW_TASK_COLUMN : current_column
    FEATURE_STORE }o..|| KANBAN_TASK : can_describe

    PROJECT_TEMPLATE {
        UUID id PK
        UUID author_id FK
        TEXT name
        UUID_ARRAY who_can_use
        TEXT description
        JSONB structure
        JSONB status
    }

    KANBAN_TEMPLATE {
        UUID id PK
        UUID author_id FK
        TEXT name
        UUID_ARRAY who_can_use
        JSONB structure
        JSONB status
    }

    COLUMN_TEMPLATE {
        UUID id PK
        UUID author_id FK
        TEXT name
        UUID_ARRAY who_can_use
        JSONB structure
        JSONB status
    }

    FEATURE_STORE {
        UUID id PK
        TEXT entity_type
        UUID entity_id
        TEXT feature_name
        JSONB feature_value
        TIMESTAMP timestamp
    }
```

### Диаграмма связей с chat-service

```mermaid
erDiagram
    PROJECT ||--o{ CHAT_LINK : has_project_chat
    KANBAN ||--o{ CHAT_LINK : has_board_chat
    KANBAN_TASK ||--o{ CHAT_LINK : has_task_chat
    USERS ||--o{ GLOBAL_USER_CHAT_LINK : member_a
    USERS ||--o{ GLOBAL_USER_CHAT_LINK : member_b
    PROJECT ||--|| PROJECT_CHAT_POSTGRES : projects_recent
    KANBAN ||--|| KANBAN_CHAT_POSTGRES : boards_recent
    KANBAN_TASK ||--|| TASK_CHAT_POSTGRES : tasks_recent
    USERS ||--o{ USER_CHAT_POSTGRES : direct_chats
    CHAT_DATA_MAPPING }o..|| PROJECT_CHAT_POSTGRES : maps
    CHAT_DATA_MAPPING }o..|| KANBAN_CHAT_POSTGRES : maps
    CHAT_DATA_MAPPING }o..|| TASK_CHAT_POSTGRES : maps
    CHAT_DATA_MAPPING }o..|| USER_CHAT_POSTGRES : maps

    CHAT_LINK {
        UUID id PK
        TEXT chat_id UK
        TEXT chat_type
        UUID project_id FK
        UUID board_id
        UUID task_id
        UUID created_by
        TIMESTAMP created_at
    }

    GLOBAL_USER_CHAT_LINK {
        UUID id PK
        TEXT chat_id UK
        TEXT chat_type
        UUID member_a_user_id
        UUID member_b_user_id
        UUID created_by
        TIMESTAMP created_at
    }

    CHAT_DATA_MAPPING {
        UUID pg_id PK
        TEXT external_chat_id
        TEXT external_db_type
        TEXT shard_id
        TEXT link_type
        TEXT sync_status
        JSONB meta
    }
```

### Словарь таблиц project-service

| Таблица | Назначение | Ключевые поля |
|---|---|---|
| `users` | Локальная проекция пользователей из user-service для доступа, чатов и safe mode. | `id UUID PK`, `name TEXT`, `avatar_url TEXT`, `email TEXT`, `safe_mode BOOLEAN DEFAULT false`, `enabled BOOLEAN DEFAULT true`, `locked BOOLEAN DEFAULT false`, `technical_newsletter_subscribed BOOLEAN DEFAULT false` |
| `project` | Проекты пользователя и общие настройки проекта/досок. | `id UUID PK`, `user_id UUID`, `title TEXT`, `comment TEXT`, `is_deleted BOOLEAN DEFAULT false`, `board_style JSONB`, `visible_for_roles TEXT[]`, `task_reminder_frequency TEXT`, `task_reminder_next_send TIMESTAMP`, `is_favorite BOOLEAN DEFAULT false`, `avatar_path TEXT`, `avatar_file_type TEXT`, `avatar_needs_blur BOOLEAN DEFAULT false`, `avatar_moderation_pending BOOLEAN DEFAULT false`, `avatar_moderation_hash TEXT`, `title_moderated TEXT`, `comment_moderated TEXT`, `title_moderated_at TIMESTAMPTZ`, `comment_moderated_at TIMESTAMPTZ`, `created_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP`, `updated_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP` |
| `project_status` | Жизненный цикл и служебный статус проекта. | `id UUID PK/FK project.id`, `status JSONB` |
| `project_position` | Пользовательский порядок проектов. | `id UUID PK/FK project.id`, `position JSONB NOT NULL` |
| `project_user_hidden` | Скрытые проекты без отзыва общих прав доступа. | `project_id UUID PK/FK project.id ON DELETE CASCADE`, `user_id UUID PK/FK users.id ON DELETE CASCADE`, `hidden_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP` |
| `project_file` | Метаданные файлов проекта. | `id UUID PK`, `project_id UUID FK`, `file_url TEXT`, `file_type TEXT`, `uploaded_at TIMESTAMP`, `needs_blur BOOLEAN DEFAULT false`, `moderation_pending BOOLEAN DEFAULT false`, `moderation_hash TEXT` |
| `project_template` | Шаблоны проектов с вложенной структурой досок, колонок и задач. | `id UUID PK`, `author_id UUID FK users.id`, `name TEXT`, `who_can_use UUID[]`, `description TEXT`, `comment TEXT`, `structure JSONB`, `status JSONB` |
| `kanban` | Доски проекта. | `id UUID PK`, `project_id UUID FK project.id`, `user_id UUID`, `template_id UUID FK kanban_template.id`, `title TEXT`, `comment TEXT`, `is_deleted BOOLEAN DEFAULT false`, `status JSONB`, `parent_id UUID`, `board_style JSONB`, `personal_style JSONB`, `title_moderated TEXT`, `comment_moderated TEXT`, `title_moderated_at TIMESTAMPTZ`, `comment_moderated_at TIMESTAMPTZ` |
| `kanban_template` | Переиспользуемые шаблоны досок. | `id UUID PK`, `author_id UUID FK users.id`, `name TEXT`, `who_can_use UUID[]`, `description TEXT`, `comment TEXT`, `structure JSONB`, `status JSONB` |
| `columns` | Колонки внутри доски. | `id UUID PK`, `kanban_id UUID FK kanban.id`, `title TEXT`, `comment TEXT`, `color JSONB`, `position JSONB`, `is_deleted BOOLEAN DEFAULT false`, `status JSONB`, `visible_for_roles TEXT[]`, `title_moderated TEXT`, `comment_moderated TEXT`, `title_moderated_at TIMESTAMPTZ`, `comment_moderated_at TIMESTAMPTZ` |
| `column_template` | Переиспользуемые шаблоны колонок. | `id UUID PK`, `author_id UUID FK users.id`, `name TEXT`, `who_can_use UUID[]`, `description TEXT`, `comment TEXT`, `structure JSONB`, `status JSONB` |
| `kanban_file` | Метаданные файлов доски. | `id UUID PK`, `kanban_id UUID FK kanban.id`, `file_url TEXT`, `file_type TEXT`, `uploaded_at TIMESTAMP`, `needs_blur BOOLEAN DEFAULT false`, `moderation_pending BOOLEAN DEFAULT false`, `moderation_hash TEXT` |
| `kanban_task` | Задачи на канбан-досках. | `id UUID PK`, `kanban_id UUID FK kanban.id`, `title TEXT`, `description TEXT`, `performings JSONB[]`, `performings_img TEXT[]`, `is_deleted BOOLEAN DEFAULT false`, `status JSONB`, `comment TEXT`, `visible_for_roles TEXT[]`, `parent_tasks_id UUID[]`, `sub_project_id UUID`, `priority TEXT`, `sprint JSONB`, `difficulty_of_implementation TEXT`, `color_indication TEXT`, `title_moderated TEXT`, `description_moderated TEXT`, `comment_moderated TEXT`, `title_moderated_at TIMESTAMPTZ`, `description_moderated_at TIMESTAMPTZ`, `comment_moderated_at TIMESTAMPTZ` |
| `kanban_task_column` | Текущее размещение задачи в колонке. | `id UUID PK/FK kanban_task.id`, `column UUID FK columns.id` |
| `kanban_task_time` | Плановые даты задачи. | `id UUID PK/FK kanban_task.id`, `start_date TIMESTAMP`, `end_date TIMESTAMP` |
| `kanban_task_files` | Метаданные файлов задачи. | `id UUID PK`, `kanban_task_id UUID FK kanban_task.id`, `file_url TEXT`, `file_type TEXT`, `uploaded_at TIMESTAMP`, `needs_blur BOOLEAN DEFAULT false`, `moderation_pending BOOLEAN DEFAULT false`, `moderation_hash TEXT` |
| `task_file` | Раннее/служебное хранилище файлов задачи. | `id UUID PK`, `task_id UUID FK kanban_task.id`, `file_url TEXT`, `file_type TEXT`, `uploaded_at TIMESTAMP` |
| `task_reminder` | Напоминания по задачам. | `id UUID PK`, `task_id UUID`, `user_id UUID`, `frequency TEXT`, `next_send TIMESTAMP` |
| `task_note` | Заметки по задачам и архитектурные/обосновательные записи. | `id UUID PK`, `kanban_task_id UUID FK kanban_task.id`, `title TEXT`, `content TEXT`, `created_at TIMESTAMP`, `updated_at TIMESTAMP`, `note_type TEXT` |
| `closure_table` | Резервная таблица иерархии задач/досок. | `ancestor_id UUID PK`, `descendant_id UUID PK`, `ancestor_kanban_id UUID`, `depth INTEGER`, `title TEXT`, `description TEXT`, `visible_for_roles TEXT` |
| `kano_task` | Запись Kano-анализа на доске. | `id UUID PK`, `kanban_id UUID FK kanban.id`, `title TEXT`, `description TEXT`, `performing TEXT`, `performing_img TEXT`, `is_deleted BOOLEAN`, `status JSONB`, `comment TEXT`, `visible_for_roles TEXT[]` |
| `kano_task_status` | Статус Kano-записи. | `id UUID PK/FK kano_task.id`, `status TEXT` |
| `kano_task_rating` | Агрегированная оценка Kano-записи. | `id UUID PK/FK kano_task.id`, `quanity BIGINT`, `sum BIGINT` |
| `kano_task_column` | Размещение Kano-записи в колонке. | `id UUID PK/FK kano_task.id`, `column UUID FK columns.id` |
| `moscow_task` | Запись MoSCoW-анализа на доске. | `id UUID PK`, `kanban_id UUID FK kanban.id`, `title TEXT`, `description TEXT`, `performing TEXT`, `performing_img TEXT`, `is_deleted BOOLEAN`, `status JSONB`, `comment TEXT`, `visible_for_roles TEXT[]` |
| `moscow_task_status` | Статус MoSCoW-записи. | `id UUID PK/FK moscow_task.id`, `status TEXT` |
| `moscow_task_rating` | Агрегированная оценка MoSCoW-записи. | `id UUID PK/FK moscow_task.id`, `quanity BIGINT DEFAULT 0`, `sum BIGINT` |
| `moscow_task_column` | Размещение MoSCoW-записи в колонке. | `id UUID PK/FK moscow_task.id`, `column UUID FK columns.id` |
| `feature_store` | Хранилище вычисленных признаков для задач, пользователей и аналитики. | `id UUID PK`, `entity_type TEXT`, `entity_id UUID`, `feature_name TEXT`, `feature_value JSONB`, `timestamp TIMESTAMP` |
| `architecture_layer` | Справочник архитектурных слоев и категорий. | `id UUID PK`, `title TEXT`, `description TEXT`, `source TEXT`, `position INTEGER` |
| `architecture_entry` | Выделенные архитектурные фрагменты из задач/заметок. | `id UUID PK`, `layer_id UUID FK architecture_layer.id`, `source_type TEXT`, `source_id UUID`, `excerpt TEXT`, `comment TEXT`, `created_at TIMESTAMP` |
| `invitation` | Приглашения пользователей в проекты. | `invitee_id UUID PK/FK users.id`, `inviter_id UUID PK/FK users.id`, `project_id UUID PK/FK project.id`, `access_rights JSONB`, `is_active BOOLEAN DEFAULT false` |
| `invitation_token` | Токены подтверждения проектных приглашений. | `invitation_token_pkey UUID PK`, `invitee_id UUID FK`, `inviter_id UUID FK`, `project_id UUID FK`, `target_project_ids UUID[] DEFAULT '{}'`, `token TEXT UK`, `confirmed_at TIMESTAMP NULL`, `created_at TIMESTAMP`, `expires_at TIMESTAMP` |
| `chat_link` | Связь сущностей project-service с чатами chat-service. | `id UUID PK`, `chat_id TEXT UK`, `chat_type TEXT`, `project_id UUID`, `board_id UUID`, `task_id UUID`, `created_by UUID`, `created_at TIMESTAMP DEFAULT now()` |
| `global_user_chat_link` | Глобальные личные чаты вне контекста проекта. | `id UUID PK`, `chat_id TEXT UK`, `chat_type TEXT DEFAULT 'user'`, `member_a_user_id UUID`, `member_b_user_id UUID`, `created_by UUID`, `created_at TIMESTAMP DEFAULT now()` |
| `project_chat_postgres` | PostgreSQL-проекция проектного чата. | `project_id UUID PK/FK project.id`, `recent_messages JSONB`, `users_data JSONB[]`, `ava_url TEXT`, `title TEXT` |
| `kanban_chat_postgres` | PostgreSQL-проекция чата доски. | `kanban_id UUID PK/FK kanban.id`, `recent_messages JSONB`, `users_data JSONB[]`, `ava_url TEXT`, `title TEXT` |
| `task_chat_postgres` | PostgreSQL-проекция чата задачи. | `task_id UUID PK`, `recent_messages JSONB`, `users_data JSONB[]`, `ava_url TEXT`, `title TEXT` |
| `user_chat_postgres` | PostgreSQL-проекция прямого чата между пользователями. | `id UUID PK`, `app_user1_id UUID FK users.id`, `app_user2_id UUID FK users.id`, `recent_messages JSONB`, `user1_data JSONB`, `user2_data JSONB`, `ava_url TEXT`, `title TEXT` |
| `chat_data_mapping` | Техническое соответствие локальной chat-записи и внешнего chat backend. | `pg_id UUID PK`, `external_chat_id TEXT`, `external_db_type TEXT`, `shard_id TEXT`, `link_type TEXT`, `sync_status TEXT`, `meta JSONB`, `created_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP`, `updated_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP` |

### Индексы и ограничения project-service

| Объект | Индекс/ограничение | Смысл |
|---|---|---|
| `project` | `project_index_0(title)` | Поиск/сортировка проектов по названию. |
| `columns` | `columns_index_0(title)`, `columns_index_1(kanban_id)` | Поиск колонок и выборка колонок доски. |
| `kanban_task` | `kanban_task_index_0(title)`, `kanban_task_index_1(description)`, `kanban_task_sub_project_idx(sub_project_id)` | Поиск задач и переход от задачи к под-проекту. |
| `feature_store` | `(entity_id, entity_type)`, `(feature_name)` | Быстрый доступ к признакам сущностей и признакам одного типа. |
| `architecture_entry` | `(source_id, layer_id, created_at DESC)`, `(layer_id, created_at DESC)` | Выборка архитектурных фрагментов по источнику и слою. |
| `invitation_token` | `invitation_token_token_key(token)` | Уникальность токена подтверждения. |
| `invitation` | `invitation_active_access_idx(project_id, invitee_id) WHERE is_active = true` | Быстрая проверка активного доступа к проекту. |
| `chat_link` | `chat_link_chat_id_key(chat_id)` | Один `chat_id` не должен повторяться в локальных связях. |
| `chat_link` | `chat_link_project_scope_key(project_id) WHERE chat_type = 'project' AND board_id IS NULL AND task_id IS NULL` | Один project-chat на проект. |
| `chat_link` | `chat_link_board_scope_key(board_id) WHERE chat_type = 'kanban' AND board_id IS NOT NULL AND task_id IS NULL` | Один board-chat на доску. |
| `chat_link` | `chat_link_task_scope_key(task_id) WHERE chat_type = 'task' AND task_id IS NOT NULL` | Один task-chat на задачу. |
| `global_user_chat_link` | `global_user_chat_link_chat_id_key(chat_id)` | Уникальность глобального DM по `chat_id`. |
| `global_user_chat_link` | `global_user_chat_link_member_pair_key(member_a_user_id, member_b_user_id)` | Один глобальный DM на пару пользователей. |
| `global_user_chat_link` | `CHECK member_a_user_id <> member_b_user_id`, `CHECK member_a_user_id::text < member_b_user_id::text`, `CHECK chat_type = 'user'` | Детерминированный порядок участников и запрет чата с самим собой. |

## Chat-service: Cassandra `flexikanban_chat`

### Диаграмма Cassandra-хранилища

```mermaid
flowchart LR
    ProjectScope["project_chat\nproject_id PK"] --> ProjectMessages["project_chat_messages\nPK((chat_id), edited_at, id)"]
    BoardScope["kanban_chat\nkanban_id PK"] --> BoardMessages["kanban_chat_messages\nPK((chat_id), edited_at, id)"]
    TaskScope["task_chat\nid PK"] --> TaskMessages["task_chat_messages\nPK((chat_id), edited_at, id)"]
    UserScope["user_chat\nid PK"] --> UserMessages["user_chat_messages\nPK((chat_id), edited_at, id)"]
    UserScope --> UserLookup["user_chat_by_member\nPK((member_user_id), chat_id)"]
    Profiles["user_profile_by_id\nuser_id PK"] -. hydrates sender/member/interlocutor .-> ProjectMessages
    Profiles -. hydrates sender/member/interlocutor .-> BoardMessages
    Profiles -. hydrates sender/member/interlocutor .-> TaskMessages
    Profiles -. hydrates sender/member/interlocutor .-> UserMessages
    ProjectMessages --> Attachments["Файлы вложений\nCHAT_ATTACHMENTS_STORAGE_DIR"]
    BoardMessages --> Attachments
    TaskMessages --> Attachments
    UserMessages --> Attachments
```

### Словарь таблиц chat-service

| Таблица | Ключ | Поля | Назначение |
|---|---|---|---|
| `task_chat` | `id uuid PRIMARY KEY` | `parent uuid`, `messages text`, `id_social_network list<text>`, `users_data list<text>`, `ava_url text`, `title text`, `data text` | Legacy-контейнер task-чата с кэшированными метаданными. |
| `kanban_chat` | `kanban_id uuid PRIMARY KEY` | `recent_messages list<text>`, `id_social_network list<text>`, `users_data list<text>`, `ava_url text`, `title text`, `data text` | Legacy-контейнер чата доски. |
| `project_chat` | `project_id uuid PRIMARY KEY` | `recent_messages list<text>`, `id_social_network list<text>`, `users_data list<text>`, `ava_url text`, `title text`, `data text` | Legacy-контейнер проектного чата. |
| `user_chat` | `id uuid PRIMARY KEY` | `app_user1_id uuid`, `app_user2_id uuid`, `recent_messages list<text>`, `id_social_network list<text>`, `user1_data text`, `user2_data text`, `ava_url text`, `title text`, `data text` | Контейнер личного чата. |
| `user_chat_by_member` | `PRIMARY KEY ((member_user_id), chat_id)` | `member_user_id uuid`, `chat_id uuid`, `interlocutor_user_id uuid`, `interlocutor_data text` | Lookup-таблица для списка личных чатов пользователя. |
| `user_profile_by_id` | `user_id uuid PRIMARY KEY` | `display_name text`, `avatar_url text`, `email text`, `safe_mode boolean`, `updated_at timestamp` | Локальный кэш профиля пользователя для гидратации отправителей и участников. |
| `project_chat_messages` | `PRIMARY KEY ((chat_id), edited_at, id)` | `chat_id uuid`, `edited_at timestamp`, `id uuid`, `sender_id uuid`, `sender_data text`, `content text`, `content_moderated text`, `moderation_status text`, `status text` | История сообщений проектного чата, сортировка `edited_at DESC, id DESC`. |
| `kanban_chat_messages` | `PRIMARY KEY ((chat_id), edited_at, id)` | `chat_id uuid`, `edited_at timestamp`, `id uuid`, `sender_id uuid`, `sender_data text`, `content text`, `content_moderated text`, `moderation_status text`, `status text` | История сообщений чата доски. |
| `task_chat_messages` | `PRIMARY KEY ((chat_id), edited_at, id)` | `chat_id uuid`, `edited_at timestamp`, `id uuid`, `sender_id uuid`, `sender_data text`, `content text`, `content_moderated text`, `moderation_status text`, `status text` | История сообщений task-чата. |
| `user_chat_messages` | `PRIMARY KEY ((chat_id), edited_at, id)` | `chat_id uuid`, `edited_at timestamp`, `id uuid`, `sender_id uuid`, `sender_data text`, `content text`, `content_moderated text`, `moderation_status text`, `status text` | История сообщений личного чата. |

### Индексы и особенности chat-service

| Объект | Индекс/особенность | Смысл |
|---|---|---|
| `project_chat_messages` | `CREATE INDEX ON sender_id` | Поиск сообщений по отправителю. |
| `kanban_chat_messages` | `CREATE INDEX ON sender_id` | Поиск сообщений по отправителю. |
| `task_chat_messages` | `CREATE INDEX ON sender_id` | Поиск сообщений по отправителю. |
| `user_chat_messages` | `CREATE INDEX ON sender_id` | Поиск сообщений по отправителю. |
| Все `*_chat_messages` | `CLUSTERING ORDER BY (edited_at DESC, id DESC)` | Быстрая выдача последних сообщений чата. |
| Вложения | Не отдельная таблица | Бинарные данные хранятся в `CHAT_ATTACHMENTS_STORAGE_DIR`; в сообщениях хранится текстовое/JSON-представление контента и метаданных. |
| Инициализация схемы | `POST /internal/schema`, gRPC `InitializeSchema`, `CHAT_SCHEMA_AUTO_MIGRATE=true` | Сервис сам создает keyspace, таблицы, индексы и optional ALTER для moderation-полей. |

## Split-сервис: PostgreSQL

### Диаграмма split-сервиса

```mermaid
erDiagram
    TASKS ||--o{ TEXT_PARTS : produces
    TASKS ||--|| MERGE_RESULTS : aggregates
    DATASET_ENTRIES }o..o{ TASKS : training_source_for

    TASKS {
        UUID id PK
        UUID user_id
        TEXT original_text
        STRING language
        ENUM status
        TIMESTAMPTZ created_at
        TIMESTAMPTZ updated_at
    }

    TEXT_PARTS {
        INTEGER id PK
        UUID task_id FK
        INTEGER part_index
        TEXT text
    }

    MERGE_RESULTS {
        INTEGER id PK
        UUID task_id FK_UK
        TEXT merged_text
        STRING language
        TIMESTAMPTZ created_at
    }

    DATASET_ENTRIES {
        INTEGER id PK
        TEXT input_text
        TEXT target_text
        STRING language
        TIMESTAMPTZ created_at
    }
```

### Словарь таблиц split-сервиса

| Таблица | Назначение | Ключевые поля |
|---|---|---|
| `tasks` | Входящие составные задачи пользователя для ML-декомпозиции. | `id UUID PK`, `user_id UUID NULL INDEX`, `original_text TEXT NOT NULL`, `language VARCHAR(5) NULL`, `status task_status NOT NULL DEFAULT PENDING`, `created_at TIMESTAMPTZ DEFAULT now()`, `updated_at TIMESTAMPTZ DEFAULT now()` |
| `text_parts` | Атомарные подзадачи, полученные после split-обработки. | `id INTEGER PK AUTOINCREMENT`, `task_id UUID FK tasks.id ON DELETE CASCADE INDEX`, `part_index INTEGER NOT NULL`, `text TEXT NOT NULL` |
| `merge_results` | Агрегированный результат модели по задаче. | `id INTEGER PK AUTOINCREMENT`, `task_id UUID FK tasks.id ON DELETE CASCADE UNIQUE INDEX`, `merged_text TEXT NOT NULL`, `language VARCHAR(5) NULL`, `created_at TIMESTAMPTZ DEFAULT now()` |
| `dataset_entries` | Обучающие пары `input_text -> target_text` для Data Flywheel. | `id INTEGER PK AUTOINCREMENT`, `input_text TEXT NOT NULL`, `target_text TEXT NOT NULL`, `language VARCHAR(5) NOT NULL DEFAULT 'en'`, `created_at TIMESTAMPTZ DEFAULT now()` |

### Enum split-сервиса

| Enum | Значения |
|---|---|
| `task_status` | `PENDING`, `PROCESSING`, `DONE`, `ERROR` |

### Особенности split-сервиса

- Alembic пока не подключен к каталогу миграций.
- Схема создается при старте API через `init_db()` и `Base.metadata.create_all()`.
- Для совместимости при старте выполняется `ALTER TABLE tasks ADD COLUMN IF NOT EXISTS user_id UUID` и создается индекс `ix_tasks_user_id`.

## Что включать в дипломную ER-схему

Для компактной дипломной схемы достаточно трех блоков:

1. **Доски и задачи**: `project`, `kanban`, `columns`, `kanban_task`, `kanban_task_column`, `kanban_task_time`, `project_file`, `kanban_file`, `kanban_task_files`.
2. **Чаты**: `chat_link`, `global_user_chat_link`, `project_chat_postgres`, `kanban_chat_postgres`, `task_chat_postgres`, `user_chat_postgres` плюс Cassandra-таблицы `*_chat_messages`.
3. **Split-модель**: `tasks`, `text_parts`, `merge_results`, `dataset_entries`.

Таблицы `users`, `invitation`, `invitation_token`, шаблоны, `feature_store` и архитектурные таблицы можно показывать как вспомогательные, если нужна полная схема окружения подсистемы.
