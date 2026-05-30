/**
 * @module TypesButton
 * @description Набор типов и интерфейсов соответствующей части приложения.
 */

import { ButtonProps as MuiButtonProps } from '@mui/material';

/**
 * Интерфейс ButtonProps.
 */
export interface ButtonProps extends MuiButtonProps {
    loading?: boolean;
    themeColor?: 'primary' | 'cancel' | 'delete';
}

/**
 * Тип AuthButtonProps.
 */
export type AuthButtonProps = ButtonProps;
