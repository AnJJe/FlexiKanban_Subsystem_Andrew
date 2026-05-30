/**
 * @module BaseModal
 * @description Р‘Р°Р·РѕРІС‹Р№ РєРѕРјРїРѕРЅРµРЅС‚ РјРѕРґР°Р»СЊРЅРѕРіРѕ РѕРєРЅР° вЂ” РµРґРёРЅР°СЏ РѕР±С‘СЂС‚РєР° РґР»СЏ РІСЃРµС… РґРёР°Р»РѕРіРѕРІ РїСЂРёР»РѕР¶РµРЅРёСЏ.
 * РћР±РµСЃРїРµС‡РёРІР°РµС‚ РєРѕРЅСЃРёСЃС‚РµРЅС‚РЅСѓСЋ СЃС‚СЂСѓРєС‚СѓСЂСѓ (Р·Р°РіРѕР»РѕРІРѕРє, РєРѕРЅС‚РµРЅС‚, РєРЅРѕРїРєРё) Рё СЃС‚РёР»РёР·Р°С†РёСЋ.
 */
import React from 'react';
import {
    Dialog,
    DialogTitle,
    DialogContent,
    DialogActions,
    DialogProps,
    IconButton,
    Box,
} from '@mui/material';
import { SxProps, Theme } from '@mui/material/styles';
import CloseIcon from '@mui/icons-material/Close';
import {
    MODAL_PAPER_SX,
    MODAL_BACKDROP_SX,
    MODAL_TITLE_SX,
    MODAL_TITLE_WITH_CLOSE_SX,
    MODAL_CLOSE_BUTTON_SX,
    MODAL_CONTENT_SX,
    MODAL_ACTIONS_SX,
    MODAL_ACTIONS_COMPACT_SX,
    SPLIT_MODAL_ACTIONS_SX,
    SPLIT_MODAL_ACTIONS_LEFT_SX,
    SPLIT_MODAL_ACTIONS_RIGHT_SX,
} from './modal-styles';

/** РџСЂРѕРїСЃС‹ Р±Р°Р·РѕРІРѕРіРѕ РјРѕРґР°Р»СЊРЅРѕРіРѕ РѕРєРЅР° */
export interface BaseModalProps {
    /** РЈРїСЂР°РІР»СЏРµС‚ РІРёРґРёРјРѕСЃС‚СЊСЋ РјРѕРґР°Р»СЊРЅРѕРіРѕ РѕРєРЅР° */
    open: boolean;
    /** Р’С‹Р·С‹РІР°РµС‚СЃСЏ РїСЂРё Р·Р°РєСЂС‹С‚РёРё РјРѕРґР°Р»СЊРЅРѕРіРѕ РѕРєРЅР° */
    onClose: () => void;
    /** РўРµРєСЃС‚ Р·Р°РіРѕР»РѕРІРєР° */
    title: string;
    /** РЎРѕРґРµСЂР¶РёРјРѕРµ РјРѕРґР°Р»СЊРЅРѕРіРѕ РѕРєРЅР° (РїРѕР»СЏ С„РѕСЂРјС‹, С‚РµРєСЃС‚ Рё С‚.Рґ.) */
    children: React.ReactNode;
    /** РљРЅРѕРїРєРё РґРµР№СЃС‚РІРёР№ (РѕР±С‹С‡РЅРѕ В«РћС‚РјРµРЅР°В» + РѕСЃРЅРѕРІРЅРѕРµ РґРµР№СЃС‚РІРёРµ) */
    actions?: React.ReactNode;
    /** РњР°РєСЃРёРјР°Р»СЊРЅР°СЏ С€РёСЂРёРЅР° РґРёР°Р»РѕРіР° */
    maxWidth?: DialogProps['maxWidth'];
    /** РџРѕРєР°Р·С‹РІР°С‚СЊ Р»Рё РєРЅРѕРїРєСѓ Р·Р°РєСЂС‹С‚РёСЏ (Г—) РІ Р·Р°РіРѕР»РѕРІРєРµ */
    showCloseIcon?: boolean;
    /** РљРѕРјРїР°РєС‚РЅС‹Рµ РѕС‚СЃС‚СѓРїС‹ РІ РѕР±Р»Р°СЃС‚Рё РєРЅРѕРїРѕРє (РґР»СЏ РїСЂРѕСЃС‚С‹С… РґРёР°Р»РѕРіРѕРІ) */
    compactActions?: boolean;
    /** Р”РѕРїРѕР»РЅРёС‚РµР»СЊРЅС‹Рµ СЃС‚РёР»Рё РґР»СЏ РєРѕРЅС‚РµР№РЅРµСЂР° СЃРѕРґРµСЂР¶РёРјРѕРіРѕ */
    contentSx?: SxProps<Theme>;
    /** Р”РѕРїРѕР»РЅРёС‚РµР»СЊРЅС‹Р№ CSS-РєР»Р°СЃСЃ РґР»СЏ РєРѕРЅС‚РµР№РЅРµСЂР° СЃРѕРґРµСЂР¶РёРјРѕРіРѕ */
    contentClassName?: string;
    /** Р”РѕРїРѕР»РЅРёС‚РµР»СЊРЅС‹Р№ CSS-РєР»Р°СЃСЃ РґР»СЏ РєРѕРЅС‚РµР№РЅРµСЂР° РґРµР№СЃС‚РІРёР№ */
    actionsClassName?: string;
    /** Р”РѕРїРѕР»РЅРёС‚РµР»СЊРЅС‹Рµ РїСЂРѕРїСЃС‹ РґР»СЏ Dialog */
    dialogProps?: Partial<DialogProps>;
}

type DialogPaperSlotProps = {
    sx?: SxProps<Theme>;
} & Record<string, unknown>;

type DialogBackdropSlotProps = {
    sx?: SxProps<Theme>;
} & Record<string, unknown>;

type SxObject = Record<string, unknown>;

const DEFAULT_MODAL_TRANSITION_DURATION: NonNullable<DialogProps['transitionDuration']> = {
    enter: 140,
    exit: 120,
};

const composeSx = (...styles: Array<SxProps<Theme> | undefined>): SxProps<Theme> =>
    styles
        .flatMap((style) => Array.isArray(style) ? style : style ? [style] : [])
        .map((style) => style as SxObject);

/**
 * РљРѕРјРїРѕРЅРµРЅС‚ BaseModal.
 */
export const BaseModal: React.FC<BaseModalProps> = ({
    open,
    onClose,
    title,
    children,
    actions,
    maxWidth = 'sm',
    showCloseIcon = false,
    compactActions = false,
    contentSx,
    contentClassName,
    actionsClassName,
    dialogProps,
}) => {
    const paperSlotProps = dialogProps?.slotProps?.paper as DialogPaperSlotProps | undefined;
    const backdropSlotProps = dialogProps?.slotProps?.backdrop as DialogBackdropSlotProps | undefined;
    const mergedPaperSx = composeSx(MODAL_PAPER_SX, paperSlotProps?.sx);
    const mergedBackdropSx = composeSx(MODAL_BACKDROP_SX, backdropSlotProps?.sx);
    const titleSx = showCloseIcon
        ? composeSx(MODAL_TITLE_SX, MODAL_TITLE_WITH_CLOSE_SX)
        : MODAL_TITLE_SX;
    const mergedContentSx = composeSx(MODAL_CONTENT_SX, contentSx);

    return (
        <Dialog
            open={open}
            onClose={onClose}
            disableScrollLock
            keepMounted={dialogProps?.keepMounted ?? true}
            maxWidth={maxWidth}
            fullWidth
            transitionDuration={dialogProps?.transitionDuration ?? DEFAULT_MODAL_TRANSITION_DURATION}
            {...dialogProps}
            slotProps={{
                ...dialogProps?.slotProps,
                backdrop: {
                    ...backdropSlotProps,
                    sx: mergedBackdropSx,
                },
                paper: {
                    ...paperSlotProps,
                    sx: mergedPaperSx,
                }
            }}
        >
            <DialogTitle sx={titleSx}>
                {title}
                {showCloseIcon && (
                    <IconButton
                        onClick={onClose}
                        sx={MODAL_CLOSE_BUTTON_SX}
                        size="small"
                    >
                        <CloseIcon />
                    </IconButton>
                )}
            </DialogTitle>

            <DialogContent sx={mergedContentSx} className={contentClassName}>
                {children}
            </DialogContent>

            {actions && (
                <DialogActions
                    sx={compactActions ? MODAL_ACTIONS_COMPACT_SX : MODAL_ACTIONS_SX}
                    className={actionsClassName}
                >
                    {actions}
                </DialogActions>
            )}
        </Dialog>
    );
};

/**
 * Р’СЃРїРѕРјРѕРіР°С‚РµР»СЊРЅС‹Р№ РєРѕРјРїРѕРЅРµРЅС‚ РґР»СЏ РєРЅРѕРїРѕРє РјРѕРґР°Р»СЊРЅРѕРіРѕ РѕРєРЅР° СЃ СЂР°Р·РґРµР»С‘РЅРЅС‹Рј РјР°РєРµС‚РѕРј:
 * РґРµСЃС‚СЂСѓРєС‚РёРІРЅРѕРµ РґРµР№СЃС‚РІРёРµ (СѓРґР°Р»РµРЅРёРµ) СЃР»РµРІР°, РѕСЃС‚Р°Р»СЊРЅС‹Рµ вЂ” СЃРїСЂР°РІР°.
 */
export const SplitModalActions: React.FC<{
    leftAction?: React.ReactNode;
    rightActions: React.ReactNode;
}> = ({ leftAction, rightActions }) => (
    <Box sx={SPLIT_MODAL_ACTIONS_SX}>
        {leftAction && (
            <Box sx={SPLIT_MODAL_ACTIONS_LEFT_SX}>
                {leftAction}
            </Box>
        )}

        <Box sx={SPLIT_MODAL_ACTIONS_RIGHT_SX}>
            {rightActions}
        </Box>
    </Box>
);
