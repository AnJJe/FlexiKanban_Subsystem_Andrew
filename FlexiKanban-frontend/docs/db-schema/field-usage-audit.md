# Аудит использования полей схем БД

Дата анализа: 2026-05-10.

Документ не меняет схему. Это список расхождений между схемой, backend-реализацией и frontend-реализацией для моей подсистемы: доски, задачи, файлы доски/задач, анализ задач, чаты и split-service. В таблицы включены также внешние таблицы первого круга, с которыми моя подсистема связана напрямую.

## Кандидаты на удаление

Эти поля и таблицы выглядят наиболее вероятными кандидатами на удаление из схемы. Перед удалением стоит проверить live-данные через админ-панель: наличие строк, миграции старых данных и внешние отчеты/скрипты.

| Таблица / поле | Реализация на бэке | Реализация на фронте | Рекомендация |
|---|---|---|---|
| `project-service.kanban_task.performings` | В runtime INSERT/UPDATE задачи поле не участвует. Исполнители сейчас живут в JSON `kanban_task.status.assignees`; usecase дополнительно гидратит это поле из `status`. | Модальное окно задачи работает с `assignees`/`reviewers`, а не с `performings`. | Высокий приоритет на удаление после проверки live-данных. |
| `project-service.kanban_task.performings_img` | Аналогично `performings`: runtime хранит аватары исполнителей в `status.assignees_img`. | Фронт использует `assigneesImg`/`reviewersImg` из API-модели задачи, не отдельное поле `performings_img`. | Высокий приоритет на удаление после проверки live-данных. |
| `project-service.kanban_task_status.*` | Таблица есть в DDL/миграциях, но runtime-репозитории не читают и не пишут ее. Статус задачи хранится в `kanban_task.status`, а статусы анализа вынесены в `kano_task_status` и `moscow_task_status`. | Отдельного UI для этой таблицы нет; состояние задачи идет через task JSON/status и анализ. | Высокий приоритет: удалить таблицу, если не нужна миграция исторических данных. |
| `project-service.kanban_task_rating.*` | Таблица есть в DDL/миграциях, но runtime-код ее не использует. Оценки анализа живут в `kano_task_rating` и `moscow_task_rating`. | На фронте нет отдельной базовой оценки задачи через `kanban_task_rating`. | Высокий приоритет: удалить таблицу, если нет скрытого отчета/legacy API. |
| `project-service.task_file.*` | Runtime использует `kanban_task_files`: загрузка, выборка, скачивание, удаление. `task_file` остается только в DDL/комментариях. | API задач работает с файлами через task file endpoints; строка `task_file` встречается только как fallback-имя файла при скачивании. | Высокий приоритет: удалить таблицу после проверки, что она пустая. |
| `project-service.task_note.*` | Таблица есть в миграциях, комментарий к схеме прямо фиксирует, что runtime почти не использует ее. API/репозитории заметок задачи не обнаружены. | Отдельного UI заметок задачи нет; есть комментарий задачи и комментарии в анализе. | Высокий приоритет, если фича заметок не планируется. Иначе нужно реализовать endpoints и UI. |
| `project-service.closure_table.*` | Таблица не участвует в runtime. Иерархия задач работает через `kanban_task.parent_tasks_id` и `sub_project_id`, usecase обходит связи задач напрямую. | Фронт работает с родительскими задачами/подпроектами через модель задачи, не через closure table. | Высокий приоритет: удалить, если не планируется оптимизация деревьев задач через closure table. |
| `project-service.task_reminder.*` | Отдельная таблица напоминаний задачи не используется. Проектные напоминания реализованы отдельно через поля `project.task_reminder_frequency` и `project.task_reminder_next_send`. | На фронте есть настройки проектных напоминаний, но нет UI напоминаний конкретной задачи. | Высокий приоритет для удаления именно таблицы `task_reminder`; проектные reminder-поля не трогать. |
| `project-service.kano_task.performing` | При upsert анализа бэк записывает `NULL`; чтение анализа это поле не использует. | UI анализа Kano не показывает исполнителя из `kano_task.performing`. | Высокий приоритет на удаление поля. |
| `project-service.kano_task.performing_img` | При upsert анализа бэк записывает `NULL`; чтение анализа это поле не использует. | UI анализа Kano не показывает отдельный avatar performer. | Высокий приоритет на удаление поля. |
| `project-service.moscow_task.performing` | При upsert анализа бэк записывает `NULL`; чтение анализа это поле не использует. | UI MoSCoW-анализа не показывает исполнителя из этого поля. | Высокий приоритет на удаление поля. |
| `project-service.moscow_task.performing_img` | При upsert анализа бэк записывает `NULL`; чтение анализа это поле не использует. | UI MoSCoW-анализа не показывает отдельный avatar performer. | Высокий приоритет на удаление поля. |
| `project-service.kano_task.status` | Upsert сохраняет старый JSON через `COALESCE`, но фактический статус анализа читается из `kano_task_status.status`. | Фронт получает статус анализа из snapshot-структуры, завязанной на статусные таблицы. | Средне-высокий приоритет: поле похоже на legacy-дубликат. |
| `project-service.moscow_task.status` | Аналогично Kano: фактический статус анализа читается из `moscow_task_status.status`. | Фронт использует статус MoSCoW из snapshot-структуры анализа. | Средне-высокий приоритет: поле похоже на legacy-дубликат. |
| `split-service.dataset_entries.*` | SQLAlchemy-модель есть, но API и worker ее не заполняют. Экспорт датасета строится из `tasks + merge_results`, а не из `dataset_entries`. | Фронт split-service не работает с таблицей датасета напрямую. | Высокий приоритет: удалить таблицу, если не будет отдельного пайплайна ручной разметки/обучения. |
| `split-service.TaskStatus.PROCESSING` | Значение enum есть и описано в документации как стадия жизненного цикла, но код создает `PENDING`, затем по Kafka-результату ставит `DONE` или `ERROR`; `PROCESSING` не выставляется. | Фронт/клиент может видеть только фактически возвращаемые статусы. | Не поле таблицы, но кандидат на чистку схемы enum либо на реализацию перехода `PROCESSING` в worker/server. |

## Спорные поля

Эти поля не стоит удалять автоматически. Они либо реализованы только на бэке, либо нужны как денормализованный snapshot, либо связаны с планируемыми/админскими сценариями.

| Таблица / поле | Реализация на бэке | Реализация на фронте | Рекомендация |
|---|---|---|---|
| `project-service.kano_task.title`, `description`, `kanban_id`, `visible_for_roles` | Бэк копирует значения из исходной задачи при создании анализа, но response анализа в основном использует `comment` и связанные таблицы статуса/рейтинга/колонок. | UI анализа показывает результат анализа, а не отдельные snapshot-поля задачи. | Пересмотреть как snapshot. Если snapshot не нужен, поля можно сократить; если нужен аудит состояния задачи на момент анализа, оставить. |
| `project-service.moscow_task.title`, `description`, `kanban_id`, `visible_for_roles` | Та же картина, что у `kano_task`: часть полей хранится как копия исходной задачи. | UI MoSCoW не редактирует эти поля отдельно. | Пересмотреть как snapshot, не удалять без решения по истории анализа. |
| `project-service.columns.comment` | Бэк-модель и repository поддерживают поле. | В текущей UI-модалке колонки редактируются title/color; отдельного поля комментария нет. | Backend-only поле. Удалять только если комментарии колонок точно не входят в продукт. |
| `project-service.columns.status` | Бэк поддерживает поле и использует JSON/status-структуру колонки. | Фронт не дает отдельного редактора статуса колонки. | Оставить, если статус нужен для шаблонов/будущей логики; иначе кандидат низкого приоритета. |
| `project-service.columns.visible_for_roles` | Бэк поддерживает роли видимости. | В UI доски нет полноценного управления ролями видимости колонки. | Backend-only. Не удалять, если планируются роли/доступы. |
| `project-service.kanban.board_style` | Бэк хранит стиль доски и шаблонные настройки. | Фронт работает с доской, но не дает полноценного редактора `board_style`. | Низкий приоритет: поле связано с шаблонами/стилем, удалять только после решения по кастомизации доски. |
| `project-service.kanban.personal_style` | Бэк хранит персональные настройки. | На фронте нет явного редактора персонального стиля доски. | Низкий приоритет: оставить, если планируется персонализация. |
| `project-service.kanban.status` | Бэк поддерживает JSON/status доски. | Фронт не редактирует поле напрямую. | Низкий приоритет: поле может быть служебным для шаблонов/состояний. |
| `project-service.architecture_layer.*`, `architecture_entry.*` | CRUD-обработчики и repository реализованы на бэке. | В текущем фронте полноценного UI архитектурных слоев/записей не найдено; видны только следы шаблонов/рекомендаций. | Не удалять как неиспользуемое на бэке. Пометить как backend-only/планируемая фронтовая часть. |
| `project-service.feature_store.*` | Repository реализован и работает как project-level хранилище признаков. | Прямого UI для feature store нет; фронт видит эффект косвенно через рекомендации/шаблоны, если они включены. | Не удалять. Но в текущей DBML-схеме стоит пересмотреть связь: `entity_id` фактически используется как `project_id`, а не как `kanban_task.id`. |
| `chat-service.*.id_social_network` | Chat-service хранит поле в доменной модели и repository. | В UI чатов социальная сеть не отображается и не редактируется. | Низкий приоритет: удалить только если точно не нужна интеграция внешних/глобальных чатов. |
| `chat-service.*.data` | Бэк использует `Extra` как расширяемые метаданные; project-service кладет туда контекст вроде `project_id` для direct/global chat. | Фронт не редактирует `data`, но может зависеть от уже подготовленного backend-контекста. | Не удалять без проверки chat sync/direct chat сценариев. |
| `chat-service.*.content_moderated`, `moderation_status` | Бэк использует safe-mode/moderation pipeline. | Фронт получает moderation/safe-mode состояния сообщений. | Не удалять. Это не UI-only поле, а часть pipeline безопасности. |
| `project-service.project.task_reminder_next_send` | Бэк использует как служебное поле планировщика проектных напоминаний. | Фронт не редактирует напрямую, но настраивает `task_reminder_frequency`. | Не удалять как "неиспользуемое на фронте": это backend operational field. |

## Проверенные используемые области

Эти части схемы сейчас выглядят связанными с работающим функционалом и не попали в кандидаты на удаление.

| Область | Реализация на бэке | Реализация на фронте | Вывод |
|---|---|---|---|
| `project-service.kanban`, `columns`, `kanban_task`, `kanban_task_column`, `kanban_task_time` | CRUD досок/колонок/задач, порядок задач, тайминги, связи с проектом и подпроектами реализованы в project-service. | Основной board workspace, task modal, drag-and-drop и навигация по доскам используют эти сущности. | Оставить. |
| `project-service.kanban_file`, `kanban_task_files` | Загрузка, выборка, скачивание и удаление файлов реализованы на бэке. | Фронт доски/задачи работает с вложениями и файлами. | Оставить. |
| `project-service.kano_task_*`, `moscow_task_*` без перечисленных выше legacy-полей | Бэк формирует snapshot анализа, статусы, рейтинги и колонки анализа. | Фронт показывает анализ задачи и сценарии split/analysis. | Оставить, но отдельно пересмотреть дублирующие snapshot-поля. |
| `project-service.chat_link`, `global_user_chat_link`, `*_chat_postgres`, `chat_data_mapping` | Project-service хранит связи и PostgreSQL-проекции чатов, chat sync использует mapping. | Фронт работает через API/WS чатов, а не напрямую с projection-таблицами. | Оставить: это инфраструктура связки project-service и chat-service. |
| `chat-service.task_chat`, `kanban_chat`, `project_chat`, `user_chat`, `user_chat_by_member`, `user_profile_by_id` | Cassandra repository создает, читает и обновляет метаданные чатов/профилей. | ChatPanel/hooks используют участников, аватары, последние сообщения и статусы. | Оставить. |
| `chat-service.project_chat_messages`, `kanban_chat_messages`, `task_chat_messages`, `user_chat_messages` | Сообщения, вложения, ответы, пересылки, статус прочтения/доставки и модерация реализованы в chat-service. | Фронт чатов использует сообщения, вложения, replies/forwarded и статусы. | Оставить. |
| `split-service.tasks`, `text_parts`, `merge_results` | API создает задачу split, worker возвращает части, server сохраняет результат, export читает `merge_results`. | Клиентский сценарий split/analysis опрашивает задачу и получает части текста. | Оставить. |

## Где проверять точную информацию

Админ-панель бэкенда дает live-доступ к двум БД:

- `Project Service DB` на странице `/admin/app/databases` открывает Adminer для PostgreSQL `flexikanban_projects`.
- `Chat Service DB (cassandra-web)` на странице `/admin/app/databases` открывает Cassandra keyspace `flexikanban_chat`.
- `/admin/app/docs` индексирует backend-документацию, но split-service там не представлен.

Исходники схем и реализации:

- Project-service PostgreSQL migrations: `C:\Users\AnJJe-Zenbook\Documents\GitHub\FlexiKanbanBackend\project-service-main\migrations`
- Project-service generated DDL: `C:\Users\AnJJe-Zenbook\Documents\GitHub\FlexiKanbanBackend\project-service-main\docs\db.txt`
- Project-service docs: `C:\Users\AnJJe-Zenbook\Documents\GitHub\FlexiKanbanBackend\docs\services\project-service\data.md`
- Chat-service Cassandra schema/runtime: `C:\Users\AnJJe-Zenbook\Documents\GitHub\FlexiKanbanBackend\chat-service\internal\adapters\repository\cassandra\session.go`
- Chat-service docs: `C:\Users\AnJJe-Zenbook\Documents\GitHub\FlexiKanbanBackend\docs\services\chat-service\data.md`
- Split-service schema/runtime: `C:\Users\AnJJe-Zenbook\Documents\GitHub\FlexiKanbanSplitModel\api\db.py`
- Split-service task lifecycle: `C:\Users\AnJJe-Zenbook\Documents\GitHub\FlexiKanbanSplitModel\api\server.py`
- Split-service ML worker/export: `C:\Users\AnJJe-Zenbook\Documents\GitHub\FlexiKanbanSplitModel\ml\worker.py`, `C:\Users\AnJJe-Zenbook\Documents\GitHub\FlexiKanbanSplitModel\ml\export_dataset.py`

## Практический порядок чистки

1. В Adminer/Cassandra-web проверить, есть ли live-данные в таблицах-кандидатах и заполнены ли поля-кандидаты.
2. Для project-service сначала чистить полностью неиспользуемые таблицы: `task_file`, `task_note`, `closure_table`, `task_reminder`, `kanban_task_status`, `kanban_task_rating`.
3. Затем убрать legacy-поля исполнителей: `kanban_task.performings`, `kanban_task.performings_img`, `kano_task.performing`, `kano_task.performing_img`, `moscow_task.performing`, `moscow_task.performing_img`.
4. Отдельным решением пройтись по snapshot-полям анализа и решить, нужен ли исторический снимок задачи на момент анализа.
5. Для split-service решить судьбу `dataset_entries`: либо удалить, либо добавить реальный pipeline записи/использования.
