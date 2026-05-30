/**
 * @module components/button/views/button
 * @description Общая кнопка проекта поверх MUI Button.
 * Проксирует ref до базового элемента, чтобы корректно работать с Tooltip и другими MUI-компонентами.
 */
import React from 'react';
import { Button as MuiButton } from '@mui/material';
import { ButtonProps, AuthButtonProps } from "../types/button";
import styles from "./button.module.scss";

/**
 * Отрисовывает стилизованную кнопку проекта поверх MUI Button.
 * @param props - Пропсы кнопки, включая состояние загрузки и кастомную тему
 * @param ref - Ref до базового DOM-элемента кнопки
 * @returns JSX-элемент кнопки
 */
export const Button = React.forwardRef<HTMLButtonElement, ButtonProps>(({
    loading,
    children,
    className,
    variant = 'contained',
    themeColor = 'primary',
    disabled,
    ...props
}, ref) => {
    const baseClasses = [styles.btn];

    if (themeColor === 'cancel') {
        baseClasses.push(styles['btn--custom-cancel']);
    } else if (themeColor === 'delete') {
        baseClasses.push(styles['btn--custom-delete']);
    } else {
        if (variant === 'contained') {
            baseClasses.push(styles['btn--contained']);
        } else if (variant === 'outlined') {
            baseClasses.push(styles['btn--outlined']);
        } else if (variant === 'text') {
            baseClasses.push(styles['btn--text']);
        }
    }

    if (className) {
        baseClasses.push(className);
    }

    return (
        <MuiButton
            ref={ref}
            className={baseClasses.join(' ')}
            variant={variant}
            disabled={disabled || loading}
            disableElevation
            disableRipple
            {...props}
        >
            {loading ? 'Загрузка...' : children}
        </MuiButton>
    );
});

Button.displayName = 'Button';

/**
 * Возвращает устаревший алиас общей кнопки для обратной совместимости.
 * @param props - Пропсы кнопки
 * @param ref - Ref до базового DOM-элемента кнопки
 * @returns JSX-элемент общей кнопки
 */
export const AuthButton = React.forwardRef<HTMLButtonElement, AuthButtonProps>((props, ref) => (
    <Button ref={ref} {...props} />
));

AuthButton.displayName = 'AuthButton';
