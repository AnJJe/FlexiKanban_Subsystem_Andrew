/**
 * @module board/components/TaskDetailInfoSection
 * @description Информационная секция модалки задачи с метаданными, путём и предупреждениями.
 */

import { Alert, Box, Chip, Typography } from '@mui/material';
import InfoOutlinedIcon from '@mui/icons-material/InfoOutlined';
import { KanbanTask, TaskAlert, TaskPathNode } from '../types/board';
import { TaskDetailSectionHeader } from './TaskDetailSectionHeader';
import sharedStyles from './task-detail-shared.module.scss';
import styles from './task-detail-modal.module.scss';

/** Пропсы информационной секции задачи. */
interface TaskDetailInfoSectionProps {
    /** Текущая задача. */
    task: KanbanTask;
    /** Путь к задаче. */
    taskPath: TaskPathNode[];
    /** Предупреждения бэкенда по задаче. */
    taskAlerts: TaskAlert[];
    /** Количество прикреплённых файлов. */
    taskFilesCount: number;
    /** Форматирует человекочитаемую дату. */
    formatTimestamp: (value?: string) => string;
    /** Форматирует breadcrumb-узел пути. */
    formatPathNodeLabel: (node: TaskPathNode) => string;
    /** Возвращает заголовок предупреждения. */
    getTaskAlertTitle: (alert: TaskAlert) => string;
    /** Разрешает подпись связанной родительской задачи. */
    resolveParentTaskTitle: (taskId: string) => string;
}

/**
 * Отрисовывает информационную секцию модалки задачи.
 * @param props - Метаданные задачи и функции форматирования
 * @returns JSX секции либо `null`, если показывать нечего
 */
export function TaskDetailInfoSection({
    task,
    taskPath,
    taskAlerts,
    taskFilesCount,
    formatTimestamp,
    formatPathNodeLabel,
    getTaskAlertTitle,
    resolveParentTaskTitle,
}: TaskDetailInfoSectionProps) {
    const hasContent = (
        taskPath.length > 0
        || taskAlerts.length > 0
        || Boolean(task.created_at)
        || Boolean(task.updated_at)
        || taskFilesCount > 0
    );

    if (!hasContent) {
        return null;
    }

    return (
        <Box>
            <TaskDetailSectionHeader
                icon={<InfoOutlinedIcon />}
                title="Информация"
            />

            <Box className={styles.infoGrid}>
                {(task.created_at || task.updated_at) && (
                    <Box className={sharedStyles.detailCard}>
                        {task.created_at && (
                            <Box sx={{ mb: task.updated_at ? 1 : 0 }}>
                                <Typography variant="caption" className={styles.infoLabel}>
                                    Создана
                                </Typography>
                                <Typography variant="body2" className={styles.infoValue}>
                                    {formatTimestamp(task.created_at)}
                                </Typography>
                            </Box>
                        )}

                        {task.updated_at && (
                            <Box>
                                <Typography variant="caption" className={styles.infoLabel}>
                                    Обновлена
                                </Typography>
                                <Typography variant="body2" className={styles.infoValue}>
                                    {formatTimestamp(task.updated_at)}
                                </Typography>
                            </Box>
                        )}
                    </Box>
                )}

                {taskFilesCount > 0 && (
                    <Box className={sharedStyles.detailCard}>
                        <Typography variant="caption" className={styles.infoLabel}>
                            Файлы
                        </Typography>
                        <Typography variant="body2" className={styles.infoValue}>
                            Прикреплено: {taskFilesCount}
                        </Typography>
                    </Box>
                )}
            </Box>

            {taskPath.length > 0 && (
                <Box className={`${sharedStyles.detailCard} ${styles.pathCard}`}>
                    <Typography variant="caption" className={styles.infoLabelSpaced}>
                        Путь к задаче
                    </Typography>

                    <Box className={styles.pathList}>
                        {taskPath.map((node, index) => (
                            <Chip
                                key={`${node.kind ?? 'node'}-${node.id ?? index}`}
                                label={formatPathNodeLabel(node)}
                                size="small"
                                className={styles.pathChip}
                            />
                        ))}
                    </Box>
                </Box>
            )}

            {taskAlerts.length > 0 && (
                <Box className={styles.alertList}>
                    {taskAlerts.map((alert, index) => {
                        const relatedTaskTitle = alert.parent_task_id
                            ? resolveParentTaskTitle(alert.parent_task_id)
                            : null;

                        return (
                            <Alert
                                key={`${alert.type ?? 'alert'}-${alert.parent_task_id ?? index}`}
                                severity="warning"
                                className={sharedStyles.warningAlert}
                            >
                                <Typography variant="subtitle2" className={styles.alertTitle}>
                                    {getTaskAlertTitle(alert)}
                                </Typography>
                                <Typography variant="body2" className={sharedStyles.textMuted}>
                                    {alert.message || 'Сервер вернул предупреждение без текста.'}
                                </Typography>
                                {relatedTaskTitle && (
                                    <Typography variant="caption" className={sharedStyles.textMuted}>
                                        Связано с задачей: {relatedTaskTitle}
                                    </Typography>
                                )}
                            </Alert>
                        );
                    })}
                </Box>
            )}
        </Box>
    );
}
