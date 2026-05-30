/**
 * @module board/components/TaskDetailSubprojectSection
 * @description Секция работы с подпроектом в модалке задачи.
 */

import { Box, Tooltip, Typography } from '@mui/material';
import AccountTreeIcon from '@mui/icons-material/AccountTree';
import OpenInNewIcon from '@mui/icons-material/OpenInNew';
import { Button } from '../../../components/button/views/button';
import { TaskDetailSectionHeader } from './TaskDetailSectionHeader';
import styles from './task-detail-modal.module.scss';

/** Пропсы секции подпроекта. */
interface TaskDetailSubprojectSectionProps {
    /** Идентификатор подпроекта, если он уже создан. */
    subProjectId?: string;
    /** Флаг общей блокировки действий формы. */
    disabled?: boolean;
    /** Коллбэк перехода в подпроект. */
    onNavigateToSubProject?: (subProjectId: string) => void;
    /** Коллбэк открытия модалки создания подпроекта. */
    onCreateSubProject: () => void;
}

/**
 * Отрисовывает секцию подпроекта.
 * @param props - Состояние подпроекта и обработчики действий
 * @returns JSX секции подпроекта
 */
export function TaskDetailSubprojectSection({
    subProjectId,
    disabled = false,
    onNavigateToSubProject,
    onCreateSubProject,
}: TaskDetailSubprojectSectionProps) {
    return (
        <Box>
            <TaskDetailSectionHeader
                icon={<AccountTreeIcon />}
                title="Подпроект"
            />

            {subProjectId ? (
                <Box className={styles.subprojectRow}>
                    <Typography variant="body2" className={styles.subprojectText}>
                        Подпроект создан
                    </Typography>

                    <Tooltip title="Открыть подпроект">
                        <span>
                            <Button
                                onClick={() => onNavigateToSubProject?.(subProjectId)}
                                themeColor="primary"
                                startIcon={<OpenInNewIcon className={styles.buttonIcon} />}
                                size="small"
                            >
                                Открыть подпроект
                            </Button>
                        </span>
                    </Tooltip>
                </Box>
            ) : (
                <Box className={styles.subprojectRow}>
                    <Typography variant="body2" className={styles.subprojectText}>
                        Создайте подпроект для декомпозиции задачи
                    </Typography>

                    <Button
                        onClick={onCreateSubProject}
                        themeColor="primary"
                        startIcon={<AccountTreeIcon className={styles.buttonIcon} />}
                        size="small"
                        disabled={disabled}
                    >
                        Создать подпроект
                    </Button>
                </Box>
            )}
        </Box>
    );
}
