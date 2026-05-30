"""
FlexiKanban — Load test with Locust.

Simulates heavy traffic on POST /api/v1/tasks to prove the API Gateway
doesn't block and Kafka queues the requests effectively.

Usage
-----
    locust -f tests/load_test.py --host http://localhost:8000

Then open http://localhost:8089 in a browser to configure users & spawn rate.
"""

from __future__ import annotations

import random

from locust import HttpUser, between, task

# ── Sample compound tasks for realistic payloads ─────────────────

SAMPLE_TASKS_EN = [
    "Design the database schema and write migration scripts",
    "Implement user authentication and add role-based access control",
    "Set up CI/CD pipeline and configure automated testing",
    "Refactor the payment module and add Stripe integration",
    "Create REST API endpoints and write OpenAPI documentation",
    "Optimize database queries and add caching layer",
    "Implement WebSocket notifications and email alerts",
    "Write unit tests for the service layer and integration tests for the API",
    "Deploy to staging environment and run smoke tests",
    "Add logging infrastructure and set up monitoring dashboards",
]

SAMPLE_TASKS_RU = [
    "Спроектировать схему базы данных и написать миграции",
    "Реализовать аутентификацию пользователей и добавить контроль доступа по ролям",
    "Настроить CI/CD пайплайн и сконфигурировать автоматическое тестирование",
    "Рефакторинг модуля оплаты и интеграция со Stripe",
    "Создать REST API эндпоинты и написать документацию OpenAPI",
    "Оптимизировать запросы к базе данных и добавить кэширование",
    "Реализовать WebSocket уведомления и email оповещения",
    "Написать юнит-тесты для сервисного слоя и интеграционные тесты для API",
    "Развернуть на staging окружении и провести smoke тесты",
    "Добавить инфраструктуру логирования и настроить мониторинг",
]

ALL_TASKS = SAMPLE_TASKS_EN + SAMPLE_TASKS_RU


class FlexiKanbanUser(HttpUser):
    """
    Simulated user that submits compound tasks for splitting.

    - Wait time between requests: 0.5–2 seconds (simulates think-time).
    - Each request picks a random compound task (EN or RU).
    """

    wait_time = between(0.5, 2)

    @task(3)
    def create_task(self):
        """POST a compound task. Expected: 202 Accepted."""
        text = random.choice(ALL_TASKS)
        with self.client.post(
            "/api/v1/tasks",
            json={"text": text},
            catch_response=True,
        ) as response:
            if response.status_code == 202:
                response.success()
            else:
                response.failure(f"Expected 202, got {response.status_code}")

    @task(1)
    def health_check(self):
        """GET /health — lightweight check to add variety to the load."""
        self.client.get("/health")
