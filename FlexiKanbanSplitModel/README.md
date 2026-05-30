# FlexiKanban Split Model

**Интеллектуальная декомпозиция составных задач Kanban-доски на атомарные подзадачи с помощью fine-tuned T5 моделей.**

![Python](https://img.shields.io/badge/Python-3.11+-3776AB?logo=python&logoColor=white)
![FastAPI](https://img.shields.io/badge/FastAPI-0.110+-009688?logo=fastapi&logoColor=white)
![PyTorch](https://img.shields.io/badge/PyTorch-2.2+-EE4C2C?logo=pytorch&logoColor=white)
![Kafka](https://img.shields.io/badge/Apache_Kafka-231F20?logo=apachekafka&logoColor=white)
![PostgreSQL](https://img.shields.io/badge/PostgreSQL-16-4169E1?logo=postgresql&logoColor=white)
![Docker](https://img.shields.io/badge/Docker-Compose-2496ED?logo=docker&logoColor=white)

---

## 📑 Оглавление

- [📖 О проекте](#-о-проекте)
- [🏗 Архитектура и Технологический стек](#-архитектура-и-технологический-стек)
- [⚙️ Системные требования](#️-системные-требования)
- [🚀 Быстрый старт](#-быстрый-старт)
- [💻 Использование](#-использование)
- [🛠 Разработка и Тестирование](#-разработка-и-тестирование)
- [🗄 База данных](#-база-данных)
- [📂 Структура проекта](#-структура-проекта)
- [🔄 Data Flywheel — дообучение на продакшн-данных](#-data-flywheel--дообучение-на-продакшн-данных)

---

## 📖 О проекте

FlexiKanban Split Model решает типичную проблему при управлении проектами: пользователи формулируют задачи слишком широко, объединяя несколько действий в одну карточку. Система автоматически разбивает составную задачу на набор конкретных, атомарных подзадач с помощью дообученных моделей Text-to-Text Transfer Transformer (T5).

### Ключевые возможности

- **Двуязычная поддержка** — отдельные fine-tuned модели для английского (`flan-t5-base`) и русского (`ruT5-base`) языков с автоматическим определением языка через `langdetect`.
- **Асинхронная event-driven архитектура** — FastAPI API Gateway + Kafka для неблокирующей обработки: клиент получает ответ мгновенно (202 Accepted), результат приходит через WebSocket или polling.
- **Dynamic Batching** — ML-воркер накапливает запросы в пакеты (до 8 задач / 100 мс) для максимальной утилизации GPU/CPU при inference.
- **INT8 квантизация** — динамическая квантизация `nn.Linear` слоёв снижает потребление памяти в ~4× для CPU-деплоя на edge-устройствах.
- **Аутентификация и изоляция по пользователю** — `POST /api/v1/tasks`, `GET /api/v1/tasks/{task_id}` и `WS /ws/{task_id}` принимают только валидный пользовательский access token и возвращают данные только владельцу задачи.
- **Structured Logging** — loguru с цветным выводом в консоль и ротируемыми файловыми логами (`logs/app.log`).
- **Observability** — Prometheus-метрики для API (auto-instrumentation) и воркера (latency inference, batch size) + Grafana дашборды.
- **Полная контейнеризация** — Docker Compose с 7 сервисами: PostgreSQL, Zookeeper, Kafka, API, Worker, Prometheus, Grafana.
- **Тестирование** — интеграционные тесты на Testcontainers (реальные Postgres + Kafka), unit-тесты ML-логики, нагрузочное тестирование Locust.

---

## 🏗 Архитектура и Технологический стек

```
┌──────────┐   POST /api/v1/tasks   ┌──────────┐   Kafka request   ┌────────────┐
│  Client  │ ─────────────────────▶ │ FastAPI  │ ────────────────▶ │ ML Worker  │
│ (Browser │ ◀───── WebSocket ───── │   API    │ ◀──── Kafka ───── │ (T5 Model) │
│  / curl) │                        │ Gateway  │   result topic    │  Batcher   │
└──────────┘                        └────┬─────┘                   └────────────┘
                                         │
                                    ┌────▼─────┐
                                    │PostgreSQL│
                                    │  (tasks, │
                                    │  parts)  │
                                    └──────────┘
```

### Технологический стек

| Слой               | Технология                                      |
| ------------------ | ----------------------------------------------- |
| **API**            | FastAPI, Uvicorn, Pydantic v2, WebSocket         |
| **База данных**    | PostgreSQL 16, SQLAlchemy 2.0 (async), AsyncPG   |
| **Очередь**        | Apache Kafka (AIOKafka)                          |
| **ML-модели**      | PyTorch 2.2+, Hugging Face Transformers, T5      |
| **Тренировка**     | Custom PyTorch loop, AdamW, cosine LR, gradient accumulation, AMP, early stopping, TensorBoard |
| **Inference**      | INT8 dynamic quantization, beam search           |
| **Логирование**    | Loguru (console + file rotation)                 |
| **Метрики**        | Prometheus, prometheus-fastapi-instrumentator     |
| **Визуализация**   | Grafana                                          |
| **Контейнеризация**| Docker multi-stage, Docker Compose               |
| **Тестирование**   | pytest, pytest-asyncio, Testcontainers, Locust   |
| **Конфигурация**   | Pydantic Settings, `.env`                        |

---

## ⚙️ Системные требования

| ПО         | Версия  |
| ---------- | ------- |
| Python     | 3.11+   |
| Docker     | 24+     |
| Docker Compose | 2.20+ |
| PostgreSQL | 16+ (или через Docker) |
| Git        | 2.30+   |

> **Для локального запуска без Docker** также потребуются работающие экземпляры PostgreSQL и Apache Kafka.

---

## 🚀 Быстрый старт

### 1. Клонирование репозитория

```bash
git clone https://github.com/your-username/FlexiKanbanSplitModel.git
cd FlexiKanbanSplitModel
```

### 2. Настройка окружения

Скопируйте пример конфигурации и отредактируйте при необходимости:

```bash
cp .env.example .env
```

Ключевые переменные окружения:

| Переменная                 | По умолчанию         | Описание                             |
| -------------------------- | -------------------- | ------------------------------------ |
| `POSTGRES_USER`            | `flexikanban`        | Пользователь PostgreSQL              |
| `POSTGRES_PASSWORD`        | `flexikanban`        | Пароль PostgreSQL                    |
| `POSTGRES_HOST`            | `localhost`          | Хост базы данных                     |
| `POSTGRES_PORT`            | `5432`               | Порт базы данных                     |
| `POSTGRES_DB`              | `flexikanban`        | Имя базы данных                      |
| `KAFKA_BOOTSTRAP_SERVERS`  | `localhost:9092`     | Адрес брокера Kafka                  |
| `API_CORS_ALLOWED_ORIGINS` / `API_CORS_ALLOW_ORIGIN_REGEX` | *(пусто)* | Разрешённые origins для браузерных запросов, если frontend и split-сервис живут на разных доменах |
| `AUTH_ENABLED`             | `true`               | Включает обязательную проверку access token для task-endpoints |
| `AUTH_TOKEN_VALIDATION_MODE` | `jwks`             | Режим проверки токена: `jwks`, `introspection`, `hybrid` |
| `AUTH_JWT_*`               | *(см. `.env.example`)* | Параметры локальной проверки JWT: `issuer`, `audience`, `jwks_url`, optional public key |
| `AUTH_INTROSPECTION_*`     | *(см. `.env.example`)* | Параметры проверки через `/oauth2/introspect` и trusted client |
| `USE_QUANTIZATION`         | `true`               | INT8 квантизация для CPU             |
| `BATCH_WAIT_MS`            | `100`                | Окно ожидания батча (мс)             |
| `BATCH_MAX_SIZE`           | `8`                  | Максимальный размер батча            |
| `NUM_EPOCHS`               | `10`                   | Количество эпох тренировки           |
| `GRADIENT_ACCUMULATION_STEPS` | `2`               | Шагов накопления градиента (эфф. batch = BS × steps) |
| `EARLY_STOPPING_PATIENCE`  | `3`                    | Эпох без улучшения до остановки      |
| `GEN_EN_*` / `GEN_RU_*`   | *(см. `.env.example`)* | Параметры декодирования для каждого языка отдельно |

#### Настройка аутентификации split-сервиса

Split-сервис принимает **тот же пользовательский access token**, который frontend получает при логине в основной backend. Отдельный логин в split-сервисе не нужен: frontend просто прокидывает текущий `Authorization: Bearer <access_token>` в запросы `POST /api/v1/tasks` и `GET /api/v1/tasks/{task_id}`. Для браузерного WebSocket предусмотрен query-параметр `access_token`, потому что браузерный `WebSocket` API не позволяет удобно выставлять кастомный `Authorization` header.

Поддерживаются три режима проверки токена:

- `jwks` — сервис валидирует JWT локально по `AUTH_JWT_ISSUER`, `AUTH_JWT_AUDIENCE` и `AUTH_JWT_JWKS_URL`. Это текущий и рекомендуемый режим для локального запуска на ноутбуке.
- `introspection` — сервис на каждый новый токен обращается к `AUTH_INTROSPECTION_URL` и проверяет его активность через trusted client (`AUTH_INTROSPECTION_CLIENT_ID` / `AUTH_INTROSPECTION_CLIENT_SECRET`).
- `hybrid` — сначала проверяется JWT локально, затем сервис пытается подтвердить “живость” токена через introspection. Если introspection временно недоступен, сервис не ломается и остаётся на результате `jwks`.

Рекомендуемые настройки по сценариям:

- **Текущий локальный запуск на ноутбуке**: оставьте `AUTH_ENABLED=true` и `AUTH_TOKEN_VALIDATION_MODE=jwks`. Дополнительно ничего менять не нужно, если `AUTH_JWT_ISSUER`, `AUTH_JWT_AUDIENCE` и `AUTH_JWT_JWKS_URL` уже указывают на ваш user-service.
- **Split-сервис на отдельном сервере**: используйте `AUTH_TOKEN_VALIDATION_MODE=hybrid`. В этом режиме сервис остаётся быстрым за счёт локальной проверки JWT, но умеет дополнительно подтверждать, что токен ещё активен.
- **Локальная отладка без backend auth**: можно временно выставить `AUTH_ENABLED=false`. Тогда сервис создаёт детерминированную dev-identity и принимает `X-User-Id` для HTTP либо `user_id` для WebSocket. Этот режим нужен только для изолированной разработки и не должен использоваться в shared-окружениях.

Что нужно передать split-сервису для `jwks`/`hybrid`:

- `AUTH_JWT_ISSUER`
- `AUTH_JWT_AUDIENCE`
- `AUTH_JWT_JWKS_URL`

Что дополнительно нужно только для `introspection`/`hybrid`:

- `AUTH_INTROSPECTION_URL`
- `AUTH_INTROSPECTION_CLIENT_ID`
- `AUTH_INTROSPECTION_CLIENT_SECRET`
- `AUTH_INTROSPECTION_AUTH_METHOD` (`client_secret_basic` или `client_secret_post`)

Что **не нужно** и не должно попадать в split-сервис:

- `USER_INTERNAL_API_TOKEN`
- `PROJECT_AUTH_INTERNAL_TOKEN`
- приватные ключи user-service
- trusted client secret на frontend

#### CORS и раздельные домены

Если frontend ходит в split-сервис через локальный proxy dev-сервера, `API_CORS_ALLOWED_ORIGINS` можно оставить пустым. Если frontend и split-сервис работают на разных origin напрямую, укажите разрешённые origin'ы через CSV или JSON-массив, например:

```env
API_CORS_ALLOWED_ORIGINS=http://localhost:5173,https://board.example.com
# или
API_CORS_ALLOWED_ORIGINS=["http://localhost:5173","https://board.example.com"]
```

Для более гибкой серверной конфигурации можно использовать `API_CORS_ALLOW_ORIGIN_REGEX`, например для набора поддоменов.

### 3. Запуск через Docker Compose (рекомендуется)

```bash
docker compose up --build -d
```

Это поднимет все 7 сервисов:

| Сервис      | URL                          |
| ----------- | ---------------------------- |
| **API**     | http://localhost:8000        |
| **Swagger** | http://localhost:8000/docs   |
| **Metrics** | http://localhost:8000/metrics |
| **Worker Metrics** | http://localhost:9090 |
| **Prometheus** | http://localhost:9091     |
| **Grafana** | http://localhost:3000 (admin/admin) |

### 4. Локальный запуск (без Docker)

```bash
# Создание виртуального окружения
python -m venv .venv
source .venv/bin/activate   # Linux/macOS
# .venv\Scripts\activate    # Windows

# Установка зависимостей
pip install -r requirements.txt

# Тренировка моделей (если нет готовых чекпоинтов)
python -m ml.train --lang en
python -m ml.train --lang ru

# Запуск API (в отдельном терминале)
python -m api.server

# Запуск ML Worker (в отдельном терминале)
python -m ml.worker
```

---

## 💻 Использование

Все task-endpoints ниже требуют пользовательский access token. Удобно заранее сохранить его в переменную окружения:

```bash
export ACCESS_TOKEN=eyJ...
```

### Отправка задачи на декомпозицию

```bash
curl -X POST http://localhost:8000/api/v1/tasks \
  -H "Authorization: Bearer $ACCESS_TOKEN" \
  -H "Content-Type: application/json" \
  -d '{"text": "Design the database schema and write migration scripts"}'
```

**Ответ (202 Accepted):**

```json
{
  "task_id": "a1b2c3d4-e5f6-7890-abcd-ef1234567890",
  "status": "PENDING"
}
```

### Получение результата (polling)

```bash
curl http://localhost:8000/api/v1/tasks/a1b2c3d4-e5f6-7890-abcd-ef1234567890 \
  -H "Authorization: Bearer $ACCESS_TOKEN"
```

**Ответ:**

```json
{
  "task_id": "a1b2c3d4-e5f6-7890-abcd-ef1234567890",
  "status": "DONE",
  "original_text": "Design the database schema and write migration scripts",
  "language": "en",
  "parts": [
    "Design the database schema",
    "Write migration scripts"
  ]
}
```

### Получение результата (WebSocket, real-time)

```javascript
const accessToken = "eyJ...";
const ws = new WebSocket(
  `ws://localhost:8000/ws/a1b2c3d4-e5f6-7890-abcd-ef1234567890?access_token=${encodeURIComponent(accessToken)}`
);
ws.onmessage = (event) => {
  const result = JSON.parse(event.data);
  console.log(result.parts); // ["Design the database schema", "Write migration scripts"]
};
```

Для небраузерных клиентов WebSocket также можно передавать токен через `Authorization: Bearer ...`.

### Пример с русским текстом

```bash
curl -X POST http://localhost:8000/api/v1/tasks \
  -H "Authorization: Bearer $ACCESS_TOKEN" \
  -H "Content-Type: application/json" \
  -d '{"text": "Спроектировать схему базы данных и написать миграции"}'
```

### Health Check

```bash
curl http://localhost:8000/health
# → {"status": "ok"}
```

---

## 🛠 Разработка и Тестирование

### Запуск юнит-тестов и интеграционных тестов

```bash
# Все тесты
pytest tests/ -v

# Только юнит-тесты аутентификации и CORS-логики
pytest tests/test_auth.py -v

# Только юнит-тесты ML-логики (без контейнеров)
pytest tests/test_ml.py -v

# Только интеграционные тесты (требуется Docker)
pytest tests/test_integration.py -v
```

> **Примечание:** интеграционные тесты автоматически поднимают PostgreSQL и Kafka через Testcontainers. Убедитесь, что Docker-демон запущен.

### Нагрузочное тестирование

```bash
# Запуск Locust (API должен быть запущен)
locust -f tests/load_test.py --host http://localhost:8000
```

Откройте http://localhost:8089 в браузере для настройки числа пользователей и скорости.

### Тренировка моделей

```bash
# Английская модель (flan-t5-base)
python -m ml.train --lang en

# Русская модель (ruT5-base)
python -m ml.train --lang ru
```

Лучший чекпоинт сохраняется автоматически в `models/flan-t5-base` / `models/ruT5-base`.

Особенности тренировочного цикла:
- **Gradient accumulation** — эффективный батч = `train_batch_size × gradient_accumulation_steps` (по умолчанию 16 × 2 = 32) без увеличения потребления памяти.
- **Mixed precision (AMP)** — автоматический `float16` autocast + `GradScaler` на GPU для ускорения ~1.5–2×. На CPU отключается автоматически.
- **Early stopping** — тренировка прекращается после `EARLY_STOPPING_PATIENCE` эпох (по умолчанию 3) без улучшения `val_loss`.
- **TensorBoard** — логи `Loss/train`, `Loss/val`, `LR` сохраняются в `models/<model>/runs/`. Каждый запуск тренировки создаёт поддиректорию с таймстампом, поэтому прошлые эксперименты сохраняются и их можно сравнивать на одном графике. Если `tensorboard` не установлен, тренировка работает без него — логирование пропускается автоматически. Для просмотра:

```bash
tensorboard --logdir models/flan-t5-base/runs
# → откройте http://localhost:6006
```

### Подбор параметров генерации (Decoding Tuning)

Скрипт `ml/tune_generation.py` прогоняет набор тестовых задач через модель с различными комбинациями параметров декодирования (`num_beams`, `temperature`, `top_p`, `repetition_penalty` и др.) и выводит результаты для сравнения. Это помогает подобрать оптимальные параметры для `inference.py` без ручного перебора.

```bash
# Тест английской модели на встроенных примерах
python -m ml.tune_generation --lang en

# Тест русской модели
python -m ml.tune_generation --lang ru

# Ручной ввод задач (вместо встроенных примеров)
python -m ml.tune_generation --lang en --interactive

# Сохранить результаты в CSV для анализа
python -m ml.tune_generation --lang en --output results_en.csv

# Ограничить число комбинаций для быстрого прогона
python -m ml.tune_generation --lang ru --max-combos 10
```

Скрипт тестирует следующие параметры:

| Параметр | Варианты | Описание |
|----------|----------|----------|
| `num_beams` | 1, 4, 6 | Ширина beam search |
| `do_sample` | False, True | Стохастическое сэмплирование |
| `temperature` | 0.2, 0.4, 0.7, 1.0 | Контроль «креативности» |
| `top_p` | 0.8, 0.9, 0.95 | Nucleus sampling |
| `top_k` | 0, 30, 50 | Top-K фильтрация |
| `repetition_penalty` | 1.0, 1.05, 1.1 | Штраф за повторения |
| `length_penalty` | 0.8, 1.0, 1.2 | Штраф/бонус за длину |
| `no_repeat_ngram_size` | 0, 2, 3 | Запрет повторения n-грамм |

В конце выводится сводная таблица со средним числом подзадач, количеством дублей и временем инференса для каждой комбинации.

---

## 🔄 Data Flywheel — дообучение на продакшн-данных

Система поддерживает итеративное улучшение моделей на основе реальных данных из продакшна (Human-in-the-Loop Fine-tuning).

### Цикл Data Flywheel

```
Deploy → Collect (production) → Export → Review (admin) → Fine-tune → Deploy
```

### Шаг 1. Экспорт результатов из БД в CSV

Экспорт всех завершённых задач (status = DONE) в CSV-файлы, разделённые по языкам:

```bash
python -m ml.export_dataset --output-dir ./exported
```

Результат — два файла в формате, совместимом с обучающими датасетами:

```
exported/
├── exported_dataset_en.csv   # input_text,target_text
└── exported_dataset_ru.csv   # input_text,target_text
```

### Шаг 2. Ручная проверка (HITL)

Перед дообучением администратор **обязательно** просматривает экспортированные CSV и удаляет некачественные предсказания. Это предотвращает **model collapse** — деградацию модели при обучении на собственных ошибках.

### Шаг 3. Дообучение моделей

```bash
# Дообучение английской модели на проверенных данных
python -m ml.train --lang en --finetune --dataset ./exported/exported_dataset_en.csv

# Дообучение русской модели на проверенных данных
python -m ml.train --lang ru --finetune --dataset ./exported/exported_dataset_ru.csv
```

Ключевые отличия режима `--finetune` от обычного обучения:
- Загружается **существующий чекпоинт** из `models/`, а не базовая модель с HuggingFace
- Learning rate **снижен в 10×** для аккуратной адаптации без катастрофического забывания
- **Early stopping** и **gradient accumulation** работают так же, как при первичном обучении

---

## 🗄 База данных

Проект использует **PostgreSQL 16** с асинхронным драйвером **AsyncPG** и ORM **SQLAlchemy 2.0** (async). Схема создаётся автоматически при запуске API через `init_db()` — миграции (Alembic) пока не подключены.

### Схема таблиц

```
tasks                        text_parts                  merge_results
┌──────────────────────┐     ┌────────────────────┐      ┌────────────────────┐
│ id (UUID, PK)        │◄──┐ │ id (INT, PK)       │      │ id (INT, PK)       │
│ user_id (UUID, IDX)   │   ├─│ task_id (UUID, FK)  │   ┌──│ task_id (UUID, FK) │
│ original_text (TEXT)  │   │ │ part_index (INT)    │   │  │ merged_text (TEXT)  │
│ language (VARCHAR 5)  │   │ │ text (TEXT)         │   │  │ language (VARCHAR 5)│
│ status (ENUM)         │   │ └────────────────────┘   │  │ created_at (TIMESTAMPTZ)│
│ created_at (TIMESTAMPTZ)│ │                          │  └────────────────────┘
│ updated_at (TIMESTAMPTZ)│ └──────────────────────────┘
└──────────────────────┘
                             dataset_entries
                             ┌─────────────────────┐
                             │ id (INT, PK)         │
                             │ input_text (TEXT)     │
                             │ target_text (TEXT)    │
                             │ language (VARCHAR 5)  │
                             │ created_at (TIMESTAMPTZ)│
                             └─────────────────────┘
```

| Таблица | Описание |
|---------|----------|
| **tasks** | Входящие составные задачи от пользователей. Каждая запись привязана к `user_id`. Статус: `PENDING` → `PROCESSING` → `DONE` / `ERROR`. |
| **text_parts** | Атомарные подзадачи — результат декомпозиции. Связь с `tasks` через `task_id` (1:N, CASCADE DELETE). Поле `part_index` сохраняет порядок. |
| **merge_results** | Агрегированный результат модели — все подзадачи, соединённые через `<sep>`. Связь с `tasks` 1:1 (UNIQUE constraint на `task_id`). |
| **dataset_entries** | Обучающие пары `input_text → target_text`, используемые при Data Flywheel (экспорт из продакшн-данных). Не связаны с `tasks`. |

### Подключение к БД

**Через Docker (рекомендуется):**

```bash
# Зайти в psql внутри контейнера
docker compose exec postgres psql -U flexikanban -d flexikanban

# Или подключиться к проброшенному порту с хоста
psql -h localhost -p ${POSTGRES_PORT:-5432} -U flexikanban -d flexikanban
```

**Параметры подключения (по умолчанию):**

| Параметр | Значение |
|----------|----------|
| Host     | `localhost` |
| Port     | `${POSTGRES_PORT:-5432}` |
| User     | `flexikanban` |
| Password | `flexikanban` |
| Database | `flexikanban` |
| Connection string | `postgresql://flexikanban:flexikanban@localhost:${POSTGRES_PORT:-5432}/flexikanban` |

### Полезные SQL-запросы

```sql
-- Список всех таблиц
\dt

-- Структура конкретной таблицы
\d tasks
\d text_parts
\d merge_results
\d dataset_entries

-- Все задачи с их статусами
SELECT id, user_id, status, language, original_text, created_at
FROM tasks ORDER BY created_at DESC;

-- Последние 10 завершённых задач конкретного пользователя
SELECT t.id, t.user_id, t.original_text, t.language, m.merged_text, t.created_at
FROM tasks t
JOIN merge_results m ON m.task_id = t.id
WHERE t.status = 'DONE'
  AND t.user_id = '<user-uuid>'
ORDER BY t.created_at DESC
LIMIT 10;

-- Подзадачи конкретной задачи (подставьте UUID)
SELECT part_index, text
FROM text_parts
WHERE task_id = '<task-uuid>'
ORDER BY part_index;

-- Статистика по статусам
SELECT status, COUNT(*) FROM tasks GROUP BY status;

-- Статистика по языкам
SELECT language, COUNT(*) FROM tasks WHERE status = 'DONE' GROUP BY language;

-- Среднее количество подзадач на задачу
SELECT AVG(cnt) AS avg_parts
FROM (SELECT task_id, COUNT(*) AS cnt FROM text_parts GROUP BY task_id) sub;

-- Задачи с ошибками
SELECT id, original_text, updated_at
FROM tasks WHERE status = 'ERROR'
ORDER BY updated_at DESC;
```

### Важные особенности реализации

- **Автосоздание схемы**: при старте API вызывается `init_db()` → `Base.metadata.create_all()`. Безопасно для повторного запуска (CREATE IF NOT EXISTS).
- **Совместимость со старой БД**: при старте API также выполняется `ALTER TABLE tasks ADD COLUMN IF NOT EXISTS user_id UUID` и создаётся индекс `ix_tasks_user_id`, поэтому локальную dev-базу не нужно пересоздавать вручную после включения auth.
- **Каскадное удаление**: удаление записи из `tasks` автоматически удаляет связанные `text_parts` и `merge_results` (ON DELETE CASCADE).
- **Async-only**: вся работа с БД — через `async_session` (AsyncPG). Синхронный доступ не предусмотрен.
- **Connection pool**: пул из 10 соединений + 20 overflow (`pool_size=10, max_overflow=20`).
- **Изоляция по пользователю**: API сохраняет `user_id` из access token и разрешает polling/WebSocket только владельцу конкретной split-задачи.
- **Хранение данных в Docker**: volume `pgdata` сохраняет данные между перезапусками `docker compose`. Для полного сброса: `docker compose down -v`.

---

## 📂 Структура проекта

```
FlexiKanbanSplitModel/
├── api/                        # API-слой (FastAPI)
│   ├── __init__.py
│   ├── auth.py                 # JWT / introspection auth, dev-identity, WebSocket auth
│   ├── db.py                   # SQLAlchemy ORM-модели, сессии
│   ├── kafka_client.py         # Kafka producer / consumer обёртки
│   └── server.py               # FastAPI app, эндпоинты, WebSocket, CORS
├── ml/                         # ML-слой (PyTorch T5)
│   ├── __init__.py
│   ├── data.py                 # Dataset, DataLoader, токенизация
│   ├── export_dataset.py       # Data Flywheel: экспорт из БД в CSV
│   ├── inference.py            # SplitPredictor, квантизация, batch predict
│   ├── train.py                # Custom training loop, LR schedule, fine-tuning
│   ├── tune_generation.py      # Подбор параметров декодирования (grid search)
│   └── worker.py               # Kafka consumer, dynamic batching, метрики
├── tests/                      # Тестовый модуль
│   ├── conftest.py             # Общие pytest-фикстуры
│   ├── test_auth.py            # Юнит-тесты auth-режимов и CORS-конфигурации
│   ├── test_integration.py     # Интеграционные тесты (Testcontainers)
│   ├── test_ml.py              # Юнит-тесты ML-логики
│   └── load_test.py            # Нагрузочные тесты (Locust)
├── config.py                   # Pydantic Settings + loguru setup
├── requirements.txt            # Python-зависимости
├── Dockerfile                  # Multi-stage build (api / worker)
├── docker-compose.yml          # 7 сервисов оркестрации
├── prometheus.yml              # Scrape-конфигурация Prometheus
├── .env.example                # Шаблон переменных окружения
├── .dockerignore               # Исключения для Docker-контекста
├── kanban_dataset_en.csv       # Датасет для тренировки (EN)
└── kanban_dataset_ru.csv       # Датасет для тренировки (RU)
```

---

