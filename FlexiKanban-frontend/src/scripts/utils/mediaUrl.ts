/**
 * @module UtilsMediaurl
 * @description Функциональный модуль проекта.
 */

const DEFAULT_AVATAR_URL = 'http://default-avatar.png';
const MEDIA_PROXY_PREFIXES = ['/avatars/'];
const LOCAL_HOSTNAMES = new Set(['localhost', '127.0.0.1', '::1', '[::1]']);

const getConfiguredApiOrigin = (): string | null => {
    const configuredUrl = import.meta.env.VITE_API_URL?.trim();
    if (!configuredUrl) {
        return null;
    }

    try {
        return new URL(configuredUrl).origin;
    } catch {
        return null;
    }
};

const getRuntimeOrigin = (): string | null => {
    if (typeof window === 'undefined') {
        return null;
    }

    return window.location.origin;
};

const isHttpUrl = (value: string): boolean => /^https?:\/\//i.test(value);

const isKnownMediaPath = (value: string): boolean =>
    MEDIA_PROXY_PREFIXES.some((prefix) => value.startsWith(prefix));

const canCollapseToRelativePath = (url: URL): boolean => {
    if (!isKnownMediaPath(url.pathname)) {
        return false;
    }

    const configuredApiOrigin = getConfiguredApiOrigin();
    if (configuredApiOrigin && url.origin === configuredApiOrigin) {
        return true;
    }

    const runtimeOrigin = getRuntimeOrigin();
    if (runtimeOrigin && url.origin === runtimeOrigin) {
        return true;
    }

    return LOCAL_HOSTNAMES.has(url.hostname);
};

const toComparableMediaKey = (value?: string): string => {
    if (!value) {
        return '';
    }

    const trimmedValue = value.trim();
    if (!trimmedValue) {
        return '';
    }

    if (isDefaultAvatarUrl(trimmedValue) || isInlineMediaUrl(trimmedValue)) {
        return trimmedValue;
    }

    const normalizedValue = normalizeMediaUrl(trimmedValue);

    if (isHttpUrl(normalizedValue)) {
        try {
            return new URL(normalizedValue).toString();
        } catch {
            return normalizedValue;
        }
    }

    return normalizedValue;
};

/**
 * Публичный экспорт isDefaultAvatarUrl.
 */
export const isDefaultAvatarUrl = (value?: string): value is string =>
    value === DEFAULT_AVATAR_URL;

/**
 * Публичный экспорт isInlineMediaUrl.
 */
export const isInlineMediaUrl = (value: string): boolean =>
    value.startsWith('data:') || value.startsWith('blob:');

/**
 * Публичный экспорт normalizeMediaUrl.
 */
export const normalizeMediaUrl = (value: string): string => {
    if (!value) {
        return value;
    }

    const trimmedValue = value.trim();
    if (!trimmedValue || isInlineMediaUrl(trimmedValue) || !isHttpUrl(trimmedValue)) {
        return trimmedValue;
    }

    try {
        const parsedUrl = new URL(trimmedValue);
        if (canCollapseToRelativePath(parsedUrl)) {
            return `${parsedUrl.pathname}${parsedUrl.search}${parsedUrl.hash}`;
        }
    } catch {
        return trimmedValue;
    }

    return trimmedValue;
};

/**
 * Публичный экспорт isDirectMediaUrl.
 */
export const isDirectMediaUrl = (value: string): boolean =>
    isHttpUrl(value) || isInlineMediaUrl(value) || isKnownMediaPath(value);

/**
 * Публичный экспорт stripApiPrefix.
 */
export const stripApiPrefix = (value: string): string =>
    value.startsWith('/api') ? value.slice(4) || '/' : value;

/**
 * Публичный экспорт areEquivalentMediaUrls.
 */
export const areEquivalentMediaUrls = (left?: string, right?: string): boolean =>
    toComparableMediaKey(left) === toComparableMediaKey(right);

/**
 * Публичный экспорт prepareMediaUrlForProfileUpdate.
 */
export const prepareMediaUrlForProfileUpdate = (value: string): string => {
    const normalizedValue = normalizeMediaUrl(value);

    if (
        !normalizedValue ||
        isDefaultAvatarUrl(normalizedValue) ||
        isInlineMediaUrl(normalizedValue) ||
        isHttpUrl(normalizedValue)
    ) {
        return normalizedValue;
    }

    if (!isKnownMediaPath(normalizedValue)) {
        return normalizedValue;
    }

    const targetOrigin = getConfiguredApiOrigin() ?? getRuntimeOrigin();
    if (!targetOrigin) {
        return normalizedValue;
    }

    try {
        return new URL(normalizedValue, targetOrigin).toString();
    } catch {
        return normalizedValue;
    }
};

export { DEFAULT_AVATAR_URL };
