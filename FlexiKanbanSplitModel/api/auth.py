"""
Authentication helpers for the split service.

The service supports three access-token validation strategies:
- jwks: local JWT validation against issuer/audience/JWKS
- introspection: remote token activity check via user-service
- hybrid: local JWT validation with introspection fallback for activity checks
"""

from __future__ import annotations

import asyncio
import json
import time
import uuid
from dataclasses import dataclass
from typing import Any

import httpx
import jwt
from cryptography.hazmat.primitives import serialization
from fastapi import Header, HTTPException, WebSocket, status
from jwt import InvalidTokenError
from loguru import logger

from config import settings


SUPPORTED_TOKEN_VALIDATION_MODES = {"jwks", "introspection", "hybrid"}
SUPPORTED_INTROSPECTION_AUTH_METHODS = {
    "client_secret_basic",
    "client_secret_post",
}


@dataclass(frozen=True)
class AccessIdentity:
    """Authenticated caller identity extracted from the access token."""

    user_id: uuid.UUID
    safe_mode: bool
    roles: tuple[str, ...]
    subject: str


class UnauthorizedError(Exception):
    """Raised when the incoming request is not authorized."""


class IntrospectionServiceError(Exception):
    """Raised when token introspection is temporarily unavailable."""


class JWTVerifier:
    """Minimal JWT verifier with JWKS caching similar to project-service."""

    def __init__(
        self,
        *,
        issuer: str,
        audience: str,
        jwks_url: str,
        public_key_pem: str,
        cache_ttl_seconds: int,
        http_timeout_seconds: float,
    ) -> None:
        self._issuer = issuer.strip()
        self._audience = audience.strip()
        self._jwks_url = jwks_url.strip()
        self._cache_ttl_seconds = max(cache_ttl_seconds, 1)
        self._http_timeout_seconds = max(http_timeout_seconds, 0.1)

        self._refresh_lock = asyncio.Lock()
        self._jwks_keys: dict[str, Any] = {}
        self._jwks_fetched_at = 0.0

        normalized_public_key = public_key_pem.strip()
        self._static_public_key = (
            parse_public_key_from_pem(normalized_public_key)
            if normalized_public_key
            else None
        )

        if self._static_public_key is None and not self._jwks_url:
            raise RuntimeError(
                "Either AUTH_JWT_PUBLIC_KEY_PEM or AUTH_JWT_JWKS_URL must be configured"
            )

    @classmethod
    def from_settings(cls) -> JWTVerifier:
        """Build JWT verifier from environment-backed settings."""
        return cls(
            issuer=settings.auth_jwt_issuer,
            audience=settings.auth_jwt_audience,
            jwks_url=settings.auth_jwt_jwks_url,
            public_key_pem=settings.auth_jwt_public_key_pem,
            cache_ttl_seconds=settings.auth_jwt_jwks_cache_ttl_seconds,
            http_timeout_seconds=settings.auth_jwt_http_timeout_seconds,
        )

    async def verify_access_token(self, raw_token: str) -> AccessIdentity:
        """Validate a bearer token and convert its claims into an identity."""
        token = raw_token.strip()
        if not token:
            raise UnauthorizedError("Empty bearer token")

        try:
            header = jwt.get_unverified_header(token)
        except InvalidTokenError as exc:
            raise UnauthorizedError("Invalid token header") from exc

        key = await self._resolve_key(header)

        try:
            claims = jwt.decode(
                token,
                key=key,
                algorithms=["RS256"],
                issuer=self._issuer,
                audience=self._audience,
                leeway=5,
            )
        except InvalidTokenError as exc:
            raise UnauthorizedError("Token validation failed") from exc

        return build_identity_from_claims(claims)

    async def _resolve_key(self, header: dict[str, Any]) -> Any:
        if self._static_public_key is not None:
            return self._static_public_key

        kid = str(header.get("kid", "")).strip()
        if not kid:
            raise UnauthorizedError("Missing token kid")

        return await self._key_by_id(kid)

    async def _key_by_id(self, kid: str) -> Any:
        now = time.monotonic()
        cached_key = self._jwks_keys.get(kid)
        cache_expired = (
            self._jwks_fetched_at == 0.0
            or (now - self._jwks_fetched_at) >= self._cache_ttl_seconds
        )

        if cached_key is not None and not cache_expired:
            return cached_key

        try:
            await self._refresh_jwks()
        except Exception as exc:
            # Keep stale keys usable during temporary JWKS outages.
            if cached_key is not None:
                return cached_key
            raise UnauthorizedError("Unable to refresh JWKS") from exc

        refreshed_key = self._jwks_keys.get(kid)
        if refreshed_key is None:
            raise UnauthorizedError(f"Unknown token kid: {kid}")

        return refreshed_key

    async def _refresh_jwks(self) -> None:
        async with self._refresh_lock:
            now = time.monotonic()
            if (
                self._jwks_keys
                and (now - self._jwks_fetched_at) < self._cache_ttl_seconds
            ):
                return

            async with httpx.AsyncClient(
                timeout=self._http_timeout_seconds,
            ) as client:
                response = await client.get(self._jwks_url)
                response.raise_for_status()
                document = response.json()

            parsed: dict[str, Any] = {}
            for key in document.get("keys", []):
                if key.get("kty") != "RSA":
                    continue
                if key.get("use") not in (None, "", "sig"):
                    continue
                if key.get("alg") not in (None, "", "RS256"):
                    continue

                kid = str(key.get("kid", "")).strip()
                if not kid:
                    continue

                parsed[kid] = jwt.algorithms.RSAAlgorithm.from_jwk(json.dumps(key))

            if not parsed:
                raise UnauthorizedError("JWKS contains no usable RSA keys")

            self._jwks_keys = parsed
            self._jwks_fetched_at = time.monotonic()


class TokenIntrospector:
    """Remote token activity verifier using trusted-client credentials."""

    def __init__(
        self,
        *,
        issuer: str,
        audience: str,
        introspection_url: str,
        client_id: str,
        client_secret: str,
        auth_method: str,
        cache_ttl_seconds: float,
        http_timeout_seconds: float,
    ) -> None:
        self._issuer = issuer.strip()
        self._audience = audience.strip()
        self._introspection_url = introspection_url.strip()
        self._client_id = client_id.strip()
        self._client_secret = client_secret.strip()
        self._auth_method = normalize_introspection_auth_method(auth_method)
        self._cache_ttl_seconds = max(cache_ttl_seconds, 0.0)
        self._http_timeout_seconds = max(http_timeout_seconds, 0.1)

        if not self._introspection_url:
            raise RuntimeError("AUTH_INTROSPECTION_URL must be configured")
        if not self._client_id:
            raise RuntimeError("AUTH_INTROSPECTION_CLIENT_ID must be configured")
        if not self._client_secret:
            raise RuntimeError("AUTH_INTROSPECTION_CLIENT_SECRET must be configured")

        self._cache: dict[str, tuple[float, AccessIdentity]] = {}
        self._cache_lock = asyncio.Lock()

    @classmethod
    def from_settings(cls) -> TokenIntrospector:
        """Build token introspector from environment-backed settings."""
        return cls(
            issuer=settings.auth_jwt_issuer,
            audience=settings.auth_jwt_audience,
            introspection_url=settings.auth_introspection_url,
            client_id=settings.auth_introspection_client_id,
            client_secret=settings.auth_introspection_client_secret,
            auth_method=settings.auth_introspection_auth_method,
            cache_ttl_seconds=settings.auth_introspection_cache_ttl_seconds,
            http_timeout_seconds=settings.auth_introspection_http_timeout_seconds,
        )

    async def introspect_access_token(self, raw_token: str) -> AccessIdentity:
        """Validate a bearer token through the remote introspection endpoint."""
        token = raw_token.strip()
        if not token:
            raise UnauthorizedError("Empty bearer token")

        cached_identity = self._get_cached_identity(token)
        if cached_identity is not None:
            return cached_identity

        payload = await self._request_payload(token)
        if not bool(payload.get("active", False)):
            raise UnauthorizedError("Inactive token")

        validate_introspection_issuer(payload.get("iss"), self._issuer)
        validate_introspection_audience(payload.get("aud"), self._audience)

        identity = build_identity_from_claims(payload)
        await self._cache_identity(token, payload, identity)
        return identity

    def _build_request_kwargs(self, token: str) -> dict[str, Any]:
        data = {"token": token}
        headers = {"Accept": "application/json"}

        if self._auth_method == "client_secret_basic":
            return {
                "data": data,
                "headers": headers,
                "auth": (self._client_id, self._client_secret),
            }

        data["client_id"] = self._client_id
        data["client_secret"] = self._client_secret
        return {
            "data": data,
            "headers": headers,
        }

    async def _request_payload(self, token: str) -> dict[str, Any]:
        request_kwargs = self._build_request_kwargs(token)

        try:
            async with httpx.AsyncClient(
                timeout=self._http_timeout_seconds,
            ) as client:
                response = await client.post(
                    self._introspection_url,
                    **request_kwargs,
                )
        except httpx.HTTPError as exc:
            raise IntrospectionServiceError(
                f"Token introspection request failed: {exc}"
            ) from exc

        if response.status_code == status.HTTP_401_UNAUTHORIZED:
            raise IntrospectionServiceError(
                "Token introspection client authentication failed"
            )

        if not response.is_success:
            raise IntrospectionServiceError(
                f"Token introspection failed with status {response.status_code}"
            )

        try:
            payload = response.json()
        except ValueError as exc:
            raise IntrospectionServiceError(
                "Token introspection returned invalid JSON"
            ) from exc

        if not isinstance(payload, dict):
            raise IntrospectionServiceError(
                "Token introspection returned unexpected payload"
            )

        return payload

    def _get_cached_identity(self, token: str) -> AccessIdentity | None:
        cached = self._cache.get(token)
        if cached is None:
            return None

        expires_at, identity = cached
        if time.monotonic() >= expires_at:
            self._cache.pop(token, None)
            return None

        return identity

    async def _cache_identity(
        self,
        token: str,
        payload: dict[str, Any],
        identity: AccessIdentity,
    ) -> None:
        ttl_seconds = self._resolve_cache_ttl(payload)
        if ttl_seconds <= 0:
            return

        async with self._cache_lock:
            self._cache[token] = (
                time.monotonic() + ttl_seconds,
                identity,
            )

    def _resolve_cache_ttl(self, payload: dict[str, Any]) -> float:
        if self._cache_ttl_seconds <= 0:
            return 0.0

        remaining_seconds = self._cache_ttl_seconds
        raw_expiration = payload.get("exp")
        if isinstance(raw_expiration, (int, float)):
            remaining_until_exp = float(raw_expiration) - time.time() - 1.0
            remaining_seconds = min(remaining_seconds, remaining_until_exp)

        return max(remaining_seconds, 0.0)


class AccessTokenVerifier:
    """Dispatch token verification according to the configured mode."""

    def __init__(
        self,
        *,
        mode: str,
        jwt_verifier: JWTVerifier | None,
        introspector: TokenIntrospector | None,
    ) -> None:
        self._mode = normalize_token_validation_mode(mode)
        self._jwt_verifier = jwt_verifier
        self._introspector = introspector

    async def verify_access_token(self, raw_token: str) -> AccessIdentity:
        """Validate token with JWKS, introspection, or a hybrid strategy."""
        if self._mode == "jwks":
            return await self._require_jwt_verifier().verify_access_token(raw_token)

        if self._mode == "introspection":
            return await self._require_introspector().introspect_access_token(raw_token)

        jwt_identity = await self._require_jwt_verifier().verify_access_token(raw_token)

        try:
            introspected_identity = await self._require_introspector().introspect_access_token(raw_token)
        except IntrospectionServiceError as exc:
            logger.warning(
                "Token introspection is unavailable, falling back to JWKS validation: {}",
                exc,
            )
            return jwt_identity

        if introspected_identity.user_id != jwt_identity.user_id:
            raise UnauthorizedError("Token identity mismatch")

        return introspected_identity

    def _require_jwt_verifier(self) -> JWTVerifier:
        if self._jwt_verifier is None:
            raise RuntimeError("JWT verifier is not configured")
        return self._jwt_verifier

    def _require_introspector(self) -> TokenIntrospector:
        if self._introspector is None:
            raise RuntimeError("Token introspector is not configured")
        return self._introspector


_access_token_verifier: AccessTokenVerifier | None = None
_default_dev_user_id = uuid.UUID(int=0)


def build_access_token_verifier() -> AccessTokenVerifier:
    """Create the configured token verifier without side effects for disabled auth."""
    mode = normalize_token_validation_mode(settings.auth_token_validation_mode)
    jwt_verifier: JWTVerifier | None = None
    introspector: TokenIntrospector | None = None

    if mode in {"jwks", "hybrid"}:
        jwt_verifier = JWTVerifier.from_settings()

    if mode in {"introspection", "hybrid"}:
        introspector = TokenIntrospector.from_settings()

    logger.info("Split service token validation mode: {}", mode)
    return AccessTokenVerifier(
        mode=mode,
        jwt_verifier=jwt_verifier,
        introspector=introspector,
    )


def get_access_token_verifier() -> AccessTokenVerifier:
    """Return a lazily built shared access-token verifier."""
    global _access_token_verifier

    if _access_token_verifier is None:
        _access_token_verifier = build_access_token_verifier()

    return _access_token_verifier


def reset_access_token_verifier() -> None:
    """Reset the cached verifier instance for tests."""
    global _access_token_verifier
    _access_token_verifier = None


async def get_current_identity(
    authorization: str | None = Header(default=None, alias="Authorization"),
    x_user_id: str | None = Header(default=None, alias="X-User-Id"),
) -> AccessIdentity:
    """FastAPI dependency that validates the caller token."""
    if not settings.auth_enabled:
        return build_dev_identity(x_user_id)

    token = extract_bearer_token(authorization)
    if not token:
        raise unauthorized_http_exception("Missing bearer token")

    try:
        verifier = get_access_token_verifier()
        return await verifier.verify_access_token(token)
    except UnauthorizedError as exc:
        raise unauthorized_http_exception(str(exc)) from exc


async def get_websocket_identity(websocket: WebSocket) -> AccessIdentity:
    """Validate a websocket caller using Authorization header or query token."""
    if not settings.auth_enabled:
        return build_dev_identity(
            websocket.headers.get("x-user-id")
            or websocket.query_params.get("user_id")
        )

    token = extract_bearer_token(websocket.headers.get("authorization"))
    if not token:
        token = websocket.query_params.get("access_token", "").strip()

    if not token:
        raise UnauthorizedError("Missing websocket access token")

    verifier = get_access_token_verifier()
    return await verifier.verify_access_token(token)


def build_dev_identity(user_id_raw: str | None) -> AccessIdentity:
    """Build a deterministic local identity for tests when auth is disabled."""
    if user_id_raw:
        try:
            user_id = uuid.UUID(str(user_id_raw).strip())
        except ValueError:
            user_id = _default_dev_user_id
    else:
        user_id = _default_dev_user_id

    return AccessIdentity(
        user_id=user_id,
        safe_mode=False,
        roles=(),
        subject="dev-user",
    )


def build_identity_from_claims(claims: dict[str, Any]) -> AccessIdentity:
    """Convert token claims payload into internal caller identity."""
    user_id_raw = str(claims.get("user_id", "")).strip()
    if not user_id_raw:
        raise UnauthorizedError("Missing user_id claim")

    try:
        user_id = uuid.UUID(user_id_raw)
    except ValueError as exc:
        raise UnauthorizedError("Invalid user_id claim") from exc

    return AccessIdentity(
        user_id=user_id,
        safe_mode=bool(claims.get("safe_mode", False)),
        roles=normalize_roles(claims.get("roles")),
        subject=str(claims.get("sub", "")).strip(),
    )


def normalize_roles(raw_roles: Any) -> tuple[str, ...]:
    """Normalize role claims from either JWT or introspection payload."""
    if not isinstance(raw_roles, (list, tuple)):
        return ()

    normalized: list[str] = []
    for role in raw_roles:
        if isinstance(role, str):
            candidate = role.strip()
            if candidate:
                normalized.append(candidate)
            continue

        if isinstance(role, dict):
            authority = str(role.get("authority", "")).strip()
            if authority:
                normalized.append(authority)

    return tuple(normalized)


def validate_introspection_issuer(raw_issuer: Any, expected_issuer: str) -> None:
    """Ensure the introspection response issuer matches the expected issuer."""
    actual_issuer = str(raw_issuer or "").strip()
    if actual_issuer != expected_issuer:
        raise UnauthorizedError("Invalid token issuer")


def validate_introspection_audience(raw_audience: Any, expected_audience: str) -> None:
    """Ensure the introspection response audience contains the expected audience."""
    audiences = normalize_audiences(raw_audience)
    if expected_audience not in audiences:
        raise UnauthorizedError("Invalid token audience")


def normalize_audiences(raw_audience: Any) -> tuple[str, ...]:
    """Normalize audience claim to a tuple of strings."""
    if isinstance(raw_audience, str):
        candidate = raw_audience.strip()
        return (candidate,) if candidate else ()

    if isinstance(raw_audience, (list, tuple)):
        normalized = [
            str(item).strip()
            for item in raw_audience
            if str(item).strip()
        ]
        return tuple(normalized)

    return ()


def normalize_token_validation_mode(raw_mode: str) -> str:
    """Normalize and validate token validation mode."""
    mode = raw_mode.strip().lower() or "jwks"
    if mode not in SUPPORTED_TOKEN_VALIDATION_MODES:
        raise RuntimeError(
            "AUTH_TOKEN_VALIDATION_MODE must be one of: jwks, introspection, hybrid"
        )
    return mode


def normalize_introspection_auth_method(raw_method: str) -> str:
    """Normalize and validate introspection client authentication method."""
    method = raw_method.strip().lower() or "client_secret_basic"
    if method not in SUPPORTED_INTROSPECTION_AUTH_METHODS:
        raise RuntimeError(
            "AUTH_INTROSPECTION_AUTH_METHOD must be one of: "
            "client_secret_basic, client_secret_post"
        )
    return method


def extract_bearer_token(raw_header: str | None) -> str:
    """Extract a bearer token from the Authorization header value."""
    if not raw_header:
        return ""

    prefix = "Bearer "
    if not raw_header.startswith(prefix):
        return ""

    return raw_header[len(prefix):].strip()


def parse_public_key_from_pem(raw_pem: str) -> Any:
    """Parse an RSA public key from PEM or certificate payload."""
    normalized = raw_pem.replace("\\n", "\n").encode("utf-8")
    return serialization.load_pem_public_key(normalized)


def unauthorized_http_exception(detail: str) -> HTTPException:
    """Create a standard 401 response for unauthorized callers."""
    return HTTPException(
        status_code=status.HTTP_401_UNAUTHORIZED,
        detail=detail,
        headers={"WWW-Authenticate": "Bearer"},
    )
