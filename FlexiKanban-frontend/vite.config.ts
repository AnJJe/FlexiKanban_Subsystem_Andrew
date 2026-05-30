/**
 * @module ViteConfig
 * @description Конфигурация Vite, dev-сервера и прокси проекта.
 */

import type { ClientRequest } from 'node:http';
import { defineConfig, loadEnv } from 'vite';
import react from '@vitejs/plugin-react';
import viteTsconfigPaths from 'vite-tsconfig-paths';

/**
 * Преобразует HTTP(S) target в WS(S) target для WebSocket-проксирования.
 * Бэкенд ожидает WS-upgrade по тому же хосту, но через ws:// или wss://.
 */
const toWsTarget = (target: string): string => {
  if (target.startsWith('https://')) {
    return target.replace('https://', 'wss://');
  }
  if (target.startsWith('http://')) {
    return target.replace('http://', 'ws://');
  }
  return target;
};

// Используем функцию с mode, чтобы иметь доступ к .env-переменным во время сборки
export default defineConfig(({ mode }) => {
  // Загружаем переменные окружения (.env)
  const env = loadEnv(mode, process.cwd(), '');
  const httpTarget = env.VITE_API_URL || 'http://localhost:8080';
  const splitHttpTarget = env.VITE_SPLIT_SERVICE_URL || 'http://127.0.0.1:8000';
  const notificationHttpTarget = env.VITE_NOTIFICATION_SERVICE_URL || 'http://127.0.0.1:8088';
  const wsTarget = toWsTarget(httpTarget);
  const splitWsTarget = toWsTarget(splitHttpTarget);

  return {
    plugins: [
      react(),
      viteTsconfigPaths(),
    ],
    css: {
      preprocessorOptions: {
        scss: {},
      },
    },
    server: {
      watch: {
        usePolling: true,
      },
      hmr: {
        overlay: true,
      },
      // Добавляем проксирование
      proxy: {
        // Выносим WS-маршруты в отдельные proxy-правила с ws:// target.
        // Это позволяет не смешивать HTTP и WS транспорт в одном target.
        '^/api/projects/[^/]+/ws(?:\\?.*)?$': {
          target: wsTarget,
          changeOrigin: true,
          ws: true,
          configure: (proxy) => {
            proxy.on('proxyReqWs', (proxyReq: ClientRequest) => {
              proxyReq.setHeader('Origin', httpTarget);
            });
          },
        },
        '^/api/projects/[^/]+/boards/[^/]+/ws(?:\\?.*)?$': {
          target: wsTarget,
          changeOrigin: true,
          ws: true,
          configure: (proxy) => {
            proxy.on('proxyReqWs', (proxyReq: ClientRequest) => {
              proxyReq.setHeader('Origin', httpTarget);
            });
          },
        },
        '^/api/v1/chats/[^/]+/[^/]+/ws(?:\\?.*)?$': {
          target: wsTarget,
          changeOrigin: true,
          ws: true,
          configure: (proxy) => {
            proxy.on('proxyReqWs', (proxyReq: ClientRequest) => {
              proxyReq.setHeader('Origin', httpTarget);
            });
          },
        },
        '/avatars': {
          target: httpTarget,
          changeOrigin: true,
        },
        '/split-api': {
          target: splitHttpTarget,
          changeOrigin: true,
          rewrite: (path) => path.replace(/^\/split-api/, ''),
          configure: (proxy) => {
            proxy.on('proxyReq', (proxyReq: ClientRequest) => {
              proxyReq.setHeader('Origin', splitHttpTarget);
            });
          },
        },
        '^/split-ws/[^/?]+(?:\\?.*)?$': {
          target: splitWsTarget,
          changeOrigin: true,
          ws: true,
          rewrite: (path) => path.replace(/^\/split-ws/, '/ws'),
          configure: (proxy) => {
            proxy.on('proxyReqWs', (proxyReq: ClientRequest) => {
              proxyReq.setHeader('Origin', splitHttpTarget);
            });
          },
        },
        // Notification-service живет отдельно от user/project API, поэтому должен идти раньше общего /api.
        '^/api/notifications(?:/.*)?$': {
          target: notificationHttpTarget,
          changeOrigin: true,
          configure: (proxy) => {
            proxy.on('proxyReq', (proxyReq: ClientRequest) => {
              proxyReq.setHeader('Origin', notificationHttpTarget);
            });
          },
        },
        // Проксируем запросы, относящиеся к project-service
        '/api/projects': {
          target: httpTarget,
          changeOrigin: true,
          ws: true,
          rewrite: (path) => {
            if (path === '/api/projects') {
              return '/api/projects/';
            }
            return path;
          },
          configure: (proxy) => {
            proxy.on('proxyReq', (proxyReq: ClientRequest) => {
              proxyReq.setHeader('Origin', httpTarget);
            });
          },
        },
        '/api': {
          target: httpTarget,
          changeOrigin: true,
          ws: true,
          configure: (proxy) => {
            proxy.on('proxyReq', (proxyReq: ClientRequest) => {
              proxyReq.setHeader('Origin', httpTarget);
            });
          },
        },
      },
    },
  };
});
