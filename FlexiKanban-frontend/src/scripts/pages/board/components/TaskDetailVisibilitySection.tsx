/**
 * @module board/components/TaskDetailVisibilitySection
 * @description Секция настройки видимости задачи.
 */

import Autocomplete from '@mui/material/Autocomplete';
import { Box, TextField } from '@mui/material';
import VisibilityOutlinedIcon from '@mui/icons-material/VisibilityOutlined';
import { INPUT_SX } from '../../../components/modals';
import { TaskDetailSectionHeader } from './TaskDetailSectionHeader';
import sharedStyles from './task-detail-shared.module.scss';

/** Пропсы секции видимости. */
interface TaskDetailVisibilitySectionProps {
    /** Доступные варианты ролей. */
    availableRoleOptions: string[];
    /** Текущие роли видимости. */
    visibleRoles: string[];
    /** Обработчик обновления ролей. */
    onVisibleRolesChange: (value: string[]) => void;
}

/**
 * Отрисовывает секцию видимости задачи.
 * @param props - Текущие роли и обработчик изменений
 * @returns JSX секции видимости
 */
export function TaskDetailVisibilitySection({
    availableRoleOptions,
    visibleRoles,
    onVisibleRolesChange,
}: TaskDetailVisibilitySectionProps) {
    return (
        <Box>
            <TaskDetailSectionHeader
                icon={<VisibilityOutlinedIcon />}
                title="Видимость"
            />

            <Autocomplete<string, true, false, true>
                multiple
                freeSolo
                filterSelectedOptions
                open={false}
                forcePopupIcon={false}
                options={availableRoleOptions}
                value={visibleRoles}
                onChange={(_, value) => onVisibleRolesChange(value)}
                className={sharedStyles.autocomplete}
                renderInput={(params) => (
                    <TextField
                        {...params}
                        label="Кому видна задача"
                        placeholder="Например: manager"
                        helperText="Оставьте пустым, если задача видна всем участникам"
                        sx={INPUT_SX}
                    />
                )}
                slotProps={{
                    chip: { size: 'small', className: sharedStyles.selectionChip },
                    paper: { className: sharedStyles.dropdownPaper },
                }}
            />
        </Box>
    );
}
