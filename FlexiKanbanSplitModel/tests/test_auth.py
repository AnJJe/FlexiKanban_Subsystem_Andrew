"""
Unit tests for split-service authentication helpers.
"""

from __future__ import annotations

import uuid

import pytest

from api.auth import (
    AccessIdentity,
    AccessTokenVerifier,
    IntrospectionServiceError,
    TokenIntrospector,
    UnauthorizedError,
)
from config import Settings


class DummyResponse:
    """Minimal async HTTP response stub for introspection tests."""

    def __init__(self, payload: dict, status_code: int = 200) -> None:
        self._payload = payload
        self.status_code = status_code

    @property
    def is_success(self) -> bool:
        return 200 <= self.status_code < 300

    def json(self) -> dict:
        return self._payload


def build_identity() -> AccessIdentity:
    """Return a stable identity object for verifier tests."""
    return AccessIdentity(
        user_id=uuid.UUID("11111111-1111-1111-1111-111111111111"),
        safe_mode=False,
        roles=("ROLE_USER",),
        subject="user@example.com",
    )


@pytest.mark.asyncio
async def test_introspector_uses_client_secret_basic(monkeypatch: pytest.MonkeyPatch) -> None:
    """Introspection with client_secret_basic should send Basic auth."""
    captured: dict = {}

    class DummyAsyncClient:
        def __init__(self, *args, **kwargs) -> None:
            captured["timeout"] = kwargs.get("timeout")

        async def __aenter__(self) -> DummyAsyncClient:
            return self

        async def __aexit__(self, exc_type, exc, tb) -> bool:
            return False

        async def post(self, url: str, **kwargs) -> DummyResponse:
            captured["url"] = url
            captured.update(kwargs)
            return DummyResponse(
                {
                    "active": True,
                    "sub": "user@example.com",
                    "iss": "http://issuer",
                    "aud": "flexikanban-services",
                    "user_id": "11111111-1111-1111-1111-111111111111",
                    "safe_mode": False,
                    "roles": ["ROLE_USER"],
                }
            )

    monkeypatch.setattr("api.auth.httpx.AsyncClient", DummyAsyncClient)

    introspector = TokenIntrospector(
        issuer="http://issuer",
        audience="flexikanban-services",
        introspection_url="http://issuer/oauth2/introspect",
        client_id="svc_test",
        client_secret="sso_secret",
        auth_method="client_secret_basic",
        cache_ttl_seconds=0,
        http_timeout_seconds=1,
    )

    identity = await introspector.introspect_access_token("token-value")

    assert identity.user_id == uuid.UUID("11111111-1111-1111-1111-111111111111")
    assert captured["url"] == "http://issuer/oauth2/introspect"
    assert captured["data"] == {"token": "token-value"}
    assert captured["auth"] == ("svc_test", "sso_secret")


@pytest.mark.asyncio
async def test_introspector_uses_client_secret_post(monkeypatch: pytest.MonkeyPatch) -> None:
    """Introspection with client_secret_post should send credentials in body."""
    captured: dict = {}

    class DummyAsyncClient:
        def __init__(self, *args, **kwargs) -> None:
            pass

        async def __aenter__(self) -> DummyAsyncClient:
            return self

        async def __aexit__(self, exc_type, exc, tb) -> bool:
            return False

        async def post(self, url: str, **kwargs) -> DummyResponse:
            captured["url"] = url
            captured.update(kwargs)
            return DummyResponse(
                {
                    "active": True,
                    "sub": "user@example.com",
                    "iss": "http://issuer",
                    "aud": ["flexikanban-services"],
                    "user_id": "11111111-1111-1111-1111-111111111111",
                    "safe_mode": True,
                    "roles": ["ROLE_USER"],
                }
            )

    monkeypatch.setattr("api.auth.httpx.AsyncClient", DummyAsyncClient)

    introspector = TokenIntrospector(
        issuer="http://issuer",
        audience="flexikanban-services",
        introspection_url="http://issuer/oauth2/introspect",
        client_id="svc_test",
        client_secret="sso_secret",
        auth_method="client_secret_post",
        cache_ttl_seconds=0,
        http_timeout_seconds=1,
    )

    identity = await introspector.introspect_access_token("token-value")

    assert identity.safe_mode is True
    assert captured["url"] == "http://issuer/oauth2/introspect"
    assert captured["data"] == {
        "token": "token-value",
        "client_id": "svc_test",
        "client_secret": "sso_secret",
    }
    assert "auth" not in captured


@pytest.mark.asyncio
async def test_hybrid_verifier_falls_back_to_jwks() -> None:
    """Hybrid mode should keep service available during introspection outage."""
    expected_identity = build_identity()

    class StubJWTVerifier:
        async def verify_access_token(self, raw_token: str) -> AccessIdentity:
            return expected_identity

    class StubIntrospector:
        async def introspect_access_token(self, raw_token: str) -> AccessIdentity:
            raise IntrospectionServiceError("user-service unavailable")

    verifier = AccessTokenVerifier(
        mode="hybrid",
        jwt_verifier=StubJWTVerifier(),
        introspector=StubIntrospector(),
    )

    resolved = await verifier.verify_access_token("token-value")
    assert resolved == expected_identity


@pytest.mark.asyncio
async def test_hybrid_verifier_rejects_inactive_token() -> None:
    """Hybrid mode must still reject token when introspection says it is inactive."""
    class StubJWTVerifier:
        async def verify_access_token(self, raw_token: str) -> AccessIdentity:
            return build_identity()

    class StubIntrospector:
        async def introspect_access_token(self, raw_token: str) -> AccessIdentity:
            raise UnauthorizedError("Inactive token")

    verifier = AccessTokenVerifier(
        mode="hybrid",
        jwt_verifier=StubJWTVerifier(),
        introspector=StubIntrospector(),
    )

    with pytest.raises(UnauthorizedError):
        await verifier.verify_access_token("token-value")


def test_settings_parse_cors_origins() -> None:
    """CORS origins should be parsed from comma-separated string or JSON list."""
    from_csv = Settings(api_cors_allowed_origins="https://app.example.com, https://admin.example.com")
    from_json = Settings(api_cors_allowed_origins='["https://app.example.com", "https://admin.example.com"]')

    assert from_csv.get_api_cors_allowed_origins() == [
        "https://app.example.com",
        "https://admin.example.com",
    ]
    assert from_json.get_api_cors_allowed_origins() == [
        "https://app.example.com",
        "https://admin.example.com",
    ]
