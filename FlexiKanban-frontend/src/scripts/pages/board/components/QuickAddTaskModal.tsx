/**
 * @module board/components/QuickAddTaskModal
 * @description Модальное окно быстрого создания задачи внутри выбранной колонки.
 */

import { useEffect, useState } from 'react';
import {
    Chip,
    FormControl,
    InputLabel,
    MenuItem,
    Select,
    TextField,
} from '@mui/material';
import {
    BaseModal,
    CancelButton,
    INPUT_SX,
    LABEL_SX,
    PrimaryButton,
    SELECT_MENU_PROPS,
    SELECT_SX,
} from '../../../components/modals';
import type { CreateTaskRequest } from '../types/board';

import styles from './quick-add-task-modal.module.scss';

/** Цветовая индикация по умолчанию для задач, созданных через quick add. */
const DEFAULT_TASK_COLOR_INDICATION = '#6366f1';

/** Пропсы модалки быстрого создания задачи. */
interface QuickAddTaskModalProps {
    /** Флаг открытия модального окна. */
    open: boolean;
    /** Идентификатор колонки, куда создаётся задача. */
    columnId: string;
    /** Закрывает модальное окно. */
    onClose: () => void;
    /** Создаёт новую задачу в выбранной колонке. */
    onCreate: (data: CreateTaskRequest) => void | Promise<void>;
}

/**
 * Отрисовывает модалку быстрого создания задачи.
 * @param props - Пропсы модального окна
 * @returns JSX модалки быстрого создания задачи
 */
export function QuickAddTaskModal({
    open,
    columnId,
    onClose,
    onCreate,
}: QuickAddTaskModalProps) {
    const [title, setTitle] = useState('');
    const [description, setDescription] = useState('');
    const [priority, setPriority] = useState('medium');
    const [loading, setLoading] = useState(false);

    /**
     * После закрытия модалки очищает локальное состояние, чтобы quick add всегда открывался с пустой формой.
     */
    useEffect(() => {
        if (!open) {
            setTitle('');
            setDescription('');
            setPriority('medium');
            setLoading(false);
        }
    }, [open]);

    /**
     * Создаёт задачу и закрывает модалку после успешного сохранения.
     */
    const handleCreate = async () => {
        if (!title.trim() || loading) {
            return;
        }

        setLoading(true);

        try {
            await onCreate({
                title: title.trim(),
                column_id: columnId,
                priority,
                description: description.trim() || undefined,
                color_indication: DEFAULT_TASK_COLOR_INDICATION,
            });
            onClose();
        } finally {
            setLoading(false);
        }
    };

    return (
        <BaseModal
            open={open}
            onClose={onClose}
            title="Новая задача"
            compactActions
            contentClassName={styles.content}
            actionsClassName={styles.actions}
            dialogProps={{
                slotProps: {
                    paper: {
                        className: styles.paper,
                    },
                },
            }}
            actions={(
                <>
                    <CancelButton onClick={onClose} disabled={loading}>
                        Отмена
                    </CancelButton>
                    <PrimaryButton
                        onClick={() => { void handleCreate(); }}
                        disabled={!title.trim()}
                        loading={loading}
                    >
                        Создать
                    </PrimaryButton>
                </>
            )}
        >
            <TextField
                autoFocus
                label="Название"
                fullWidth
                value={title}
                onChange={(event) => setTitle(event.target.value)}
                disabled={loading}
                onKeyDown={(event) => {
                    if (event.key === 'Enter' && !event.shiftKey) {
                        void handleCreate();
                    }
                }}
                sx={INPUT_SX}
            />

            <TextField
                label="Описание"
                fullWidth
                multiline
                rows={2}
                value={description}
                onChange={(event) => setDescription(event.target.value)}
                disabled={loading}
                sx={INPUT_SX}
            />

            <FormControl fullWidth>
                <InputLabel sx={LABEL_SX}>Приоритет</InputLabel>
                <Select
                    value={priority}
                    onChange={(event) => setPriority(event.target.value)}
                    label="Приоритет"
                    disabled={loading}
                    sx={SELECT_SX}
                    MenuProps={SELECT_MENU_PROPS}
                >
                    <MenuItem value="critical">
                        <Chip
                            label="Критический"
                            size="small"
                            className={styles.priorityChipCritical}
                        />
                    </MenuItem>
                    <MenuItem value="high">
                        <Chip
                            label="Высокий"
                            size="small"
                            className={styles.priorityChipHigh}
                        />
                    </MenuItem>
                    <MenuItem value="medium">
                        <Chip
                            label="Средний"
                            size="small"
                            className={styles.priorityChipMedium}
                        />
                    </MenuItem>
                    <MenuItem value="low">
                        <Chip
                            label="Низкий"
                            size="small"
                            className={styles.priorityChipLow}
                        />
                    </MenuItem>
                </Select>
            </FormControl>
        </BaseModal>
    );
}
