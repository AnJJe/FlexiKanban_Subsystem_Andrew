# DBML-схемы моей подсистемы

Эти файлы предназначены для визуализации именно как схемы баз данных с полноценными таблицами и полями.

Как использовать:

1. Открыть https://dbdiagram.io.
2. Создать новую диаграмму.
3. Вставить содержимое нужного `.dbml` файла.
4. Экспортировать PNG/SVG/PDF для РПЗ.

Файлы:

- `project-service-my-scope.dbml` - PostgreSQL-схема доски, задач, файлов доски/задачи, анализа и chat-связей `project-service-main`, плюс внешние таблицы первого круга, напрямую связанные с ними.
- `chat-service-cassandra.dbml` - Cassandra keyspace `flexikanban_chat` для чатов и сообщений плюс внешние таблицы первого круга.
- `split-service.dbml` - PostgreSQL-схема split-сервиса. `tasks.user_id` оставлен как UUID из access token без физической FK-связи; Data Flywheel для дообучения берет пары из `tasks` и `merge_results`.

Точные источники:

- Backend admin-panel: `/admin/app/databases` -> `Project Service DB` и `Chat Service DB (cassandra-web)`.
- Project-service DDL: `C:\Users\AnJJe-Zenbook\Documents\GitHub\FlexiKanbanBackend\project-service-main\migrations`.
- Chat-service DDL: `C:\Users\AnJJe-Zenbook\Documents\GitHub\FlexiKanbanBackend\chat-service\internal\adapters\repository\cassandra\session.go`.
- Split-service models: `C:\Users\AnJJe-Zenbook\Documents\GitHub\FlexiKanbanSplitModel\api\db.py`.
- Split-service training CSV loader: `C:\Users\AnJJe-Zenbook\Documents\GitHub\FlexiKanbanSplitModel\ml\data.py`.
- Split-service DB export for fine-tune: `C:\Users\AnJJe-Zenbook\Documents\GitHub\FlexiKanbanSplitModel\ml\export_dataset.py`.
- User-service user table: `C:\Users\AnJJe-Zenbook\Documents\GitHub\FlexiKanbanBackend\user-service\src\main\resources\schema.sql`.

Граница схемы: рисуем мои таблицы и таблицы с прямой связью к ним. Транзитивные соседние таблицы, например приглашения через `project`, не добавляются.
