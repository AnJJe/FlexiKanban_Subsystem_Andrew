/**
 * @module board/components/TaskAnalysisSection
 * @description Секция аналитики задачи с моделями Kano и MoSCoW.
 */

import { useState } from 'react';
import Autocomplete from '@mui/material/Autocomplete';
import {
    Accordion,
    AccordionDetails,
    AccordionSummary,
    Box,
    Checkbox,
    Chip,
    CircularProgress,
    FormControlLabel,
    LinearProgress,
    Slider,
    TextField,
    Tooltip,
    Typography,
} from '@mui/material';
import AnalyticsIcon from '@mui/icons-material/Analytics';
import ExpandMoreIcon from '@mui/icons-material/ExpandMore';
import InfoOutlinedIcon from '@mui/icons-material/InfoOutlined';
import TuneIcon from '@mui/icons-material/Tune';
import {
    KanbanTask,
    TaskAnalysisReport,
    TaskAnalysisSnapshot,
} from '../types/board';
import {
    getKanoStatusLabel,
    getMoscowStatusLabel,
    KANO_OPTIONS,
    MOSCOW_OPTIONS,
} from '../hooks/useTaskAnalysis';
import { DROPDOWN_PAPER_SX, INPUT_SX } from '../../../components/modals';
import sharedStyles from './task-detail-shared.module.scss';
import styles from './task-analysis-section.module.scss';

/** Краткое пояснение каждой Kano-категории для пользователя. */
const KANO_DESCRIPTIONS: Record<string, string> = {
    must_be: 'Базовые ожидания — их отсутствие вызывает недовольство',
    performance: 'Чем лучше реализовано, тем выше удовлетворённость',
    attractive: 'Неожиданная фича, которая вызывает восторг',
    indifferent: 'Пользователям всё равно, есть это или нет',
    reverse: 'Наличие этой функции вызывает недовольство',
    questionable: 'Реакция непонятна, требуется исследование',
};

/** Краткое пояснение каждой MoSCoW-категории для пользователя. */
const MOSCOW_DESCRIPTIONS: Record<string, string> = {
    must_have: 'Без этого продукт не может быть выпущен',
    should_have: 'Важно, но релиз возможен и без этого',
    could_have: 'Желательно, если хватает ресурсов',
    wont_have: 'Осознанно отложено на будущее',
};

/** Цвета для визуализации Kano-категорий. */
const KANO_COLORS: Record<string, string> = {
    must_be: '#ef4444',
    performance: '#f59e0b',
    attractive: '#22c55e',
    indifferent: '#94a3b8',
    reverse: '#f97316',
    questionable: '#a78bfa',
};

/** Цвета для визуализации MoSCoW-категорий. */
const MOSCOW_COLORS: Record<string, string> = {
    must_have: '#ef4444',
    should_have: '#f59e0b',
    could_have: '#3b82f6',
    wont_have: '#94a3b8',
};

/** Отметки на слайдере рейтинга. */
const RATING_MARKS = [
    { value: 0, label: '0' },
    { value: 25, label: '25' },
    { value: 50, label: '50' },
    { value: 75, label: '75' },
    { value: 100, label: '100' },
];

/** Пропсы секции аналитики задачи. */
interface TaskAnalysisSectionProps {
    /** Флаг загрузки отчёта аналитики. */
    analysisLoading: boolean;
    /** Текущий отчёт аналитики. */
    analysisReport: TaskAnalysisReport | null;
    /** Снимок аналитики корневой задачи. */
    rootSnapshot: TaskAnalysisSnapshot | null;
    /** Все задачи доски. */
    allTasks: KanbanTask[];
    /** Включены ли рекурсивные подзадачи. */
    includeSubtasks: boolean;
    /** Обновляет флаг включения подзадач. */
    setIncludeSubtasks: (value: boolean) => void;
    /** Выбранные дополнительные задачи. */
    selectedExtraTasks: KanbanTask[];
    /** Обновляет дополнительные задачи. */
    setSelectedExtraTasks: (tasks: KanbanTask[]) => void;
    /** Доступные дополнительные задачи. */
    availableExtraTasks: KanbanTask[];
    /** Задачи в текущем scope аналитики. */
    scopeTasks: KanbanTask[];
    /** Текущий статус Kano. */
    kanoStatus: string;
    /** Обновляет статус Kano. */
    setKanoStatus: (value: string) => void;
    /** Текущий рейтинг Kano. */
    kanoRating: number | null;
    /** Обновляет рейтинг Kano. */
    setKanoRating: (value: number | null) => void;
    /** Текущий комментарий Kano. */
    kanoComment: string;
    /** Обновляет комментарий Kano. */
    setKanoComment: (value: string) => void;
    /** Текущий статус MoSCoW. */
    moscowStatus: string;
    /** Обновляет статус MoSCoW. */
    setMoscowStatus: (value: string) => void;
    /** Текущий рейтинг MoSCoW. */
    moscowRating: number | null;
    /** Обновляет рейтинг MoSCoW. */
    setMoscowRating: (value: number | null) => void;
    /** Текущий комментарий MoSCoW. */
    moscowComment: string;
    /** Обновляет комментарий MoSCoW. */
    setMoscowComment: (value: string) => void;
}

/** Пропсы карточки одной аналитической модели. */
interface AnalysisCardProps {
    /** Заголовок карточки. */
    title: string;
    /** Подсказка для tooltip. */
    tooltip: string;
    /** Вводное описание модели. */
    intro: string;
    /** Текущий выбранный статус. */
    currentStatus: string;
    /** Цветовая карта статусов. */
    colorMap: Record<string, string>;
    /** Описания статусов. */
    descriptions: Record<string, string>;
    /** Доступные опции модели. */
    options: Array<{ value: string; label: string }>;
    /** Коллбэк переключения статуса. */
    onStatusChange: (value: string) => void;
    /** Текущий рейтинг. */
    rating: number | null;
    /** Коллбэк обновления рейтинга. */
    onRatingChange: (value: number | null) => void;
    /** Комментарий модели. */
    comment: string;
    /** Коллбэк обновления комментария. */
    onCommentChange: (value: string) => void;
    /** Placeholder комментария. */
    commentPlaceholder: string;
    /** Сохранённый статус из бэкенда. */
    savedStatus?: string;
    /** Сохранённый средний рейтинг. */
    savedRatingAverage?: number;
    /** Локализатор статуса. */
    getStatusLabel: (status: string) => string;
}

/** Пропсы сводки по результатам аналитики. */
interface AnalysisSummaryProps {
    /** Отчёт аналитики. */
    report: TaskAnalysisReport;
    /** Все задачи доски для разрешения названий. */
    allTasks: KanbanTask[];
}

/** Пропсы визуализации распределения категорий. */
interface DistributionBarsProps {
    /** Распределение статусов. */
    distribution: Record<string, number>;
    /** Карта цветов статусов. */
    colorMap: Record<string, string>;
    /** Функция получения локализованной подписи. */
    getLabelFn: (status: string) => string;
}

/** Пропсы компактной строки снимка аналитики задачи. */
interface SnapshotRowProps {
    /** Снимок аналитики одной задачи. */
    snapshot: TaskAnalysisSnapshot;
    /** Все задачи доски для разрешения заголовка. */
    allTasks: KanbanTask[];
}

/**
 * Возвращает sx для выбранного статуса в заголовке секции.
 * @param color - Цвет статуса
 * @returns MUI-override для chip
 */
const buildStatusChipSx = (color: string) => ({
    bgcolor: `${color}1a`,
    color,
});

/**
 * Возвращает стили интерактивной chip-кнопки выбора категории.
 * @param isSelected - Признак выбранной категории
 * @param color - Цвет текущей категории
 * @returns MUI-override для chip
 */
const buildCategoryChipSx = (isSelected: boolean, color: string) => ({
    fontWeight: isSelected ? 600 : 400,
    bgcolor: isSelected ? `${color}1a` : 'transparent',
    color: isSelected ? color : 'var(--text-color-2)',
    border: `1.5px solid ${isSelected ? color : 'var(--border-color)'}`,
    '&:hover': {
        bgcolor: `${color}14`,
        borderColor: color,
        color,
    },
});

/**
 * Возвращает стили подсказки выбранной категории.
 * @param color - Цвет выбранной категории
 * @returns MUI-override для блока подсказки
 */
const buildSelectedHintSx = (color: string) => ({
    bgcolor: `${color}0d`,
    borderLeftColor: color,
});

/**
 * Возвращает стили сохранённого статуса из снапшота.
 * @param color - Цвет сохранённой категории
 * @returns MUI-override для chip
 */
const buildSavedChipSx = (color: string) => ({
    bgcolor: `${color}1a`,
    color,
    border: 'none',
});

/**
 * Возвращает стили полоски прогресса с учётом цвета категории.
 * @param color - Цвет категории
 * @returns MUI-override для линейного прогресса
 */
const buildProgressSx = (color: string) => ({
    '& .MuiLinearProgress-bar': {
        bgcolor: color,
    },
});

/**
 * Возвращает стили компактного chip для scope-задачи.
 * @returns MUI-override для chip
 */
const snapshotChipSx = (color: string) => ({
    height: 20,
    fontSize: '0.65rem',
    bgcolor: `${color}1a`,
    color,
    border: 'none',
});

/**
 * Отрисовывает секцию аналитики задачи.
 * @param props - Данные аналитики и обработчики формы
 * @returns JSX секции аналитики
 */
export function TaskAnalysisSection({
    analysisLoading,
    analysisReport,
    rootSnapshot,
    allTasks,
    includeSubtasks,
    setIncludeSubtasks,
    selectedExtraTasks,
    setSelectedExtraTasks,
    availableExtraTasks,
    scopeTasks,
    kanoStatus,
    setKanoStatus,
    kanoRating,
    setKanoRating,
    kanoComment,
    setKanoComment,
    moscowStatus,
    setMoscowStatus,
    moscowRating,
    setMoscowRating,
    moscowComment,
    setMoscowComment,
}: TaskAnalysisSectionProps) {
    const [scopeExpanded, setScopeExpanded] = useState(false);
    const hasKano = Boolean(kanoStatus);
    const hasMoscow = Boolean(moscowStatus);

    return (
        <Box>
            <Box className={styles.sectionHeader}>
                <AnalyticsIcon className={sharedStyles.sectionIcon} />
                <Typography variant="subtitle2" className={styles.headerTitle}>
                    Приоритизация задачи
                </Typography>

                {analysisLoading && (
                    <CircularProgress size={14} className={styles.headerSpinner} />
                )}

                {hasKano && (
                    <Chip
                        label="Kano"
                        size="small"
                        className={styles.statusChip}
                        sx={buildStatusChipSx(KANO_COLORS[kanoStatus] ?? 'var(--accent-color)')}
                    />
                )}

                {hasMoscow && (
                    <Chip
                        label="MoSCoW"
                        size="small"
                        className={styles.statusChip}
                        sx={buildStatusChipSx(MOSCOW_COLORS[moscowStatus] ?? 'var(--accent-color)')}
                    />
                )}
            </Box>

            <Typography variant="body2" className={styles.sectionDescription}>
                Оцените задачу по двум моделям, чтобы определить её ценность и приоритет
            </Typography>

            <AnalysisCard
                title="Модель Кано"
                tooltip="Модель Кано помогает понять, как пользователи воспринимают функции продукта: какие обязательны, какие радуют, а какие безразличны"
                intro="Как пользователи отнесутся к этой функции?"
                currentStatus={kanoStatus}
                colorMap={KANO_COLORS}
                descriptions={KANO_DESCRIPTIONS}
                options={KANO_OPTIONS}
                onStatusChange={setKanoStatus}
                rating={kanoRating}
                onRatingChange={setKanoRating}
                comment={kanoComment}
                onCommentChange={setKanoComment}
                commentPlaceholder="Почему выбрана эта категория?"
                savedStatus={rootSnapshot?.kano?.status}
                savedRatingAverage={rootSnapshot?.kano?.rating_average}
                getStatusLabel={getKanoStatusLabel}
            />

            <AnalysisCard
                title="Модель MoSCoW"
                tooltip="MoSCoW — метод приоритизации: разделяет задачи на обязательные, желательные, возможные и отложенные"
                intro="Насколько эта задача важна для релиза?"
                currentStatus={moscowStatus}
                colorMap={MOSCOW_COLORS}
                descriptions={MOSCOW_DESCRIPTIONS}
                options={MOSCOW_OPTIONS}
                onStatusChange={setMoscowStatus}
                rating={moscowRating}
                onRatingChange={setMoscowRating}
                comment={moscowComment}
                onCommentChange={setMoscowComment}
                commentPlaceholder="Почему задана такая важность?"
                savedStatus={rootSnapshot?.moscow?.status}
                savedRatingAverage={rootSnapshot?.moscow?.rating_average}
                getStatusLabel={getMoscowStatusLabel}
            />

            {analysisReport && (
                <AnalysisSummary
                    report={analysisReport}
                    allTasks={allTasks}
                />
            )}

            <Accordion
                expanded={scopeExpanded}
                onChange={(_, expanded) => setScopeExpanded(expanded)}
                className={styles.accordion}
                disableGutters
            >
                <AccordionSummary
                    expandIcon={<ExpandMoreIcon className={styles.accordionIcon} />}
                    className={styles.accordionSummary}
                >
                    <Box className={styles.settingsLabel}>
                        <TuneIcon className={styles.settingsIcon} />
                        <Typography variant="caption" className={styles.settingsTitle}>
                            Расширенные настройки
                        </Typography>
                        {scopeTasks.length > 1 && (
                            <Chip
                                label={`${scopeTasks.length} задач`}
                                size="small"
                                className={styles.tasksChip}
                                sx={{
                                    bgcolor: 'rgba(var(--accent-color-rgb), 0.1)',
                                    color: 'var(--accent-color)',
                                }}
                            />
                        )}
                    </Box>
                </AccordionSummary>

                <AccordionDetails className={styles.accordionDetails}>
                    <Typography variant="body2" className={styles.accordionText}>
                        Оценка будет применена ко всем задачам в выбранном наборе
                    </Typography>

                    <FormControlLabel
                        className={styles.subtasksCheckbox}
                        control={(
                            <Checkbox
                                checked={includeSubtasks}
                                onChange={(event) => setIncludeSubtasks(event.target.checked)}
                                size="small"
                            />
                        )}
                        label={(
                            <Typography variant="body2" className={styles.checkboxText}>
                                Включить подзадачи
                            </Typography>
                        )}
                    />

                    <Autocomplete
                        multiple
                        options={Array.isArray(availableExtraTasks) ? availableExtraTasks : []}
                        value={Array.isArray(selectedExtraTasks) ? selectedExtraTasks : []}
                        getOptionLabel={(option) => option.title}
                        isOptionEqualToValue={(option, value) => option.id === value.id}
                        onChange={(_, newValue) => setSelectedExtraTasks(newValue)}
                        noOptionsText="Нет вариантов"
                        openText=""
                        closeText=""
                        clearText="Очистить"
                        className={sharedStyles.autocomplete}
                        renderTags={(value, getTagProps) =>
                            value.map((option, index) => (
                                <Chip
                                    label={option.title}
                                    size="small"
                                    {...getTagProps({ index })}
                                    className={styles.scopeTaskChip}
                                />
                            ))
                        }
                        renderInput={(params) => (
                            <TextField
                                {...params}
                                label="Дополнительные задачи"
                                placeholder="Выберите задачи"
                                size="small"
                                sx={INPUT_SX}
                                className={styles.extraTasksField}
                            />
                        )}
                        slotProps={{
                            paper: {
                                sx: {
                                    ...(DROPDOWN_PAPER_SX as Record<string, unknown>),
                                    '& .MuiAutocomplete-option': {
                                        color: 'var(--text-color)',
                                        '&:hover': { background: 'rgba(var(--accent-color-rgb), 0.1)' },
                                    },
                                },
                            },
                        }}
                    />

                    {scopeTasks.length > 1 && (
                        <Box className={styles.scopeTaskList}>
                            <Typography variant="caption" className={styles.scopeTaskLabel}>
                                Задачи в наборе:
                            </Typography>
                            {scopeTasks.map((scopeTask) => (
                                <Chip
                                    key={scopeTask.id}
                                    label={scopeTask.title}
                                    size="small"
                                    className={styles.scopeTaskChip}
                                />
                            ))}
                        </Box>
                    )}
                </AccordionDetails>
            </Accordion>
        </Box>
    );
}

/**
 * Отрисовывает одну карточку аналитической модели.
 * @param props - Данные модели и коллбэки формы
 * @returns JSX карточки аналитики
 */
function AnalysisCard({
    title,
    tooltip,
    intro,
    currentStatus,
    colorMap,
    descriptions,
    options,
    onStatusChange,
    rating,
    onRatingChange,
    comment,
    onCommentChange,
    commentPlaceholder,
    savedStatus,
    savedRatingAverage,
    getStatusLabel,
}: AnalysisCardProps) {
    const currentColor = colorMap[currentStatus] ?? '#94a3b8';

    return (
        <Box className={`${styles.analysisCard} ${styles.cardSpacing}`}>
            <Box className={styles.cardHeader}>
                <Typography variant="subtitle2" className={styles.cardTitle}>
                    {title}
                </Typography>
                <Tooltip title={tooltip} arrow placement="top">
                    <InfoOutlinedIcon className={styles.helpIcon} />
                </Tooltip>
            </Box>

            <Typography variant="caption" className={styles.cardIntro}>
                {intro}
            </Typography>

            <Box className={styles.categoryList}>
                {options.map((option) => (
                    <Tooltip
                        key={option.value}
                        title={descriptions[option.value] ?? ''}
                        arrow
                        placement="top"
                    >
                        <Chip
                            label={option.label}
                            size="small"
                            onClick={() => onStatusChange(currentStatus === option.value ? '' : option.value)}
                            className={styles.categoryChip}
                            sx={buildCategoryChipSx(currentStatus === option.value, colorMap[option.value] ?? '#94a3b8')}
                        />
                    </Tooltip>
                ))}
            </Box>

            {currentStatus && descriptions[currentStatus] && (
                <Typography
                    variant="body2"
                    className={styles.selectedHint}
                    sx={buildSelectedHintSx(currentColor)}
                >
                    {descriptions[currentStatus]}
                </Typography>
            )}

            <Box className={styles.sliderBlock}>
                <Typography variant="caption" className={styles.sliderLabel}>
                    Уверенность в оценке: {rating !== null ? rating : '—'}
                </Typography>
                <Slider
                    value={rating ?? 0}
                    onChange={(_, value) => onRatingChange(value as number)}
                    min={0}
                    max={100}
                    marks={RATING_MARKS}
                    valueLabelDisplay="auto"
                    disabled={!currentStatus}
                    className={styles.slider}
                />
            </Box>

            <TextField
                label="Комментарий"
                fullWidth
                multiline
                rows={2}
                value={comment}
                onChange={(event) => onCommentChange(event.target.value)}
                placeholder={commentPlaceholder}
                disabled={!currentStatus}
                sx={INPUT_SX}
                className={styles.textFieldSpacing}
            />

            {savedStatus && (
                <Box className={styles.savedRow}>
                    <Typography variant="caption" className={styles.savedLabel}>
                        Сохранено:
                    </Typography>
                    <Chip
                        label={getStatusLabel(savedStatus)}
                        size="small"
                        className={styles.statusChip}
                        sx={buildSavedChipSx(colorMap[savedStatus] ?? '#94a3b8')}
                    />
                    {typeof savedRatingAverage === 'number' && (
                        <Typography variant="caption" className={styles.savedLabel}>
                            · рейтинг {Math.round(savedRatingAverage)}
                        </Typography>
                    )}
                </Box>
            )}
        </Box>
    );
}

/**
 * Отрисовывает сводку по аналитике текущего набора задач.
 * @param props - Отчёт аналитики и задачи доски
 * @returns JSX сводки либо `null`
 */
function AnalysisSummary({ report, allTasks }: AnalysisSummaryProps) {
    const kanoDistribution = report.kano_summary?.distribution ?? {};
    const moscowDistribution = report.moscow_summary?.distribution ?? {};
    const hasKanoData = Object.keys(kanoDistribution).length > 0 || (report.kano_summary?.rated_tasks ?? 0) > 0;
    const hasMoscowData = Object.keys(moscowDistribution).length > 0 || (report.moscow_summary?.rated_tasks ?? 0) > 0;
    const hasSnapshots = (report.tasks ?? []).length > 0;

    if (!hasKanoData && !hasMoscowData && !hasSnapshots) {
        return null;
    }

    return (
        <Box className={styles.summarySection}>
            <Typography variant="caption" className={styles.summaryTitle}>
                Сводка по набору
            </Typography>

            <Box className={styles.summaryGrid}>
                {hasKanoData && (
                    <Box className={`${styles.analysisCard} ${styles.summaryCard}`}>
                        <Typography variant="subtitle2" className={styles.summaryCardTitle}>
                            Кано
                        </Typography>
                        <DistributionBars
                            distribution={kanoDistribution}
                            colorMap={KANO_COLORS}
                            getLabelFn={getKanoStatusLabel}
                        />
                        <Box className={styles.summaryFooter}>
                            <Typography variant="caption" className={styles.summaryMeta}>
                                Оценено: {report.kano_summary?.rated_tasks ?? 0}
                            </Typography>
                            {typeof report.kano_summary?.rating_average === 'number' && (
                                <Typography variant="caption" className={styles.summaryMeta}>
                                    Ø {Math.round(report.kano_summary.rating_average)}
                                </Typography>
                            )}
                        </Box>
                    </Box>
                )}

                {hasMoscowData && (
                    <Box className={`${styles.analysisCard} ${styles.summaryCard}`}>
                        <Typography variant="subtitle2" className={styles.summaryCardTitle}>
                            MoSCoW
                        </Typography>
                        <DistributionBars
                            distribution={moscowDistribution}
                            colorMap={MOSCOW_COLORS}
                            getLabelFn={getMoscowStatusLabel}
                        />
                        <Box className={styles.summaryFooter}>
                            <Typography variant="caption" className={styles.summaryMeta}>
                                Оценено: {report.moscow_summary?.rated_tasks ?? 0}
                            </Typography>
                            {typeof report.moscow_summary?.rating_average === 'number' && (
                                <Typography variant="caption" className={styles.summaryMeta}>
                                    Ø {Math.round(report.moscow_summary.rating_average)}
                                </Typography>
                            )}
                        </Box>
                    </Box>
                )}
            </Box>

            {hasSnapshots && (
                <Accordion className={styles.accordion} disableGutters>
                    <AccordionSummary
                        expandIcon={<ExpandMoreIcon className={styles.accordionIcon} />}
                        className={styles.accordionSummary}
                    >
                        <Typography variant="caption" className={styles.settingsTitle}>
                            Детали по задачам ({report.tasks?.length ?? 0})
                        </Typography>
                    </AccordionSummary>
                    <AccordionDetails className={styles.accordionDetails}>
                        <Box className={styles.snapshotList}>
                            {(report.tasks ?? []).map((snapshot) => (
                                <SnapshotRow
                                    key={snapshot.task_id}
                                    snapshot={snapshot}
                                    allTasks={allTasks}
                                />
                            ))}
                        </Box>
                    </AccordionDetails>
                </Accordion>
            )}
        </Box>
    );
}

/**
 * Визуализирует распределение категорий прогресс-барами.
 * @param props - Данные распределения
 * @returns JSX блока распределения либо `null`
 */
function DistributionBars({ distribution, colorMap, getLabelFn }: DistributionBarsProps) {
    const entries = Object.entries(distribution);

    if (entries.length === 0) {
        return null;
    }

    const total = entries.reduce((sum, [, count]) => sum + count, 0);
    if (total === 0) {
        return null;
    }

    return (
        <Box className={styles.distributionList}>
            {entries.map(([status, count]) => (
                <Box key={status} className={styles.distributionItem}>
                    <Box className={styles.distributionHeader}>
                        <Typography variant="caption" className={styles.distributionLabel}>
                            {getLabelFn(status)}
                        </Typography>
                        <Typography variant="caption" className={styles.distributionCount}>
                            {count}
                        </Typography>
                    </Box>
                    <LinearProgress
                        variant="determinate"
                        value={(count / total) * 100}
                        className={styles.progress}
                        sx={buildProgressSx(colorMap[status] ?? '#94a3b8')}
                    />
                </Box>
            ))}
        </Box>
    );
}

/**
 * Отрисовывает компактную строку со снимком аналитики одной задачи.
 * @param props - Снимок задачи и весь список задач доски
 * @returns JSX строки аналитики
 */
function SnapshotRow({ snapshot, allTasks }: SnapshotRowProps) {
    const reportTask = allTasks.find((item) => item.id === snapshot.task_id);

    return (
        <Box className={styles.snapshotRow}>
            <Typography variant="body2" className={styles.snapshotTitle}>
                {reportTask?.title ?? snapshot.task_id}
            </Typography>

            {snapshot.kano?.status && (
                <Chip
                    label={getKanoStatusLabel(snapshot.kano.status)}
                    size="small"
                    sx={snapshotChipSx(KANO_COLORS[snapshot.kano.status] ?? '#94a3b8')}
                />
            )}

            {snapshot.moscow?.status && (
                <Chip
                    label={getMoscowStatusLabel(snapshot.moscow.status)}
                    size="small"
                    sx={snapshotChipSx(MOSCOW_COLORS[snapshot.moscow.status] ?? '#94a3b8')}
                />
            )}
        </Box>
    );
}
