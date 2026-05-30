/**
 * @module board/components/CreateSubProjectModal
 * @description Модальное окно создания подпроекта для выбранной задачи.
 */

import { useEffect, useState } from 'react';
import { Box, TextField, Typography } from '@mui/material';
import AccountTreeIcon from '@mui/icons-material/AccountTree';
import {
    BaseModal,
    CancelButton,
    INPUT_SX,
    PrimaryButton,
} from '../../../components/modals';
import styles from './create-subproject-modal.module.scss';

/** Пропсы модалки создания подпроекта. */
interface CreateSubProjectModalProps {
    /** Флаг открытия модального окна. */
    open: boolean;
    /** Заголовок исходной задачи. */
    taskTitle: string;
    /** Закрывает модальное окно. */
    onClose: () => void;
    /** Создает подпроект с указанным названием. */
    onConfirm: (title: string) => Promise<void>;
}

/**
 * Отрисовывает модалку создания подпроекта.
 * @param props - Пропсы модалки
 * @returns JSX модалки создания подпроекта
 */
export function CreateSubProjectModal({
    open,
    taskTitle,
    onClose,
    onConfirm,
}: CreateSubProjectModalProps) {
    const [title, setTitle] = useState('');
    const [loading, setLoading] = useState(false);

    /**
     * Очищает draft после закрытия модалки, чтобы при повторном открытии не оставалось прошлое значение.
     */
    useEffect(() => {
        if (!open) {
            setTitle('');
            setLoading(false);
        }
    }, [open]);

    /**
     * Создает подпроект и очищает форму только после успешного ответа.
     */
    const handleConfirm = async () => {
        if (loading) {
            return;
        }

        setLoading(true);
        try {
            await onConfirm(title.trim() || taskTitle);
            onClose();
        } catch {
            // Ошибка обрабатывается выше
        } finally {
            setLoading(false);
        }
    };

    return (
        <BaseModal
            open={open}
            onClose={onClose}
            title="Создать подпроект"
            maxWidth="xs"
            showCloseIcon
            compactActions
            contentSx={{ gap: 2 }}
            contentClassName={styles.content}
            actions={
                <>
                    <CancelButton onClick={onClose} disabled={loading} />
                    <PrimaryButton
                        onClick={() => { void handleConfirm(); }}
                        disabled={loading}
                        loading={loading}
                    >
                        {loading ? 'Создание...' : 'Создать'}
                    </PrimaryButton>
                </>
            }
        >
            <Box className={styles.intro}>
                <AccountTreeIcon className={styles.introIcon} />
                <Typography variant="body2" className={styles.introText}>
                    Будет создан подпроект с собственной доской для задачи «{taskTitle}».
                    Вы сможете перейти на неё в любой момент.
                </Typography>
            </Box>

            <TextField
                label="Название подпроекта"
                fullWidth
                value={title}
                onChange={(e) => setTitle(e.target.value)}
                placeholder={taskTitle}
                disabled={loading}
                onKeyDown={(e) => { if (e.key === 'Enter') void handleConfirm(); }}
                sx={INPUT_SX}
                helperText="Оставьте пустым, чтобы использовать название задачи"
            />
        </BaseModal>
    );
}
