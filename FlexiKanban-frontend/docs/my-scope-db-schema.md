# Схемы баз данных моей подсистемы

Граница изменилась: в визуализацию входят **таблицы моей подсистемы** и **таблицы соседних подсистем, напрямую связанные с ними**.

Правило отбора:

- если таблица `A` относится к моей подсистеме, она попадает в схему;
- если таблица `A` напрямую связана с таблицей `B` из другой подсистемы, таблица `B` тоже попадает в схему;
- если таблица `C` относится к другой подсистеме и связана только с `B`, но не связана напрямую с моей таблицей `A`, таблица `C` не попадает в схему.

## Основная визуализация

Для визуализации используй DBML:

- `docs/db-schema/project-service-my-scope.dbml` - project-service: доска, задачи, файлы, анализ, chat-связи и внешние таблицы первого круга.
- `docs/db-schema/chat-service-cassandra.dbml` - Cassandra: таблицы чатов, сообщений, индекса direct-чатов и cache профилей, плюс внешние `project`, `kanban`, `kanban_task`, `app_user` первого круга.
- `docs/db-schema/split-service.dbml` - PostgreSQL split-сервиса. `tasks.user_id` показан как обычный UUID из access token без физической FK-связи; источник Data Flywheel для дообучения отмечен через `tasks` и `merge_results`.

Открытие:

1. Зайти на https://dbdiagram.io.
2. Создать новую диаграмму.
3. Вставить содержимое нужного `.dbml`.
4. Экспортировать PNG/SVG/PDF для РПЗ.

## Что входит в project-service ERD

Мои таблицы board/task/chat-link контура:

- `kanban`
- `columns`
- `kanban_task`
- `kanban_task_column`
- `kanban_task_time`
- `kanban_task_status`
- `kanban_task_rating`
- `closure_table`
- `kanban_file`
- `kanban_task_files`
- `task_file`
- `kano_*`
- `moscow_*`
- `chat_link`
- `global_user_chat_link`
- `project_chat_postgres`
- `kanban_chat_postgres`
- `task_chat_postgres`
- `user_chat_postgres`
- `chat_data_mapping`

Внешние таблицы первого круга, которые включены из-за прямой связи:

- `project` - связан с `kanban.project_id`, `kanban_task.sub_project_id`, `chat_link.project_id`, `project_chat_postgres.project_id`.
- `users` - связан с `kanban.user_id`, `chat_link.created_by`, `global_user_chat_link.*user_id`, `user_chat_postgres.*user_id`, `task_reminder.user_id`.
- `kanban_template` - связан с `kanban.template_id`.
- `task_reminder` - связан с `kanban_task`.
- `task_note` - связан с `kanban_task`.
- `architecture_entry` и `architecture_layer` - связаны с задачей через task architecture entries.
- `feature_store` - включен для task-связи `entity_type=task`.

Что не включается, потому что это уже не прямая связь с моими таблицами:

- `invitation`, `invitation_token`, `project_user_hidden`;
- `project_status`, `project_position`;
- `project_template`, `column_template`;
- `project_file`, если схема строится от сценария открытия доски и файлов доски/задачи;
- таблицы email, moderation, notification и admin-panel.

## Где сверять точную схему

Backend admin-panel:

- `/admin/app/databases` -> `Project Service DB`: живая PostgreSQL-схема `flexikanban_projects` через Adminer.
- `/admin/app/databases` -> `Chat Service DB (cassandra-web)`: живая Cassandra-схема keyspace `flexikanban_chat`.
- `/admin/app/docs` -> Docs Hub: `docs/services/project-service/data.md` и `docs/services/chat-service/data.md`.

Репозитории:

- `C:\Users\AnJJe-Zenbook\Documents\GitHub\FlexiKanbanBackend\project-service-main\migrations`
- `C:\Users\AnJJe-Zenbook\Documents\GitHub\FlexiKanbanBackend\chat-service\internal\adapters\repository\cassandra\session.go`
- `C:\Users\AnJJe-Zenbook\Documents\GitHub\FlexiKanbanSplitModel\api\db.py`
- `C:\Users\AnJJe-Zenbook\Documents\GitHub\FlexiKanbanSplitModel\ml\data.py`
- `C:\Users\AnJJe-Zenbook\Documents\GitHub\FlexiKanbanSplitModel\ml\export_dataset.py`

Split-сервис в backend admin-panel не подключен, поэтому для него точный источник - репозиторий `FlexiKanbanSplitModel` и его собственная PostgreSQL БД при запуске compose. Первичное обучение читает локальные CSV `kanban_dataset_en.csv` и `kanban_dataset_ru.csv`; optional fine-tune сначала экспортирует завершенные результаты из `tasks` + `merge_results` в CSV.
