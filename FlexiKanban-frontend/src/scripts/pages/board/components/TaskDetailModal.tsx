/**
 * @module board/components/TaskDetailModal
 * @description Модальное окно детальной информации о задаче.
 * Содержит редактирование полей задачи, файлов, подпроекта и Kano/MoSCoW-аналитики.
 */

import { useEffect, useState } from 'react';
import { Divider } from '@mui/material';
import {
    ApplyTaskSplitPayload,
    KanbanTask,
    UpdateTaskRequest,
} from '../types/board';
import {
    BaseModal,
    CancelButton,
    DeleteButton,
    DeleteConfirmationModal,
    PrimaryButton,
    SplitModalActions,
} from '../../../components/modals';
import { CreateSubProjectModal } from './CreateSubProjectModal';
import { TaskSplitSection } from './TaskSplitSection';
import { useTaskAnalysis } from '../hooks/useTaskAnalysis';
import { TaskAnalysisSection } from './TaskAnalysisSection';
import { useTaskSplit } from '../hooks/useTaskSplit';
import { useToast } from '../../../context/useToast';
import type { UserChatParticipant } from '../../../types/userChat';
import {
    arraysEqual,
    buildAvailableTeamMemberOptions,
    buildParentTaskOption,
    formatDateForInput,
    formatParentTaskOptionLabel,
    formatPathNodeLabel,
    formatTimestamp,
    getTaskAlertTitle,
    normalizeStringList,
    normalizeTaskLinkHref,
    resolveParentTaskOption,
    resolveSelectedTeamMemberOptions,
    serializeDateForRequest,
} from './task-detail-modal.utils';
import { TaskDetailBasicSection } from './TaskDetailBasicSection';
import { TaskDetailInfoSection } from './TaskDetailInfoSection';
import { TaskDetailLinksSection } from './TaskDetailLinksSection';
import { TaskDetailSubprojectSection } from './TaskDetailSubprojectSection';
import { TaskDetailTeamSection } from './TaskDetailTeamSection';
import { TaskDetailVisibilitySection } from './TaskDetailVisibilitySection';
import { TaskFilesPanel } from './TaskFilesPanel';
import styles from './task-detail-modal.module.scss';

/** Пропсы модального окна детальной информации о задаче. */
interface TaskDetailModalProps {
    /** Текущая выбранная задача. */
    task: KanbanTask | null;
    /** Признак догрузки расширенных данных задачи отдельным GET-запросом. */
    detailTaskLoading: boolean;
    /** Все задачи текущей доски. */
    allTasks: KanbanTask[];
    /** Участники проекта для выбора исполнителей и ревьюеров. */
    projectUsers: UserChatParticipant[];
    /** Флаг загрузки участников проекта. */
    projectUsersLoading: boolean;
    /** Флаг открытия модального окна. */
    open: boolean;
    /** Закрывает модальное окно. */
    onClose: () => void;
    /** Сохраняет обновления задачи. */
    onUpdate: (taskId: string, data: UpdateTaskRequest) => Promise<void>;
    /** Удаляет задачу. */
    onDelete: (taskId: string) => Promise<void>;
    /** Подтверждает разделение задачи на части. */
    onSplitTask: (payload: ApplyTaskSplitPayload) => Promise<void>;
    /** Создаёт подпроект из задачи. */
    onCreateSubProject?: (taskId: string, title: string) => Promise<void>;
    /** Открывает уже созданный подпроект. */
    onNavigateToSubProject?: (subProjectId: string) => void;
    /** Идентификатор проекта. */
    projectId: string;
    /** Идентификатор доски. */
    boardId: string;
}

/**
 * Отображает модалку редактирования задачи и связанных с ней секций.
 * @param props - Пропсы модального окна
 * @returns JSX модалки задачи
 */
export function TaskDetailModal({
    task,
    detailTaskLoading,
    allTasks,
    projectUsers,
    projectUsersLoading,
    open,
    onClose,
    onUpdate,
    onDelete,
    onSplitTask,
    onCreateSubProject,
    onNavigateToSubProject,
    projectId,
    boardId,
}: TaskDetailModalProps) {
    const { addToast } = useToast();

    // Основные поля задачи
    const [title, setTitle] = useState('');
    const [description, setDescription] = useState('');
    const [comment, setComment] = useState('');
    const [priority, setPriority] = useState('medium');
    const [difficulty, setDifficulty] = useState('');
    const [done, setDone] = useState(false);
    const [favorite, setFavorite] = useState(false);
    const [startDate, setStartDate] = useState('');
    const [endDate, setEndDate] = useState('');
    const [colorIndication, setColorIndication] = useState('');
    const [assignees, setAssignees] = useState<string[]>([]);
    const [reviewers, setReviewers] = useState<string[]>([]);
    const [links, setLinks] = useState<string[]>([]);
    const [visibleRoles, setVisibleRoles] = useState<string[]>([]);
    const [parentTaskIds, setParentTaskIds] = useState<string[]>([]);
    const [showDeleteConfirm, setShowDeleteConfirm] = useState(false);
    const [saving, setSaving] = useState(false);

    // Состояние подпроекта
    const [showSubProjectModal, setShowSubProjectModal] = useState(false);

    const {
        analysisLoading,
        analysisReport,
        rootSnapshot,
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
        validateAnalysis,
        saveAnalysis,
    } = useTaskAnalysis({
        task,
        allTasks,
        open,
        projectId,
        boardId,
    });

    const {
        splitDrafts,
        splitLoading,
        splitApplying,
        splitError,
        hasSplitDrafts,
        requestSplit,
        rejectSplit,
        updateSplitDraft,
        applySplit,
    } = useTaskSplit({
        task,
        open,
        title,
        description,
        onApplySplit: async (drafts) => {
            if (!task) {
                return;
            }

            const baseUpdate: UpdateTaskRequest = {
                title,
                description,
                comment,
                priority: priority as KanbanTask['priority'],
                difficulty: difficulty || undefined,
                done,
                favorite,
                assignees,
                reviewers,
                links: links.map(normalizeTaskLinkHref),
                visible_for_roles: visibleRoles,
                parent_task_ids: parentTaskIds,
                start_date: serializeDateForRequest(startDate),
                end_date: serializeDateForRequest(endDate),
                color_indication: colorIndication || undefined,
            };

            await onSplitTask({
                sourceTask: task,
                baseUpdate,
                drafts,
            });

            onClose();
        },
    });

    // Синхронизируем поля формы при смене задачи
    useEffect(() => {
        if (!task) {
            return;
        }

        setTitle(task.title || '');
        setDescription(task.description || '');
        setComment(task.comment || '');
        setPriority(task.priority || 'medium');
        setDifficulty(task.difficulty || '');
        setDone(Boolean(task.done));
        setFavorite(Boolean(task.favorite));
        setStartDate(formatDateForInput(task.start_date));
        setEndDate(formatDateForInput(task.end_date));
        setColorIndication(task.color_indication || '');
        setAssignees(normalizeStringList(task.assignees ?? []));
        setReviewers(normalizeStringList(task.reviewers ?? []));
        setLinks(normalizeStringList(task.links ?? []));
        setVisibleRoles(normalizeStringList(task.visible_for_roles ?? []));
        setParentTaskIds(normalizeStringList(task.parent_task_ids ?? []));
    }, [task]);

    /**
     * Сохраняет задачу и связанную аналитику.
     * Отправляет только реально изменённые поля, чтобы не провоцировать лишнюю валидацию бэкенда.
     */
    const handleSave = async () => {
        if (!task) {
            return;
        }

        try {
            validateAnalysis();
        } catch (error) {
            addToast(
                error instanceof Error ? error.message : 'Ошибка валидации аналитики',
                'error',
            );
            return;
        }

        setSaving(true);

        try {
            const update: UpdateTaskRequest = {};

            if (title !== (task.title || '')) update.title = title;
            if (description !== (task.description || '')) update.description = description;
            if (comment !== (task.comment || '')) update.comment = comment;
            if (priority !== (task.priority || 'medium')) update.priority = priority as KanbanTask['priority'];
            if ((difficulty || undefined) !== (task.difficulty || undefined)) update.difficulty = difficulty || undefined;
            if (done !== Boolean(task.done)) update.done = done;
            if (favorite !== Boolean(task.favorite)) update.favorite = favorite;
            if (startDate !== formatDateForInput(task.start_date)) update.start_date = serializeDateForRequest(startDate);
            if (endDate !== formatDateForInput(task.end_date)) update.end_date = serializeDateForRequest(endDate);
            if ((colorIndication || undefined) !== (task.color_indication || undefined)) {
                update.color_indication = colorIndication || undefined;
            }

            if (!arraysEqual(assignees, normalizeStringList(task.assignees ?? []))) {
                update.assignees = assignees;
            }
            if (!arraysEqual(reviewers, normalizeStringList(task.reviewers ?? []))) {
                update.reviewers = reviewers;
            }
            if (!arraysEqual(visibleRoles, normalizeStringList(task.visible_for_roles ?? []))) {
                update.visible_for_roles = visibleRoles;
            }
            if (!arraysEqual(parentTaskIds, normalizeStringList(task.parent_task_ids ?? []))) {
                update.parent_task_ids = parentTaskIds;
            }

            const outgoingLinks = links.map(normalizeTaskLinkHref);
            if (!arraysEqual(outgoingLinks, normalizeStringList(task.links ?? []))) {
                update.links = outgoingLinks;
            }

            if (Object.keys(update).length > 0) {
                await onUpdate(task.id, update);
            }

            await saveAnalysis();
            onClose();
        } catch (error) {
            console.error('Ошибка обновления задачи', error);
            addToast(
                error instanceof Error ? error.message : 'Ошибка сохранения задачи',
                'error',
            );
        } finally {
            setSaving(false);
        }
    };

    if (!task) {
        return null;
    }

    const taskPath = Array.isArray(task.path) ? task.path : [];
    const taskAlerts = Array.isArray(task.alerts) ? task.alerts : [];
    const taskFilesCount = Array.isArray(task.files) ? task.files.length : 0;
    const hasInfoSection = (
        taskPath.length > 0
        || taskAlerts.length > 0
        || Boolean(task.created_at)
        || Boolean(task.updated_at)
        || taskFilesCount > 0
    );
    const availableTeamMemberOptions = buildAvailableTeamMemberOptions(projectUsers, [...assignees, ...reviewers]);
    const selectedAssigneeOptions = resolveSelectedTeamMemberOptions(assignees, availableTeamMemberOptions);
    const selectedReviewerOptions = resolveSelectedTeamMemberOptions(reviewers, availableTeamMemberOptions);
    const availableRoleOptions = normalizeStringList(allTasks.flatMap((item) => item.visible_for_roles ?? []));
    const availableLinkOptions = normalizeStringList(allTasks.flatMap((item) => item.links ?? []));
    const parentTaskOptions = allTasks.filter((item) => item.id !== task.id).map(buildParentTaskOption);
    const selectedParentTaskOptions = parentTaskIds.map((taskId) => resolveParentTaskOption(taskId, allTasks));

    return (
        <>
            <BaseModal
                open={open}
                onClose={onClose}
                title="Детали задачи"
                maxWidth="md"
                showCloseIcon
                compactActions
                contentClassName={styles.content}
                dialogProps={{
                    slotProps: {
                        paper: {
                            className: styles.paper,
                        },
                    },
                }}
                actions={
                    <SplitModalActions
                        leftAction={(
                            <DeleteButton
                                onClick={() => setShowDeleteConfirm(true)}
                                disabled={saving}
                                sx={{ px: { xs: 1, sm: 2 } }}
                            />
                        )}
                        rightActions={(
                            <>
                                <CancelButton
                                    onClick={onClose}
                                    disabled={saving}
                                    sx={{ px: { xs: 1, sm: 2 } }}
                                />
                                <PrimaryButton
                                    onClick={handleSave}
                                    disabled={saving}
                                    loading={saving}
                                    sx={{ px: { xs: 1, sm: 2 } }}
                                >
                                    {saving ? 'Сохранение...' : 'Сохранить'}
                                </PrimaryButton>
                            </>
                        )}
                    />
                }
            >
                <TaskDetailBasicSection
                    title={title}
                    onTitleChange={setTitle}
                    description={description}
                    onDescriptionChange={setDescription}
                    comment={comment}
                    onCommentChange={setComment}
                    priority={priority}
                    onPriorityChange={setPriority}
                    difficulty={difficulty}
                    onDifficultyChange={setDifficulty}
                    startDate={startDate}
                    onStartDateChange={setStartDate}
                    endDate={endDate}
                    onEndDateChange={setEndDate}
                    colorIndication={colorIndication}
                    onColorIndicationChange={setColorIndication}
                    done={done}
                    onDoneChange={setDone}
                    favorite={favorite}
                    onFavoriteChange={setFavorite}
                />

                <Divider className={styles.divider} />

                <TaskDetailTeamSection
                    detailTaskLoading={detailTaskLoading}
                    projectUsersLoading={projectUsersLoading}
                    availableOptions={availableTeamMemberOptions}
                    selectedAssigneeOptions={selectedAssigneeOptions}
                    selectedReviewerOptions={selectedReviewerOptions}
                    onAssigneesChange={(value) => setAssignees(normalizeStringList(value.map((item) => item.id)))}
                    onReviewersChange={(value) => setReviewers(normalizeStringList(value.map((item) => item.id)))}
                />

                <Divider className={styles.divider} />

                <TaskDetailLinksSection
                    parentTaskOptions={parentTaskOptions}
                    selectedParentTaskOptions={selectedParentTaskOptions}
                    onParentTaskIdsChange={(value) => setParentTaskIds(value.map((item) => item.id))}
                    availableLinkOptions={availableLinkOptions}
                    links={links}
                    onLinksChange={(value) => setLinks(normalizeStringList(value))}
                    normalizeTaskLinkHref={normalizeTaskLinkHref}
                    formatParentTaskOptionLabel={formatParentTaskOptionLabel}
                />

                <Divider className={styles.divider} />

                <TaskDetailVisibilitySection
                    availableRoleOptions={availableRoleOptions}
                    visibleRoles={visibleRoles}
                    onVisibleRolesChange={(value) => setVisibleRoles(normalizeStringList(value))}
                />

                {hasInfoSection && (
                    <>
                        <TaskDetailInfoSection
                            task={task}
                            taskPath={taskPath}
                            taskAlerts={taskAlerts}
                            taskFilesCount={taskFilesCount}
                            formatTimestamp={formatTimestamp}
                            formatPathNodeLabel={formatPathNodeLabel}
                            getTaskAlertTitle={getTaskAlertTitle}
                            resolveParentTaskTitle={(taskId) => resolveParentTaskOption(taskId, allTasks).title}
                        />

                        <Divider className={styles.divider} />
                    </>
                )}

                <TaskSplitSection
                    description={description}
                    splitDrafts={splitDrafts}
                    splitLoading={splitLoading}
                    splitApplying={splitApplying}
                    splitError={splitError}
                    hasSplitDrafts={hasSplitDrafts}
                    disabled={saving}
                    onRequestSplit={requestSplit}
                    onRejectSplit={rejectSplit}
                    onApplySplit={applySplit}
                    onUpdateSplitDraft={updateSplitDraft}
                />

                <Divider className={styles.divider} />

                <TaskAnalysisSection
                    analysisLoading={analysisLoading}
                    analysisReport={analysisReport}
                    rootSnapshot={rootSnapshot}
                    allTasks={allTasks}
                    includeSubtasks={includeSubtasks}
                    setIncludeSubtasks={setIncludeSubtasks}
                    selectedExtraTasks={selectedExtraTasks}
                    setSelectedExtraTasks={setSelectedExtraTasks}
                    availableExtraTasks={availableExtraTasks}
                    scopeTasks={scopeTasks}
                    kanoStatus={kanoStatus}
                    setKanoStatus={setKanoStatus}
                    kanoRating={kanoRating}
                    setKanoRating={setKanoRating}
                    kanoComment={kanoComment}
                    setKanoComment={setKanoComment}
                    moscowStatus={moscowStatus}
                    setMoscowStatus={setMoscowStatus}
                    moscowRating={moscowRating}
                    setMoscowRating={setMoscowRating}
                    moscowComment={moscowComment}
                    setMoscowComment={setMoscowComment}
                />

                <Divider className={styles.divider} />

                <TaskFilesPanel
                    taskId={task.id}
                    projectId={projectId}
                    boardId={boardId}
                />

                <Divider className={styles.divider} />

                <TaskDetailSubprojectSection
                    subProjectId={task.sub_project_id}
                    disabled={saving}
                    onNavigateToSubProject={onNavigateToSubProject}
                    onCreateSubProject={() => setShowSubProjectModal(true)}
                />
            </BaseModal>

            <CreateSubProjectModal
                open={showSubProjectModal}
                taskTitle={task.title}
                onClose={() => setShowSubProjectModal(false)}
                onConfirm={async (nextTitle) => {
                    if (onCreateSubProject) {
                        await onCreateSubProject(task.id, nextTitle);
                        onClose();
                    }
                }}
            />

            <DeleteConfirmationModal
                open={showDeleteConfirm}
                onClose={() => setShowDeleteConfirm(false)}
                onConfirm={async () => {
                    await onDelete(task.id);
                }}
                itemName={`задачу «${task.title}»`}
            />
        </>
    );
}
