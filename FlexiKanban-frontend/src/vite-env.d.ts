/**
 * @module SrcViteEnvD
 * @description Глобальные типы окружения Vite для приложения.
 */

/// <reference types="vite/client" />

interface ImportMetaEnv {
    readonly VITE_USE_MOCKS: string
    readonly VITE_SPLIT_SERVICE_WS_URL?: string
}

interface ImportMeta {
    readonly env: ImportMetaEnv
}
