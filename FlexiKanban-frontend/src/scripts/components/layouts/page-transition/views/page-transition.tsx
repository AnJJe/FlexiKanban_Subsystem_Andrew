/**
 * @module ViewsPageTransition
 * @description Компонент представления и UI-структура соответствующей части приложения.
 */

import { Outlet } from 'react-router-dom';
import { motion } from 'framer-motion';
import { useState } from 'react';
import { PageTransitionContext } from '../page-transition.context';
import styles from './page-transition.module.scss';

/** Конфигурация анимации контейнера страницы во время route-transition. */
const pageVariants = {
    initial: {
        opacity: 0,
        y: 20,
    },
    in: {
        opacity: 1,
        y: 0,
    },
    out: {
        opacity: 0,
        y: -20,
    },
};

/** Параметры tween-анимации перехода между страницами. */
const pageTransition = {
    type: 'tween' as const,
    ease: 'circOut' as const,
    duration: 0.4,
};

/**
 * Компонент PageTransitionLayoutView.
 */
export const PageTransitionLayoutView = () => {
    const [isTransitionComplete, setIsTransitionComplete] = useState(false);

    return (
        <PageTransitionContext.Provider value={{ isTransitionComplete }}>
            {/* Удерживаем transition-слой растянутым по высоте, чтобы между exit/enter не просвечивал футер. */}
            <motion.div
                className={styles['page-transition']}
                initial="initial"
                animate="in"
                exit="out"
                variants={pageVariants}
                transition={pageTransition}
                onAnimationComplete={() => setIsTransitionComplete(true)}
            >
                <Outlet />
            </motion.div>
        </PageTransitionContext.Provider>
    );
};
