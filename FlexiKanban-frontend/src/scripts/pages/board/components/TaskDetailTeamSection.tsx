/**
 * @module board/components/TaskDetailTeamSection
 * @description Секция выбора исполнителей и ревьюеров задачи.
 */

import type { HTMLAttributes } from 'react';
import Autocomplete, { createFilterOptions } from '@mui/material/Autocomplete';
import { Alert, Box, Chip, TextField, Typography } from '@mui/material';
import PeopleOutlineIcon from '@mui/icons-material/PeopleOutline';
import { INPUT_SX } from '../../../components/modals';
import { TaskDetailSectionHeader } from './TaskDetailSectionHeader';
import sharedStyles from './task-detail-shared.module.scss';
import styles from './task-detail-modal.module.scss';
import type { TeamMemberOption } from './task-detail-modal.utils';

/** Пропсы секции команды задачи. */
interface TaskDetailTeamSectionProps {
    /** Признак подгрузки расширенных данных задачи. */
    detailTaskLoading: boolean;
    /** Признак загрузки участников проекта. */
    projectUsersLoading: boolean;
    /** Доступные участники проекта. */
    availableOptions: TeamMemberOption[];
    /** Выбранные исполнители. */
    selectedAssigneeOptions: TeamMemberOption[];
    /** Выбранные ревьюеры. */
    selectedReviewerOptions: TeamMemberOption[];
    /** Обработчик изменения исполнителей. */
    onAssigneesChange: (value: TeamMemberOption[]) => void;
    /** Обработчик изменения ревьюеров. */
    onReviewersChange: (value: TeamMemberOption[]) => void;
}

/**
 * Настраивает клиентский поиск по имени, email и UUID участника.
 */
const TEAM_MEMBER_FILTER_OPTIONS = createFilterOptions<TeamMemberOption>({
    stringify: (option) => `${option.label} ${option.email ?? ''} ${option.id}`,
});

/**
 * Отрисовывает локальный вид опции участника проекта.
 * @param props - DOM-пропсы option-элемента
 * @param option - Данные участника
 * @returns JSX одной опции выпадающего списка
 */
function renderTeamMemberOption(
    props: HTMLAttributes<HTMLLIElement>,
    option: TeamMemberOption
) {
    return (
        <li {...props}>
            <Box className={sharedStyles.optionMeta}>
                <Typography variant="body2" className={sharedStyles.optionTitle}>
                    {option.label}
                </Typography>
                {option.email && (
                    <Typography variant="caption" className={sharedStyles.optionCaption}>
                        {option.email}
                    </Typography>
                )}
            </Box>
        </li>
    );
}

/**
 * Отрисовывает секцию команды задачи.
 * @param props - Данные выбранных участников и обработчики формы
 * @returns JSX секции команды
 */
export function TaskDetailTeamSection({
    detailTaskLoading,
    projectUsersLoading,
    availableOptions,
    selectedAssigneeOptions,
    selectedReviewerOptions,
    onAssigneesChange,
    onReviewersChange,
}: TaskDetailTeamSectionProps) {
    return (
        <Box>
            <TaskDetailSectionHeader
                icon={<PeopleOutlineIcon />}
                title="Команда"
            />

            {detailTaskLoading && (
                <Alert severity="info" className={`${sharedStyles.infoAlert} ${styles.loadingAlert}`}>
                    Подгружаем дополнительные данные задачи...
                </Alert>
            )}

            <Box className={styles.teamGrid}>
                <Autocomplete<TeamMemberOption, true, false, false>
                    multiple
                    filterSelectedOptions
                    options={availableOptions}
                    value={selectedAssigneeOptions}
                    loading={projectUsersLoading}
                    filterOptions={TEAM_MEMBER_FILTER_OPTIONS}
                    getOptionLabel={(option) => option.label}
                    isOptionEqualToValue={(option, value) => option.id === value.id}
                    onChange={(_, value) => onAssigneesChange(value)}
                    loadingText="Загружаем участников проекта..."
                    noOptionsText="Нет вариантов"
                    openText=""
                    closeText=""
                    clearText="Очистить"
                    className={sharedStyles.autocomplete}
                    renderTags={(value, getTagProps) =>
                        value.map((option, index) => (
                            <Chip
                                label={option.label}
                                size="small"
                                {...getTagProps({ index })}
                                className={sharedStyles.selectionChip}
                            />
                        ))
                    }
                    renderOption={renderTeamMemberOption}
                    renderInput={(params) => (
                        <TextField
                            {...params}
                            label="Исполнители"
                            placeholder="Выберите участника"
                            helperText="Выберите из существующих участников доски"
                            sx={INPUT_SX}
                        />
                    )}
                    slotProps={{
                        chip: { size: 'small', className: sharedStyles.selectionChip },
                        paper: { className: sharedStyles.dropdownPaper },
                    }}
                />

                <Autocomplete<TeamMemberOption, true, false, false>
                    multiple
                    filterSelectedOptions
                    options={availableOptions}
                    value={selectedReviewerOptions}
                    loading={projectUsersLoading}
                    filterOptions={TEAM_MEMBER_FILTER_OPTIONS}
                    getOptionLabel={(option) => option.label}
                    isOptionEqualToValue={(option, value) => option.id === value.id}
                    onChange={(_, value) => onReviewersChange(value)}
                    loadingText="Загружаем участников проекта..."
                    noOptionsText="Нет вариантов"
                    openText=""
                    closeText=""
                    clearText="Очистить"
                    className={sharedStyles.autocomplete}
                    renderTags={(value, getTagProps) =>
                        value.map((option, index) => (
                            <Chip
                                label={option.label}
                                size="small"
                                {...getTagProps({ index })}
                                className={sharedStyles.selectionChip}
                            />
                        ))
                    }
                    renderOption={renderTeamMemberOption}
                    renderInput={(params) => (
                        <TextField
                            {...params}
                            label="Ревьюеры"
                            placeholder="Выберите ревьюера"
                            helperText="Выберите из существующих ревьюеров доски"
                            sx={INPUT_SX}
                        />
                    )}
                    slotProps={{
                        chip: { size: 'small', className: sharedStyles.selectionChip },
                        paper: { className: sharedStyles.dropdownPaper },
                    }}
                />
            </Box>
        </Box>
    );
}
