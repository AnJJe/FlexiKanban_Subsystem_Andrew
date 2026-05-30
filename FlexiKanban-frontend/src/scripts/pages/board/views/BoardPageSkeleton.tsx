/**
 * @module ViewsBoardpageskeleton
 * @description Компонент представления и UI-структура соответствующей части приложения.
 */

import React from 'react';
import { Box, Skeleton } from '@mui/material';
import pageStyles from './board-page.module.scss';
import headerStyles from './board-page-header.module.scss';
import sectionStyles from './board-columns-section.module.scss';

/**
 * Компонент BoardPageSkeleton.
 */
export const BoardPageSkeleton: React.FC = () => (
    <div className={pageStyles.page}>
        <div className={headerStyles.header}>
            <div className={headerStyles.titleTile}>
                <Skeleton variant="circular" width={44} height={44} />
                <Skeleton variant="text" width={260} height={44} />
            </div>

            <div className={headerStyles.controls}>
                <Skeleton variant="rounded" height={54} className={pageStyles.skeletonSearch} />
            </div>
        </div>

        <div className={sectionStyles.section}>
            <div className={sectionStyles.header}>
                <div className={sectionStyles.titleWrapper}>
                    <Skeleton variant="circular" width={40} height={40} />
                    <Skeleton variant="text" width={170} height={30} />
                </div>

                <div className={sectionStyles.actions}>
                    <Skeleton variant="rounded" width={170} height={42} className={pageStyles.skeletonAction} />
                    <Skeleton variant="rounded" width={64} height={32} className={pageStyles.skeletonAction} />
                </div>
            </div>

            <div className={sectionStyles.content}>
                <Box className={pageStyles.skeletonGrid}>
                    {Array.from({ length: 3 }).map((_, index) => (
                        <Skeleton
                            key={index}
                            variant="rounded"
                            height={340}
                            className={pageStyles.skeletonColumn}
                        />
                    ))}
                </Box>
            </div>
        </div>

        <div>
            <Skeleton variant="rounded" height={248} className={pageStyles.skeletonFiles} />
        </div>
    </div>
);
