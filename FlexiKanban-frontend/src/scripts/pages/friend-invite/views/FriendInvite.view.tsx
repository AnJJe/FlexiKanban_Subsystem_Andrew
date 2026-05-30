/**
 * @module ViewsFriendInviteView
 * @description Компонент представления публичной страницы friend-invite.
 * Отображает статусы загрузки, приглашения на вход, успеха и ошибок.
 */

import { Alert, Avatar, CircularProgress } from '@mui/material';
import { AnimatePresence, motion } from 'framer-motion';
import ChatBubbleOutlineIcon from '@mui/icons-material/ChatBubbleOutline';
import CheckCircleOutlineIcon from '@mui/icons-material/CheckCircleOutline';

import { Button } from '../../../components/button/views/button';
import '../../../components/auth/views/auth.scss';
import type { FriendInviteViewProps } from '../types/friend-invite';

import styles from './friendInvite.module.scss';

/**
 * Компонент FriendInviteView.
 * Получает все данные и callbacks через props из presenter-хука.
 */
export const FriendInviteView = ({
    title,
    eyebrowLabel,
    description,
    status,
    loadingMessage,
    loadingNote,
    authRequiredMessage,
    authRequiredPrimaryActionLabel,
    authRequiredSecondaryActionLabel,
    displayName,
    avatarUrl,
    successHint,
    errorMessage,
    invalidLinkMessage,
    fallbackActionLabel,
    onNavigateToLogin,
    onNavigateToInvitationLogin,
    onFallbackAction,
    onRetry,
}: FriendInviteViewProps) => {
    return (
        <div className={`auth-container ${styles.container}`}>
            <motion.div
                initial={{ opacity: 0, y: 16 }}
                animate={{ opacity: 1, y: 0 }}
                transition={{ duration: 0.35 }}
            >
                <div className={styles.header}>
                    <div className={styles.eyebrow}>
                        <ChatBubbleOutlineIcon className={styles.eyebrowIcon} />
                        <span>{eyebrowLabel}</span>
                    </div>
                </div>
                <h2>{title}</h2>
                <p className={styles.description}>{description}</p>

                <AnimatePresence mode="wait">
                    {(status === 'loading' || status === 'resolving') && (
                        <motion.div
                            key="loading"
                            className={styles.panel}
                            initial={{ opacity: 0 }}
                            animate={{ opacity: 1 }}
                            exit={{ opacity: 0 }}
                        >
                            <CircularProgress size={40} className={styles.spinner} />
                            <p>{loadingMessage}</p>
                            <p className={styles.loadingNote}>{loadingNote}</p>
                        </motion.div>
                    )}

                    {status === 'auth-required' && (
                        <motion.div
                            key="auth-required"
                            className={styles.panel}
                            initial={{ opacity: 0, y: 12 }}
                            animate={{ opacity: 1, y: 0 }}
                            transition={{ duration: 0.3 }}
                        >
                            <Alert severity="info" variant="standard" className={styles.alertInfo}>
                                {authRequiredMessage}
                            </Alert>
                            <Button fullWidth onClick={onNavigateToInvitationLogin}>
                                {authRequiredPrimaryActionLabel}
                            </Button>
                            <div className={`auth-links ${styles.actions}`}>
                                <Button variant="text" onClick={onNavigateToLogin}>
                                    {authRequiredSecondaryActionLabel}
                                </Button>
                            </div>
                        </motion.div>
                    )}

                    {status === 'success' && (
                        <motion.div
                            key="success"
                            className={`${styles.panel} ${styles.panelSuccess}`}
                            initial={{ opacity: 0, scale: 0.96 }}
                            animate={{ opacity: 1, scale: 1 }}
                            exit={{ opacity: 0 }}
                            transition={{ duration: 0.3 }}
                        >
                            <div className={styles.successCard}>
                                <div className={styles.avatarWrapper}>
                                    <Avatar src={avatarUrl} alt={displayName} className={styles.avatar}>
                                        {displayName.slice(0, 2).toUpperCase()}
                                    </Avatar>
                                    <CheckCircleOutlineIcon className={styles.successCheck} />
                                </div>
                                <div className={styles.successName}>{displayName}</div>
                                <div className={styles.successHint}>{successHint}</div>
                            </div>
                        </motion.div>
                    )}

                    {status === 'error' && (
                        <motion.div
                            key="error"
                            className={styles.panel}
                            initial={{ opacity: 0, y: 12 }}
                            animate={{ opacity: 1, y: 0 }}
                            transition={{ duration: 0.3 }}
                        >
                            <Alert severity="error" variant="standard" className={styles.alertError}>
                                {errorMessage}
                            </Alert>
                            <Button fullWidth onClick={onRetry}>
                                Попробовать ещё раз
                            </Button>
                            <div className={`auth-links ${styles.actions}`}>
                                <Button variant="text" onClick={onFallbackAction}>
                                    {fallbackActionLabel}
                                </Button>
                            </div>
                        </motion.div>
                    )}

                    {status === 'invalid-link' && (
                        <motion.div
                            key="invalid-link"
                            className={styles.panel}
                            initial={{ opacity: 0, y: 12 }}
                            animate={{ opacity: 1, y: 0 }}
                            transition={{ duration: 0.3 }}
                        >
                            <Alert severity="warning" variant="standard" className={styles.alertWarning}>
                                {invalidLinkMessage}
                            </Alert>
                            <Button fullWidth onClick={onFallbackAction}>
                                {fallbackActionLabel}
                            </Button>
                        </motion.div>
                    )}
                </AnimatePresence>
            </motion.div>
        </div>
    );
};
