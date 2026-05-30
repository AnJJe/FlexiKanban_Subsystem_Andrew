/**
 * @module Header
 * @description Компонент шапки приложения.
 * Отвечает за навигацию, переключение темы и открытие списка сообщений.
 */

import React, { useCallback, useEffect, useState } from 'react';
import { Link } from 'react-router-dom';
import { motion, AnimatePresence } from 'framer-motion';
import { useAuth } from '../../../../context/useAuth';
import { SecureAvatar } from '../../../SecureAvatar';
import { NotificationCenter } from '../components/notification-center';
import logoDark from '../../../../../../public/logo-dark.png';
import logoLight from '../../../../../../public/logo-light.png';

import { HeaderAction, HeaderActionLink, HeaderLink, HeaderNavigationLink, HeaderProps } from '../types/header';
import { HEADER_AUTH_LINKS, HEADER_LEFT_LINKS, isOpenMessagesAction } from '../constants/header';
import { THEMES } from '../../../themes/hooks/themes';
import { LAYOUT_MOBILE_MEDIA_QUERY } from '../../constants/layout';

/** CSS-класс для блокировки прокрутки body при открытом мобильном меню. */
const MOBILE_MENU_OPEN_BODY_CLASS = 'app-mobile-menu-open';

/** Анимация контейнера мобильного меню (slide-down + fade). */
const mobileMenuVariants = {
    hidden: {
        opacity: 0,
        height: 0,
        transition: {
            height: { duration: 0.3, ease: [0.25, 0.46, 0.45, 0.94] },
            opacity: { duration: 0.2 },
            when: 'afterChildren',
        },
    },
    visible: {
        opacity: 1,
        height: 'auto',
        transition: {
            height: { duration: 0.35, ease: [0.25, 0.46, 0.45, 0.94] },
            opacity: { duration: 0.25, delay: 0.05 },
            when: 'beforeChildren',
            staggerChildren: 0.06,
            delayChildren: 0.1,
        },
    },
};

/** Анимация отдельного пункта меню (fade + slide-up). */
const menuItemVariants = {
    hidden: { opacity: 0, y: 12, scale: 0.95 },
    visible: {
        opacity: 1,
        y: 0,
        scale: 1,
        transition: { duration: 0.3, ease: [0.25, 0.46, 0.45, 0.94] as const },
    },
};

/**
 * Компонент шапки приложения.
 * @param props - Пропсы компонента (тема, переключение темы, открытие DM-модалки)
 * @returns JSX-разметка шапки приложения
 */
const Header: React.FC<HeaderProps> = ({ theme, toggleTheme, onOpenMessages }) => {
    const { isLoggedIn, logout, user } = useAuth();
    const [isMobileMenuExpanded, setIsMobileMenuExpanded] = useState(false);

    useEffect(() => {
        const mediaQuery = window.matchMedia(LAYOUT_MOBILE_MEDIA_QUERY);

        /**
         * Закрывает мобильное меню при возврате к desktop-layout.
         * @param event - Событие изменения состояния media query
         */
        const handleViewportChange = (event: MediaQueryListEvent) => {
            if (!event.matches) {
                setIsMobileMenuExpanded(false);
            }
        };

        mediaQuery.addEventListener('change', handleViewportChange);

        return () => {
            mediaQuery.removeEventListener('change', handleViewportChange);
        };
    }, []);

    /** Блокируем скролл `body` при открытом мобильном меню. */
    useEffect(() => {
        document.body.classList.toggle(MOBILE_MENU_OPEN_BODY_CLASS, isMobileMenuExpanded);

        return () => {
            document.body.classList.remove(MOBILE_MENU_OPEN_BODY_CLASS);
        };
    }, [isMobileMenuExpanded]);

    /**
     * Закрывает мобильное меню после завершения действия пользователя.
     */
    const closeMobileMenu = useCallback(() => {
        setIsMobileMenuExpanded(false);
    }, []);

    /**
     * Выполняет action-элемент шапки.
     * @param action - Тип действия, связанный с элементом шапки
     */
    const handleActionClick = useCallback((action: HeaderAction) => {
        closeMobileMenu();

        if (action === 'toggleTheme') {
            toggleTheme();
            return;
        }

        if (action === 'logout') {
            logout();
            return;
        }

        if (action === 'openMessages') {
            onOpenMessages();
        }
    }, [closeMobileMenu, logout, onOpenMessages, toggleTheme]);

    /**
     * Возвращает иконку для элемента шапки.
     * @param link - Конфигурация элемента шапки
     * @returns Имя иконки Material Icons
     */
    const renderIcon = (link: HeaderLink): string => {
        if (link.type === 'action' && link.action === 'toggleTheme') {
            return theme === THEMES.LIGHT ? 'dark_mode' : 'light_mode';
        }

        return link.icon;
    };

    /**
     * Возвращает внутреннее содержимое ссылки/кнопки шапки.
     * @param link - Конфигурация элемента шапки
     * @returns JSX-наполнение интерактивного элемента
     */
    const renderLinkInner = (link: HeaderLink) => {
        const isProfileLink = link.type === 'navigation' && link.path === '/profile';
        const avatarSrc = user?.avatarUrl || user?.avatar_url;

        return (
            <>
                {isLoggedIn && isProfileLink && avatarSrc ? (
                    <SecureAvatar
                        src={avatarSrc}
                        alt={user?.name ?? user?.username ?? user?.email ?? 'Профиль'}
                        sx={{ width: 24, height: 24 }}
                    />
                ) : (
                    <span className="material-icons">{renderIcon(link)}</span>
                )}
                <span className="header__text">{link.label}</span>
            </>
        );
    };

    /**
     * Рендерит навигационную ссылку шапки.
     * @param link - Конфигурация навигационной ссылки
     * @returns JSX-элемент ссылки
     */
    const renderNavigationLink = (link: HeaderNavigationLink) => (
        <Link
            to={link.path}
            onClick={closeMobileMenu}
            className="header__link"
        >
            {renderLinkInner(link)}
        </Link>
    );

    /**
     * Рендерит action-кнопку шапки.
     * @param link - Конфигурация action-элемента
     * @returns JSX-элемент кнопки
     */
    const renderActionLink = (link: HeaderActionLink) => (
        <button
            type="button"
            onClick={() => handleActionClick(link.action)}
            className="header__link"
        >
            {renderLinkInner(link)}
        </button>
    );

    /**
     * Рендерит интерактивный элемент шапки по конфигурации.
     * @param link - Конфигурация элемента шапки
     * @returns JSX-элемент ссылки или кнопки
     */
    const renderLinkContent = (link: HeaderLink) =>
        link.type === 'navigation'
            ? renderNavigationLink(link)
            : renderActionLink(link);

    const authLinks = isLoggedIn
        ? HEADER_AUTH_LINKS.loggedIn
        : HEADER_AUTH_LINKS.loggedOut;

    /** Собираем все видимые ссылки для мобильного меню. */
    const visibleLeftLinks = HEADER_LEFT_LINKS.filter((link) => {
        if (!isLoggedIn && link.type === 'navigation' && link.path === '/projects') {
            return false;
        }

        if (!isLoggedIn && isOpenMessagesAction(link)) {
            return false;
        }

        return true;
    });

    return (
        <>
            <header className={`header ${isMobileMenuExpanded ? 'header--menu-open' : ''}`}>
                <nav className="header__nav">
                    <div className="header__top-row">
                        <Link
                            to="/"
                            className="header__logo"
                            onClick={closeMobileMenu}
                            aria-label="Перейти на главную страницу FlexiKanban"
                        >
                            <img
                                src={theme === THEMES.LIGHT ? logoDark : logoLight}
                                alt="FlexiKanban"
                                className="header__logo-img"
                            />
                        </Link>

                        {/* Animated hamburger button (3 линии → X). */}
                        <button
                            type="button"
                            className={`header__burger ${isMobileMenuExpanded ? 'header__burger--active' : ''}`}
                            onClick={() => setIsMobileMenuExpanded((prev) => !prev)}
                            aria-expanded={isMobileMenuExpanded}
                            aria-label={isMobileMenuExpanded ? 'Скрыть меню навигации' : 'Показать меню навигации'}
                        >
                            <span className="header__burger-line" />
                            <span className="header__burger-line" />
                            <span className="header__burger-line" />
                        </button>
                    </div>

                    {/* Десктопное меню — без анимации, всегда видимо. */}
                    <ul className="header__list header__list--desktop">
                        {visibleLeftLinks.map((link) => (
                            <li key={link.label} className="header__item">
                                {renderLinkContent(link)}
                            </li>
                        ))}

                        {isLoggedIn && (
                            <li className="header__item">
                                <NotificationCenter buttonClassName="header__link" />
                            </li>
                        )}

                        <li className="header__divider" aria-hidden="true" />

                        {authLinks.map((link) => (
                            <li key={link.label} className="header__item">
                                {renderLinkContent(link)}
                            </li>
                        ))}
                    </ul>

                    {/* Мобильное меню — framer-motion анимация. */}
                    <AnimatePresence>
                        {isMobileMenuExpanded && (
                            <motion.ul
                                className="header__list header__list--mobile"
                                variants={mobileMenuVariants}
                                initial="hidden"
                                animate="visible"
                                exit="hidden"
                            >
                                {visibleLeftLinks.map((link) => (
                                    <motion.li
                                        key={link.label}
                                        className="header__item"
                                        variants={menuItemVariants}
                                    >
                                        {renderLinkContent(link)}
                                    </motion.li>
                                ))}

                                {isLoggedIn && (
                                    <motion.li
                                        className="header__item"
                                        variants={menuItemVariants}
                                    >
                                        <NotificationCenter buttonClassName="header__link" />
                                    </motion.li>
                                )}

                                <motion.li
                                    className="header__divider-mobile"
                                    aria-hidden="true"
                                    variants={menuItemVariants}
                                />

                                {authLinks.map((link) => (
                                    <motion.li
                                        key={link.label}
                                        className="header__item"
                                        variants={menuItemVariants}
                                    >
                                        {renderLinkContent(link)}
                                    </motion.li>
                                ))}
                            </motion.ul>
                        )}
                    </AnimatePresence>
                </nav>
            </header>

            {/* Overlay при открытом мобильном меню. */}
            <AnimatePresence>
                {isMobileMenuExpanded && (
                    <motion.div
                        className="header__overlay"
                        initial={{ opacity: 0 }}
                        animate={{ opacity: 1 }}
                        exit={{ opacity: 0 }}
                        transition={{ duration: 0.3 }}
                        onClick={closeMobileMenu}
                    />
                )}
            </AnimatePresence>
        </>
    );
};

export default Header;
