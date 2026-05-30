#!/usr/bin/env python3
"""Generate chat-service test summary for GitHub Actions."""

from __future__ import annotations

import argparse

from go_test_summary import ReportConfig, humanize_identifier, run_report


def parse_args() -> argparse.Namespace:
    parser = argparse.ArgumentParser()
    parser.add_argument("--json-report", required=True, help="Path to go test -json output")
    parser.add_argument("--stderr-report", default="", help="Path to go test stderr output")
    parser.add_argument("--go-test-exit-code", required=True, type=int, help="Exit code returned by go test")
    return parser.parse_args()


def classify_category(package: str, test_name: str) -> str:
    value = f"{package} {test_name}".lower()
    if "adapters/http" in value:
        if "safe" in value or "moderation" in value:
            return "http safe mode / moderation"
        if "avatar" in value or "attachment" in value:
            return "http files and avatars"
        if "auth" in value or "origin" in value or "token" in value:
            return "http authorization"
        if "ws" in value or "websocket" in value:
            return "http websocket"
        return "http handlers"
    if "adapters/grpc" in value:
        return "grpc handlers"
    if "adapters/repository" in value:
        return "cassandra repositories"
    if "adapters/websocket" in value:
        return "websocket hub"
    if "adapters/metrics" in value:
        return "metrics"
    if "projectservice" in value:
        return "project-service integration"
    if "usersync" in value:
        return "user synchronization"
    if "infra/config" in value:
        return "configuration"
    if "/domain" in value:
        return "domain validation"
    if "/app" in value:
        return "chat use-cases"
    return "other"


def describe_test(package: str, test_name: str) -> str:
    description = humanize_identifier(test_name)
    if "adapters/http" in package:
        return f"проверка HTTP-обработчика чатов: {description}"
    if "adapters/grpc" in package:
        return f"проверка gRPC-обработчика чатов: {description}"
    if "adapters/repository" in package:
        return f"проверка Cassandra-репозитория: {description}"
    if "adapters/websocket" in package:
        return f"проверка websocket-хаба: {description}"
    if "usersync" in package:
        return f"проверка синхронизации пользователей: {description}"
    if "infra/config" in package:
        return f"проверка конфигурации сервиса: {description}"
    if "domain" in package:
        return f"проверка доменной модели чата: {description}"
    return f"проверка логики chat-service: {description}"


def main() -> int:
    args = parse_args()
    return run_report(
        config=ReportConfig(
            title="Chat-Service Test Report",
            service_label="Chat-service",
            classify_category=classify_category,
            describe_test=describe_test,
        ),
        json_report=args.json_report,
        stderr_report=args.stderr_report,
        go_test_exit_code=args.go_test_exit_code,
    )


if __name__ == "__main__":
    raise SystemExit(main())
