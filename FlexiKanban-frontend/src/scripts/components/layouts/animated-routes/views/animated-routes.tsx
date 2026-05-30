/**
 * @module ViewsAnimatedRoutes
 * @description Компонент маршрутизации приложения с анимацией переходов между страницами.
 */

import React, { Suspense, useEffect, useLayoutEffect } from 'react';
import { AnimatePresence } from 'framer-motion';
import { Navigate, Route, Routes, useLocation } from 'react-router-dom';

import { useAuth } from '../../../../context/useAuth';
import { PageFallback } from '../../../PageFallback';
import { PageTransitionLayout } from '../../page-transition';

const aboutImport = () => import('../../../../pages/about');
const contactsImport = () => import('../../../../pages/contacts');
const loginImport = () => import('../../../../pages/login');
const registerImport = () => import('../../../../pages/registration');
const forgotPasswordImport = () => import('../../../../pages/forgot-password');
const resetPasswordImport = () => import('../../../../pages/reset-password');
const emailConfirmationImport = () => import('../../../../pages/email-confirmation');
const projectInvitationImport = () => import('../../../../pages/project-invitation');
const friendInviteImport = () => import('../../../../pages/friend-invite');
const projectsImport = () => import('../../../../pages/projects');
const projectPageImport = () => import('../../../../pages/project');
const boardPageImport = () => import('../../../../pages/board');
const landingImport = () => import('../../../../pages/landing');
const profileImport = () => import('../../../../pages/profile');

const About = React.lazy(aboutImport);
const Contacts = React.lazy(contactsImport);
const Login = React.lazy(loginImport);
const Register = React.lazy(registerImport);
const ForgotPassword = React.lazy(forgotPasswordImport);
const ResetPassword = React.lazy(resetPasswordImport);
const EmailConfirmation = React.lazy(emailConfirmationImport);
const ProjectInvitation = React.lazy(projectInvitationImport);
const FriendInvite = React.lazy(friendInviteImport);
const Projects = React.lazy(projectsImport);
const ProjectPage = React.lazy(projectPageImport);
const BoardPage = React.lazy(boardPageImport);
const Landing = React.lazy(landingImport);
const Profile = React.lazy(profileImport);

/** Описание одного маршрута приложения. */
interface AppRoute {
    path: string;
    element: JSX.Element;
}

const withPageFallback = (element: JSX.Element): JSX.Element => (
    <Suspense fallback={<PageFallback />}>
        {element}
    </Suspense>
);

const preloadWorkspaceRoutes = () => {
    void projectsImport();
    void projectPageImport();
    void boardPageImport();
    void profileImport();
};

/**
 * Мгновенно возвращает окно к началу документа после смены маршрута.
 * Это предотвращает краткий показ нижней части старой страницы на мобильных устройствах.
 */
function resetWindowScroll() {
    window.scrollTo({ top: 0, left: 0, behavior: 'auto' });
    document.documentElement.scrollTop = 0;
    document.body.scrollTop = 0;
}

/** Публичные маршруты — доступны всем независимо от авторизации. */
const PUBLIC_ROUTES: AppRoute[] = [
    { path: '/about', element: withPageFallback(<About />) },
    { path: '/contacts', element: withPageFallback(<Contacts />) },
    { path: '/invite', element: withPageFallback(<ProjectInvitation />) },
    { path: '/friends/invite', element: withPageFallback(<FriendInvite />) },
];

/** Маршруты для неавторизованных пользователей. */
const AUTH_ROUTES: AppRoute[] = [
    { path: '/login', element: withPageFallback(<Login />) },
    { path: '/register', element: withPageFallback(<Register />) },
    { path: '/forgot-password', element: withPageFallback(<ForgotPassword />) },
    { path: '/reset-password', element: withPageFallback(<ResetPassword />) },
    { path: '/email-confirmation', element: withPageFallback(<EmailConfirmation />) },
];

/** Защищенные маршруты — доступны только после авторизации. */
const PRIVATE_ROUTES: AppRoute[] = [
    { path: '/', element: withPageFallback(<Projects />) },
    { path: '/profile', element: withPageFallback(<Profile />) },
    { path: '/projects', element: withPageFallback(<Projects />) },
    { path: '/projects/:projectId', element: withPageFallback(<ProjectPage />) },
    { path: '/projects/:projectId/boards/:boardId', element: withPageFallback(<BoardPage />) },
];

/**
 * Компонент AnimatedRoutesView.
 */
export const AnimatedRoutesView = () => {
    const location = useLocation();
    const { isLoggedIn } = useAuth();

    useEffect(() => {
        if (!('scrollRestoration' in window.history)) {
            return;
        }

        const previousScrollRestoration = window.history.scrollRestoration;
        window.history.scrollRestoration = 'manual';

        return () => {
            window.history.scrollRestoration = previousScrollRestoration;
        };
    }, []);

    useLayoutEffect(() => {
        resetWindowScroll();
    }, [location.key]);

    useEffect(() => {
        if (isLoggedIn) {
            preloadWorkspaceRoutes();
        }
    }, [isLoggedIn]);

    return (
        <AnimatePresence mode="wait">
            <Routes location={location} key={location.pathname}>
                <Route element={<PageTransitionLayout />}>
                    {PUBLIC_ROUTES.map((route) => (
                        <Route key={route.path} path={route.path} element={route.element} />
                    ))}

                    {AUTH_ROUTES.map((route) => (
                        <Route
                            key={route.path}
                            path={route.path}
                            element={isLoggedIn ? <Navigate to="/" replace /> : route.element}
                        />
                    ))}

                    {isLoggedIn ? (
                        <>
                            {PRIVATE_ROUTES.map((route) => (
                                <Route key={route.path} path={route.path} element={route.element} />
                            ))}
                            <Route path="*" element={<Navigate to="/" replace />} />
                        </>
                    ) : (
                        <>
                            <Route path="/" element={withPageFallback(<Landing />)} />
                            <Route path="*" element={<Navigate to="/" replace />} />
                        </>
                    )}
                </Route>
            </Routes>
        </AnimatePresence>
    );
};
