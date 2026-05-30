/**
 * @module board/components/TaskDetailLinksSection
 * @description Секция связей и ссылок задачи.
 */

import Autocomplete from '@mui/material/Autocomplete';
import { Box, Chip, TextField } from '@mui/material';
import LinkIcon from '@mui/icons-material/Link';
import { INPUT_SX } from '../../../components/modals';
import { TaskDetailSectionHeader } from './TaskDetailSectionHeader';
import sharedStyles from './task-detail-shared.module.scss';
import styles from './task-detail-modal.module.scss';
import type { ParentTaskOption } from './task-detail-modal.utils';

/** Пропсы секции связей и ресурсов. */
interface TaskDetailLinksSectionProps {
    /** Доступные задачи для выбора родителей. */
    parentTaskOptions: ParentTaskOption[];
    /** Выбранные родительские задачи. */
    selectedParentTaskOptions: ParentTaskOption[];
    /** Обработчик обновления родительских задач. */
    onParentTaskIdsChange: (value: ParentTaskOption[]) => void;
    /** Доступные ссылки из текущей доски. */
    availableLinkOptions: string[];
    /** Выбранные ссылки задачи. */
    links: string[];
    /** Обработчик обновления ссылок. */
    onLinksChange: (value: string[]) => void;
    /** Нормализует ссылку для `href`. */
    normalizeTaskLinkHref: (value: string) => string;
    /** Форматирует подпись родительской задачи. */
    formatParentTaskOptionLabel: (option: ParentTaskOption) => string;
}

/**
 * Отрисовывает секцию связей и внешних ресурсов задачи.
 * @param props - Опции связей, ссылки и обработчики формы
 * @returns JSX секции связей
 */
export function TaskDetailLinksSection({
    parentTaskOptions,
    selectedParentTaskOptions,
    onParentTaskIdsChange,
    availableLinkOptions,
    links,
    onLinksChange,
    normalizeTaskLinkHref,
    formatParentTaskOptionLabel,
}: TaskDetailLinksSectionProps) {
    return (
        <Box>
            <TaskDetailSectionHeader
                icon={<LinkIcon />}
                title="Связи и ресурсы"
            />

            <Box className={styles.linksGrid}>
                <Autocomplete<ParentTaskOption, true, false, false>
                    multiple
                    options={parentTaskOptions}
                    value={selectedParentTaskOptions}
                    getOptionLabel={(option) => option.title}
                    isOptionEqualToValue={(option, value) => option.id === value.id}
                    onChange={(_, value) => onParentTaskIdsChange(value)}
                    noOptionsText="Нет вариантов"
                    openText=""
                    closeText=""
                    clearText="Очистить"
                    className={sharedStyles.autocomplete}
                    renderTags={(value, getTagProps) =>
                        value.map((option, index) => (
                            <Chip
                                label={formatParentTaskOptionLabel(option)}
                                size="small"
                                {...getTagProps({ index })}
                                className={sharedStyles.selectionChip}
                            />
                        ))
                    }
                    renderInput={(params) => (
                        <TextField
                            {...params}
                            label="Связанные родительские задачи"
                            placeholder="Выберите задачи"
                            helperText="Нужно, если карточка зависит от другой задачи"
                            sx={INPUT_SX}
                        />
                    )}
                    slotProps={{
                        paper: { className: sharedStyles.dropdownPaper },
                    }}
                />

                <Autocomplete<string, true, false, true>
                    multiple
                    freeSolo
                    filterSelectedOptions
                    open={false}
                    forcePopupIcon={false}
                    options={availableLinkOptions}
                    value={links}
                    onChange={(_, value) => onLinksChange(value)}
                    className={sharedStyles.autocomplete}
                    renderInput={(params) => (
                        <TextField
                            {...params}
                            label="Ссылки"
                            placeholder="https://..."
                            helperText="Введите URL полностью (со схемой https://)"
                            sx={INPUT_SX}
                        />
                    )}
                    slotProps={{
                        chip: { size: 'small', className: sharedStyles.selectionChip },
                        paper: { className: sharedStyles.dropdownPaper },
                    }}
                />

                {links.length > 0 && (
                    <Box className={styles.linkList}>
                        {links.map((link, index) => (
                            <Box
                                key={`${link}-${index}`}
                                component="a"
                                href={normalizeTaskLinkHref(link)}
                                target="_blank"
                                rel="noreferrer"
                                className={styles.linkItem}
                            >
                                {link}
                            </Box>
                        ))}
                    </Box>
                )}
            </Box>
        </Box>
    );
}
