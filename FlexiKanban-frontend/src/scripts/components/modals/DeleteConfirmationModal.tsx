/**
 * @module ModalsDeleteconfirmationmodal
 * @description Переиспользуемый компонент или локальный UI-блок приложения.
 */

import React from 'react';
import { Typography, Box } from '@mui/material';
import { BaseModal } from './BaseModal';
import { CancelButton, DeleteButton } from './ModalButtons';

/** Пропсы модального окна подтверждения удаления */
interface DeleteConfirmationModalProps {
    open: boolean;
    onClose: () => void;
    /** Асинхронный обработчик подтверждения удаления */
    onConfirm: () => Promise<void>;
    /** Имя удаляемого элемента для отображения в тексте */
    itemName?: string;
}

/**
 * Компонент DeleteConfirmationModal.
 */
export const DeleteConfirmationModal: React.FC<DeleteConfirmationModalProps> = ({ open, onClose, onConfirm, itemName }) => {
    const [loading, setLoading] = React.useState(false);

    const handleConfirm = async () => {
        setLoading(true);
        try {
            await onConfirm();
            onClose();
        } finally {
            setLoading(false);
        }
    };

    return (
        <BaseModal
            open={open}
            onClose={onClose}
            title="Подтвердить Удаление"
            maxWidth="xs"
            compactActions
            contentSx={{ gap: 0 }}
            actions={
                <>
                    <CancelButton onClick={onClose} disabled={loading} />
                    <DeleteButton
                        onClick={handleConfirm}
                        loading={loading}
                    >
                        {loading ? 'Удаление...' : 'Удалить'}
                    </DeleteButton>
                </>
            }
        >
            <Box>
                <Typography sx={{ color: 'var(--text-color)' }}>
                    Вы уверены, что хотите удалить <strong>{itemName || 'этот элемент'}</strong>? Это действие нельзя отменить.
                </Typography>
            </Box>
        </BaseModal>
    );
};
