/**
 * @module board/components/TaskSplitSection
 * @description UI-секция для запуска и подтверждения разделения задачи на несколько карточек.
 */

import {
    Alert,
    Box,
    CircularProgress,
    TextField,
    Typography,
} from '@mui/material';
import CallSplitIcon from '@mui/icons-material/CallSplit';
import CheckIcon from '@mui/icons-material/Check';
import CloseIcon from '@mui/icons-material/Close';
import { TaskSplitDraft } from '../types/board';
import { Button } from '../../../components/button/views/button';
import { CancelButton, INPUT_SX, PrimaryButton } from '../../../components/modals';
import { TaskDetailSectionHeader } from './TaskDetailSectionHeader';
import sharedStyles from './task-detail-shared.module.scss';
import styles from './task-split-section.module.scss';

/** Пропсы секции разделения задачи. */
interface TaskSplitSectionProps {
    /** Текущее описание задачи из формы. */
    description: string;
    /** Подготовленные части после ответа сервиса. */
    splitDrafts: TaskSplitDraft[];
    /** Флаг активного запроса к split-сервису. */
    splitLoading: boolean;
    /** Флаг применения финального разделения. */
    splitApplying: boolean;
    /** Текст ошибки разделения или валидации. */
    splitError: string | null;
    /** Есть ли готовый результат разделения. */
    hasSplitDrafts: boolean;
    /** Общая блокировка секции во время сохранения/подтверждения. */
    disabled?: boolean;
    /** Запускает разделение текущего описания. */
    onRequestSplit: () => Promise<void>;
    /** Отклоняет текущий результат разделения. */
    onRejectSplit: () => void;
    /** Подтверждает и применяет разделение. */
    onApplySplit: () => Promise<void>;
    /** Обновляет выбранное поле одного из черновиков. */
    onUpdateSplitDraft: (draftId: string, field: 'title' | 'description', value: string) => void;
}

/**
 * Отображает секцию интеграции с сервисом разделения задачи.
 * @param props - Пропсы секции
 * @returns JSX блока разделения задачи
 */
export function TaskSplitSection({
    description,
    splitDrafts,
    splitLoading,
    splitApplying,
    splitError,
    hasSplitDrafts,
    disabled = false,
    onRequestSplit,
    onRejectSplit,
    onApplySplit,
    onUpdateSplitDraft,
}: TaskSplitSectionProps) {
    const splitDisabled = disabled || splitLoading || splitApplying;
    const canStartSplit = description.trim().length > 0;

    return (
        <Box>
            <TaskDetailSectionHeader
                icon={<CallSplitIcon />}
                title="Разделение задачи"
            />

            <Typography variant="body2" className={styles.description}>
                Сервис разделяет только описание задачи. Заголовки для новых карточек можно поправить вручную перед подтверждением.
            </Typography>

            {!canStartSplit && (
                <Alert severity="info" className={`${sharedStyles.infoAlert} ${styles.infoAlert}`}>
                    Добавьте описание задачи, чтобы сервис смог разделить её на части.
                </Alert>
            )}

            {splitError && (
                <Alert severity="error" className={`${sharedStyles.errorAlert} ${styles.infoAlert}`}>
                    {splitError}
                </Alert>
            )}

            <Box className={`${styles.actionsRow} ${hasSplitDrafts ? styles.actionsRowWithDrafts : ''}`}>
                <Button
                    themeColor="primary"
                    onClick={() => { void onRequestSplit(); }}
                    disabled={splitDisabled || !canStartSplit}
                    startIcon={splitLoading ? <CircularProgress size={16} color="inherit" /> : <CallSplitIcon />}
                >
                    {splitLoading ? 'Разделяем...' : 'Разделить задачу'}
                </Button>

                {hasSplitDrafts && (
                    <Typography variant="caption" className={styles.actionsHint}>
                        Проверьте предложенные части и подтвердите создание новых карточек.
                    </Typography>
                )}
            </Box>

            {hasSplitDrafts && (
                <Box className={styles.draftList}>
                    {splitDrafts.map((draft, index) => (
                        <Box key={draft.id} className={styles.draftCard}>
                            <Typography variant="subtitle2" className={styles.draftTitle}>
                                Часть {index + 1}
                            </Typography>

                            <TextField
                                label="Название новой задачи"
                                value={draft.title}
                                onChange={(event) => onUpdateSplitDraft(draft.id, 'title', event.target.value)}
                                disabled={splitDisabled}
                                fullWidth
                                sx={INPUT_SX}
                            />

                            <TextField
                                label="Описание новой задачи"
                                value={draft.description}
                                onChange={(event) => onUpdateSplitDraft(draft.id, 'description', event.target.value)}
                                disabled={splitDisabled}
                                fullWidth
                                multiline
                                rows={3}
                                sx={INPUT_SX}
                            />
                        </Box>
                    ))}

                    <Box className={styles.footerActions}>
                        <CancelButton
                            onClick={onRejectSplit}
                            disabled={splitDisabled}
                            startIcon={<CloseIcon />}
                        >
                            Отклонить
                        </CancelButton>

                        <PrimaryButton
                            onClick={() => { void onApplySplit(); }}
                            disabled={splitDisabled}
                            startIcon={splitApplying ? <CircularProgress size={16} color="inherit" /> : <CheckIcon />}
                        >
                            {splitApplying ? 'Применяем...' : 'Принять разделение'}
                        </PrimaryButton>
                    </Box>
                </Box>
            )}
        </Box>
    );
}
