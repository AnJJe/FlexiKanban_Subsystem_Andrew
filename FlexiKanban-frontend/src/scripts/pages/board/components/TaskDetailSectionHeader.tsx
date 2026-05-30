/**
 * @module board/components/TaskDetailSectionHeader
 * @description Общий заголовок секции для модального окна деталей задачи.
 */

import type { ReactNode } from 'react';
import { Typography } from '@mui/material';
import styles from './task-detail-shared.module.scss';

/** Пропсы заголовка секции деталей задачи. */
interface TaskDetailSectionHeaderProps {
    /** Иконка секции. */
    icon: ReactNode;
    /** Заголовок секции. */
    title: string;
}

/**
 * Отрисовывает единый заголовок секции модального окна задачи.
 * @param props - Пропсы секции
 * @returns JSX заголовка секции
 */
export function TaskDetailSectionHeader({
    icon,
    title,
}: TaskDetailSectionHeaderProps) {
    return (
        <div className={styles.sectionHeader}>
            <span className={styles.sectionIcon}>{icon}</span>
            <Typography variant="subtitle2" className={styles.sectionTitle}>
                {title}
            </Typography>
        </div>
    );
}
