/**
 * @module SrcApp
 * @description Корневой компонент приложения и сборка верхнеуровневых провайдеров.
 */

import { useCallback, useEffect, useState } from 'react';
import { BrowserRouter } from 'react-router-dom';
import { DndContext } from '@dnd-kit/core';
import { ToastProvider } from './scripts/context/ToastContext';
import { NotificationsProvider } from './scripts/context/NotificationsContext';
import { BackgroundProvider } from './scripts/context/BackgroundContext';
import { useBackground } from './scripts/context/useBackground';
import { useTheme } from './scripts/components/themes/views/themes';
import Header from './scripts/components/layouts/header';
import Footer from './scripts/components/layouts/footer';
import { useAuth } from './scripts/context/useAuth';
import LiquidEther from './scripts/components/background/LiquidEther';
import { AnimatedRoutes } from './scripts/components/layouts/animated-routes';
import { DirectMessagesModal } from './scripts/components/chat/DirectMessagesModal';
import { LAYOUT_MOBILE_MEDIA_QUERY } from './scripts/components/layouts/constants/layout';
import type { DMOpenDetail } from './scripts/types/userChat';

/** Пропсы корневого компонента приложения. */
interface AppProps {
  /** Начальная тема, определённая до рендера. */
  initialTheme: string;
}

/** Пропсы внутренней оболочки приложения после инициализации провайдеров. */
interface AppShellProps {
  /** Текущая тема интерфейса. */
  theme: string;
  /** Переключатель темы приложения. */
  toggleTheme: () => void;
}

/**
 * Компонент фона приложения.
 * Отображает либо CSS-градиент, либо интерактивный фон LiquidEther.
 * @returns JSX-элемент фонового слоя
 */
function AppBackground() {
  const { optimizedBackground } = useBackground();

  if (optimizedBackground) {
    return <div className="app-background app-background--optimized" />;
  }

  return <LiquidEther className="app-background--liquid" />;
}

/**
 * Внутренняя оболочка приложения после инициализации провайдеров.
 * На мобильных не рисует отдельный фон в `main`, если уже используется оптимизированный фон страницы.
 * @param props - Текущая тема и переключатель темы
 * @returns JSX-структура приложения
 */
function AppShell({ theme, toggleTheme }: AppShellProps) {
  const { optimizedBackground } = useBackground();
  const [isMobileViewport, setIsMobileViewport] = useState(() => window.matchMedia(LAYOUT_MOBILE_MEDIA_QUERY).matches);
  const [isDirectMessagesOpen, setIsDirectMessagesOpen] = useState(false);
  const [directMessagesInitialContact, setDirectMessagesInitialContact] = useState<DMOpenDetail | null>(null);
  const shouldRenderCanvasBackground = !(optimizedBackground && isMobileViewport);

  useEffect(() => {
    const mediaQuery = window.matchMedia(LAYOUT_MOBILE_MEDIA_QUERY);

    const syncViewportMode = () => {
      setIsMobileViewport(mediaQuery.matches);
    };

    syncViewportMode();
    mediaQuery.addEventListener('change', syncViewportMode);

    return () => {
      mediaQuery.removeEventListener('change', syncViewportMode);
    };
  }, []);

  /**
   * Открывает DM-модалку и при необходимости запоминает заранее выбранный контакт.
   * @param contact - Контакт, чат с которым нужно открыть сразу после показа модалки
   */
  const handleOpenMessages = useCallback((contact: DMOpenDetail | null = null) => {
    setDirectMessagesInitialContact(contact);
    setIsDirectMessagesOpen(true);
  }, []);

  /**
   * Закрывает DM-модалку и очищает предварительно выбранный контакт.
   */
  const handleCloseMessages = useCallback(() => {
    setIsDirectMessagesOpen(false);
    setDirectMessagesInitialContact(null);
  }, []);

  useEffect(() => {
    /**
     * Открывает глобальную DM-модалку по событию из других частей интерфейса.
     * @param event - Пользовательское событие с payload выбранного собеседника
     */
    const handleDirectMessageOpen = (event: Event) => {
      const detail = (event as CustomEvent<Partial<DMOpenDetail>>).detail;

      if (!detail?.userId) {
        return;
      }

      handleOpenMessages({
        scope: detail.scope ?? 'global',
        userId: detail.userId,
        displayName: detail.displayName ?? '',
        avatarUrl: detail.avatarUrl,
        projectId: detail.projectId,
      });
    };

    window.addEventListener('dm:open', handleDirectMessageOpen);

    return () => {
      window.removeEventListener('dm:open', handleDirectMessageOpen);
    };
  }, [handleOpenMessages]);

  return (
    <BrowserRouter>
      <Header
        theme={theme}
        toggleTheme={toggleTheme}
        onOpenMessages={handleOpenMessages}
      />

      <main className="main-content">
        {shouldRenderCanvasBackground && (
          <div className="main-content__canvas" aria-hidden="true">
            <AppBackground />
          </div>
        )}
        <div className="root-content">
          <AnimatedRoutes />
        </div>
      </main>

      <Footer />

      <DirectMessagesModal
        open={isDirectMessagesOpen}
        onClose={handleCloseMessages}
        initialContact={directMessagesInitialContact}
      />
    </BrowserRouter>
  );
}

/**
 * Корневой компонент приложения.
 * Оборачивает дерево в провайдеры, настраивает DnD-контекст и управляет стартовым splash-screen.
 * @param props - Начальная тема приложения
 * @returns JSX-элемент приложения или `null`, пока идёт загрузка авторизации
 */
export function App({ initialTheme }: AppProps) {
  const { theme, toggleTheme } = useTheme(initialTheme);
  const { isLoading } = useAuth();

  useEffect(() => {
    if (!isLoading) {
      const splashScreen = document.getElementById('splash-screen');
      if (splashScreen) {
        splashScreen.classList.add('hidden');
        setTimeout(() => {
          splashScreen.remove();
        }, 800);
      }
    }
  }, [isLoading]);

  // Пока AuthContext загружает пользователя, splash-screen перекрывает всё приложение.
  if (isLoading) {
    return null;
  }

  return (
    <BackgroundProvider>
      <ToastProvider>
        <NotificationsProvider>
          <DndContext>
            <AppShell theme={theme} toggleTheme={toggleTheme} />
          </DndContext>
        </NotificationsProvider>
      </ToastProvider>
    </BackgroundProvider>
  );
}
