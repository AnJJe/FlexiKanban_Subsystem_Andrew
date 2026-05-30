/**
 * @module board/components/TaskDetailBasicSection
 * @description Базовая секция формы редактирования задачи.
 */

import {
    Box,
    Checkbox,
    Chip,
    FormControl,
    FormControlLabel,
    InputLabel,
    MenuItem,
    Select,
    TextField,
    Typography,
} from '@mui/material';
import {
    INPUT_SX,
    LABEL_SX,
    SELECT_MENU_PROPS,
    SELECT_SX,
} from '../../../components/modals';
import sharedStyles from './task-detail-shared.module.scss';
import styles from './task-detail-modal.module.scss';

/** Пропсы базовой секции формы задачи. */
interface TaskDetailBasicSectionProps {
    /** Заголовок задачи. */
    title: string;
    /** Обработчик обновления заголовка. */
    onTitleChange: (value: string) => void;
    /** Описание задачи. */
    description: string;
    /** Обработчик обновления описания. */
    onDescriptionChange: (value: string) => void;
    /** Внутренний комментарий команды. */
    comment: string;
    /** Обработчик обновления комментария. */
    onCommentChange: (value: string) => void;
    /** Приоритет задачи. */
    priority: string;
    /** Обработчик обновления приоритета. */
    onPriorityChange: (value: string) => void;
    /** Сложность задачи. */
    difficulty: string;
    /** Обработчик обновления сложности. */
    onDifficultyChange: (value: string) => void;
    /** Дата начала. */
    startDate: string;
    /** Обработчик обновления даты начала. */
    onStartDateChange: (value: string) => void;
    /** Дедлайн задачи. */
    endDate: string;
    /** Обработчик обновления дедлайна. */
    onEndDateChange: (value: string) => void;
    /** Цветовой индикатор задачи. */
    colorIndication: string;
    /** Обработчик обновления цветового индикатора. */
    onColorIndicationChange: (value: string) => void;
    /** Флаг завершённой задачи. */
    done: boolean;
    /** Обработчик обновления завершённости. */
    onDoneChange: (value: boolean) => void;
    /** Флаг избранного. */
    favorite: boolean;
    /** Обработчик обновления избранного. */
    onFavoriteChange: (value: boolean) => void;
}

/**
 * Отрисовывает базовые редактируемые поля задачи.
 * @param props - Состояние формы и обработчики изменений
 * @returns JSX базовой секции
 */
export function TaskDetailBasicSection({
    title,
    onTitleChange,
    description,
    onDescriptionChange,
    comment,
    onCommentChange,
    priority,
    onPriorityChange,
    difficulty,
    onDifficultyChange,
    startDate,
    onStartDateChange,
    endDate,
    onEndDateChange,
    colorIndication,
    onColorIndicationChange,
    done,
    onDoneChange,
    favorite,
    onFavoriteChange,
}: TaskDetailBasicSectionProps) {
    return (
        <>
            <TextField
                label="Название"
                fullWidth
                value={title}
                onChange={(event) => onTitleChange(event.target.value)}
                sx={INPUT_SX}
            />

            <TextField
                label="Описание"
                fullWidth
                multiline
                rows={3}
                value={description}
                onChange={(event) => onDescriptionChange(event.target.value)}
                sx={INPUT_SX}
            />

            <TextField
                label="Комментарий"
                fullWidth
                multiline
                rows={3}
                value={comment}
                onChange={(event) => onCommentChange(event.target.value)}
                helperText="Внутренняя заметка по задаче для команды"
                sx={INPUT_SX}
            />

            <Box className={styles.formRow}>
                <FormControl fullWidth>
                    <InputLabel sx={LABEL_SX}>Приоритет</InputLabel>
                    <Select
                        value={priority}
                        onChange={(event) => onPriorityChange(event.target.value)}
                        label="Приоритет"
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

                <FormControl fullWidth>
                    <InputLabel sx={LABEL_SX}>Сложность</InputLabel>
                    <Select
                        value={difficulty}
                        onChange={(event) => onDifficultyChange(event.target.value)}
                        label="Сложность"
                        sx={SELECT_SX}
                        MenuProps={SELECT_MENU_PROPS}
                    >
                        <MenuItem value="easy">Лёгкая</MenuItem>
                        <MenuItem value="medium">Средняя</MenuItem>
                        <MenuItem value="hard">Сложная</MenuItem>
                    </Select>
                </FormControl>
            </Box>

            <Box className={styles.formRow}>
                <TextField
                    label="Дата начала"
                    type="date"
                    fullWidth
                    value={startDate}
                    onChange={(event) => onStartDateChange(event.target.value)}
                    InputLabelProps={{ shrink: true }}
                    sx={INPUT_SX}
                />

                <TextField
                    label="Дедлайн"
                    type="date"
                    fullWidth
                    value={endDate}
                    onChange={(event) => onEndDateChange(event.target.value)}
                    InputLabelProps={{ shrink: true }}
                    sx={INPUT_SX}
                />
            </Box>

            <TextField
                label="Цвет индикатора"
                type="color"
                value={colorIndication || '#6366f1'}
                onChange={(event) => onColorIndicationChange(event.target.value)}
                sx={{
                    ...INPUT_SX,
                    width: 140,
                    '& input': {
                        cursor: 'pointer',
                        height: 40,
                        padding: '8px',
                    },
                    '& input::-webkit-color-swatch-wrapper': {
                        padding: 0,
                    },
                    '& input::-webkit-color-swatch': {
                        border: 'none',
                        borderRadius: '8px',
                    },
                    '& input::-moz-color-swatch': {
                        border: 'none',
                        borderRadius: '8px',
                    },
                }}
                InputLabelProps={{ shrink: true }}
            />

            <Box className={styles.flagsRow}>
                <FormControlLabel
                    className={styles.checkboxSuccess}
                    control={
                        <Checkbox
                            checked={done}
                            onChange={(event) => onDoneChange(event.target.checked)}
                        />
                    }
                    label={
                        <Typography component="span" className={sharedStyles.textPrimary}>
                            Выполнено
                        </Typography>
                    }
                />

                <FormControlLabel
                    className={styles.checkboxAccent}
                    control={
                        <Checkbox
                            checked={favorite}
                            onChange={(event) => onFavoriteChange(event.target.checked)}
                        />
                    }
                    label={
                        <Typography component="span" className={sharedStyles.textPrimary}>
                            В избранном
                        </Typography>
                    }
                />
            </Box>
        </>
    );
}
