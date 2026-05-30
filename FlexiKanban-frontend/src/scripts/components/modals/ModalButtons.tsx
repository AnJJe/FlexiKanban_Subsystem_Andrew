/**
 * @module ModalButtons
 * @description Переиспользуемые кнопки для модальных окон.
 * Обеспечивают единый стиль и поведение кнопок во всех диалогах приложения.
 */
import React from 'react';
import { Button } from '../../components/button/views/button';
import { ButtonProps } from '../../components/button/types/button';

/** Пропсы кнопки модального окна (с поддержкой состояния загрузки) */
interface ModalButtonProps extends Omit<ButtonProps, 'variant'> {
    loading?: boolean;
}

/** Кнопка «Отмена» — закрывает модальное окно без сохранения */
export const CancelButton: React.FC<ModalButtonProps> = ({
    children = 'Отмена',
    disabled,
    onClick,
    ...props
}) => (
    <Button
        onClick={onClick}
        disabled={disabled}
        themeColor="cancel"
        {...props}
    >
        {children}
    </Button>
);

/** Основная кнопка действия — используется для создания, сохранения, отправки */
export const PrimaryButton: React.FC<ModalButtonProps> = ({
    children,
    disabled,
    loading,
    onClick,
    ...props
}) => (
    <Button
        onClick={onClick}
        themeColor="primary"
        disabled={disabled || loading}
        {...props}
    >
        {children}
    </Button>
);

/** Кнопка удаления — используется для деструктивных действий */
export const DeleteButton: React.FC<ModalButtonProps> = ({
    children = 'Удалить',
    disabled,
    loading,
    onClick,
    startIcon,
    ...props
}) => (
    <Button
        onClick={onClick}
        themeColor="delete"
        disabled={disabled || loading}
        startIcon={startIcon}
        {...props}
    >
        {children}
    </Button>
);

/** Кнопка «Закрыть» — альтернатива «Отмена» для информационных модальных окон без действий */
export const CloseButton: React.FC<ModalButtonProps> = ({
    children = 'Закрыть',
    disabled,
    onClick,
    ...props
}) => (
    <Button
        onClick={onClick}
        disabled={disabled}
        themeColor="cancel"
        {...props}
    >
        {children}
    </Button>
);
