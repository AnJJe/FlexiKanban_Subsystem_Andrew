/**
 * @module ModerationConfirmModal
 * @description Модальное окно подтверждения просмотра изображения, скрытого модерацией.
 */
import { Typography } from '@mui/material';
import { BaseModal, CancelButton, PrimaryButton } from '../modals';

/** Пропсы модального окна подтверждения просмотра изображения. */
interface ModerationConfirmModalProps {
    /** Открыто ли модальное окно. */
    open: boolean;
    /** Закрывает окно без подтверждения. */
    onClose: () => void;
    /** Подтверждает просмотр изображения. */
    onConfirm: () => void;
    /**
     * Кастомный z-index для Dialog.
     * Используется, когда модал должен перекрыть элементы с высоким z-index
     * (например, fixed-панель чата).
     */
    zIndex?: number;
}

/**
 * Показывает пользователю явное подтверждение перед раскрытием модерируемого изображения.
 * @param props - Состояние и обработчики модального окна
 * @returns JSX-разметка модального окна
 */
export const ModerationConfirmModal = ({
    open,
    onClose,
    onConfirm,
    zIndex,
}: ModerationConfirmModalProps) => (
    <BaseModal
        open={open}
        onClose={onClose}
        title="Подтвердите просмотр"
        maxWidth="xs"
        compactActions
        contentSx={{ gap: 0 }}
        dialogProps={zIndex !== undefined ? { sx: { zIndex } } : undefined}
        actions={(
            <>
                <CancelButton onClick={onClose}>
                    Отмена
                </CancelButton>
                <PrimaryButton onClick={onConfirm}>
                    Показать
                </PrimaryButton>
            </>
        )}
    >
        <Typography sx={{ color: 'var(--text-color)' }}>
            Изображение скрыто модерацией. Показать?
        </Typography>
    </BaseModal>
);
