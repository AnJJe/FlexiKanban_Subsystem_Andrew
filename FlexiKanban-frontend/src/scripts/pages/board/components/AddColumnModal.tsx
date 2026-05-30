/**
 * @module board/components/AddColumnModal
 * @description Модальное окно создания новой колонки на доске.
 */

import { useEffect, useState } from 'react';
import { Box, TextField } from '@mui/material';
import {
    BaseModal,
    CancelButton,
    INPUT_SX,
    PrimaryButton,
} from '../../../components/modals';
import styles from './add-column-modal.module.scss';

/** Пропсы модалки создания колонки. */
interface AddColumnModalProps {
    /** Флаг открытия модального окна. */
    open: boolean;
    /** Закрывает модальное окно. */
    onClose: () => void;
    /** Создает новую колонку. */
    onCreate: (data: { title: string; color?: { hex: string } }) => void | Promise<void>;
}

/** Набор предустановленных цветов колонки. */
const PRESET_COLORS = [
    '#6366f1', '#8b5cf6', '#ec4899', '#ef4444',
    '#f59e0b', '#10b981', '#06b6d4', '#3b82f6',
];

/**
 * Отрисовывает модалку создания новой колонки.
 * @param props - Пропсы модалки
 * @returns JSX модалки создания колонки
 */
export function AddColumnModal({ open, onClose, onCreate }: AddColumnModalProps) {
    const [title, setTitle] = useState('');
    const [selectedColor, setSelectedColor] = useState(PRESET_COLORS[0]);
    const [loading, setLoading] = useState(false);

    /**
     * После закрытия модалки сбрасывает введённые данные, так как BaseModal остаётся смонтированным.
     */
    useEffect(() => {
        if (!open) {
            setTitle('');
            setSelectedColor(PRESET_COLORS[0]);
            setLoading(false);
        }
    }, [open]);

    /**
     * Создает колонку и очищает форму только после успешного сохранения.
     */
    const handleSubmit = async () => {
        if (!title.trim() || loading) return;

        setLoading(true);

        try {
            await onCreate({ title: title.trim(), color: { hex: selectedColor } });
        } finally {
            setLoading(false);
        }
    };

    return (
        <BaseModal
            open={open}
            onClose={onClose}
            title="Новая колонка"
            compactActions
            contentSx={{ gap: 2 }}
            contentClassName={styles.content}
            dialogProps={{
                slotProps: {
                    paper: {
                        className: styles.paper,
                    },
                },
            }}
            actions={
                <>
                    <CancelButton onClick={onClose} disabled={loading} />
                    <PrimaryButton
                        onClick={() => { void handleSubmit(); }}
                        disabled={!title.trim() || loading}
                        loading={loading}
                    >
                        Создать
                    </PrimaryButton>
                </>
            }
        >
            <TextField
                autoFocus
                fullWidth
                label="Название"
                value={title}
                onChange={(e) => setTitle(e.target.value)}
                disabled={loading}
                onKeyDown={(e) => { if (e.key === 'Enter') void handleSubmit(); }}
                sx={INPUT_SX}
            />

            <Box>
                <Box className={styles.paletteLabel}>
                    Цвет колонки
                </Box>
                <Box className={styles.palette}>
                    {PRESET_COLORS.map((color) => (
                        <Box
                            key={color}
                            component="button"
                            type="button"
                            aria-label={`Выбрать цвет ${color}`}
                            disabled={loading}
                            onClick={() => setSelectedColor(color)}
                            className={`${styles.swatch} ${selectedColor === color ? styles.swatchSelected : ''}`}
                            sx={{ backgroundColor: color }}
                        />
                    ))}
                </Box>
            </Box>
        </BaseModal>
    );
}
