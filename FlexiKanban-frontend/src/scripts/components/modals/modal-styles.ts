/**
 * @module modal-styles
 * @description РћР±С‰РёРµ MUI sx-СЃС‚РёР»Рё РґР»СЏ РІСЃРµС… РјРѕРґР°Р»СЊРЅС‹С… РѕРєРѕРЅ РїСЂРёР»РѕР¶РµРЅРёСЏ.
 * Р¦РµРЅС‚СЂР°Р»РёР·РѕРІР°РЅРЅРѕРµ С…СЂР°РЅРµРЅРёРµ РїРѕР·РІРѕР»СЏРµС‚ РјРµРЅСЏС‚СЊ РІРЅРµС€РЅРёР№ РІРёРґ РІСЃРµС… РґРёР°Р»РѕРіРѕРІ РІ РѕРґРЅРѕРј РјРµСЃС‚Рµ.
 */
import { SxProps, Theme } from '@mui/material';

/** РЎС‚РёР»Рё РєРѕРЅС‚РµР№РЅРµСЂР° РґРёР°Р»РѕРіР° (paper) вЂ” РѕРґРЅРѕС‚РѕРЅРЅР°СЏ РїРѕРІРµСЂС…РЅРѕСЃС‚СЊ РјРѕРґР°Р»СЊРЅРѕРіРѕ РѕРєРЅР° */
export const MODAL_PAPER_SX: SxProps<Theme> = {
    borderRadius: 'var(--modal-radius)',
    background: 'var(--modal-bg)',
    border: '1px solid var(--border-color)',
    boxShadow: 'var(--modal-shadow)',
    color: 'var(--text-color)',
    '@media (max-width: 599px)': {
        borderRadius: 'var(--modal-radius-mobile)',
        width: 'calc(100vw - 24px)',
        maxWidth: 'calc(100vw - 24px)',
        margin: '12px',
    },
};

/** РЎС‚РёР»Рё backdrop РґРёР°Р»РѕРіР° СЃ РїСЂРѕР·СЂР°С‡РЅС‹РјРё Р·РѕРЅР°РјРё Сѓ РјРѕР±РёР»СЊРЅС‹С… safe-area РґР»СЏ Safari. */
export const MODAL_BACKDROP_SX: SxProps<Theme> = {
    background: 'var(--modal-backdrop-color)',
    '@media (max-width: 767px)': {
        // РћСЃС‚Р°РІР»СЏРµРј РІРµСЂС…РЅСЋСЋ Рё РЅРёР¶РЅСЋСЋ РєСЂРѕРјРєСѓ РїСЂРѕР·СЂР°С‡РЅС‹РјРё, С‡С‚РѕР±С‹ Safari iOS 26
        // РЅРµ РїРѕРґС…РІР°С‚С‹РІР°Р» backdrop РєР°Рє РёСЃС‚РѕС‡РЅРёРє tint-Р° РґР»СЏ СЃРёСЃС‚РµРјРЅС‹С… С‚СѓР»Р±Р°СЂРѕРІ.
        background: `
            linear-gradient(
                to bottom,
                transparent 0,
                transparent calc(env(safe-area-inset-top, 0px) + 12px),
                var(--modal-backdrop-color) calc(env(safe-area-inset-top, 0px) + 56px),
                var(--modal-backdrop-color) calc(100% - env(safe-area-inset-bottom, 0px) - 56px),
                transparent calc(100% - env(safe-area-inset-bottom, 0px) - 12px),
                transparent 100%
            )
        `,
    },
};

/** РЎС‚РёР»Рё Р·Р°РіРѕР»РѕРІРєР° РґРёР°Р»РѕРіР° */
export const MODAL_TITLE_SX: SxProps<Theme> = {
    color: 'var(--text-color)',
    fontWeight: 700,
};

/** Р”РѕРїРѕР»РЅРёС‚РµР»СЊРЅС‹Рµ СЃС‚РёР»Рё Р·Р°РіРѕР»РѕРІРєР° РїСЂРё РїРѕРєР°Р·Рµ РєРЅРѕРїРєРё Р·Р°РєСЂС‹С‚РёСЏ. */
export const MODAL_TITLE_WITH_CLOSE_SX: SxProps<Theme> = {
    display: 'flex',
    alignItems: 'center',
    justifyContent: 'space-between',
};

/** РЎС‚РёР»Рё РєРЅРѕРїРєРё Р·Р°РєСЂС‹С‚РёСЏ РјРѕРґР°Р»СЊРЅРѕРіРѕ РѕРєРЅР°. */
export const MODAL_CLOSE_BUTTON_SX: SxProps<Theme> = {
    color: 'var(--text-color-2)',
};

/** РЎС‚РёР»Рё РѕР±Р»Р°СЃС‚Рё СЃРѕРґРµСЂР¶РёРјРѕРіРѕ РґРёР°Р»РѕРіР° */
export const MODAL_CONTENT_SX: SxProps<Theme> = {
    display: 'flex',
    flexDirection: 'column',
    gap: 2.5,
    pt: '8px !important',
    scrollbarWidth: 'thin',
    scrollbarColor: 'var(--scrollbar-thumb) var(--scrollbar-track)',
    '&::-webkit-scrollbar': {
        width: '4px',
    },
    '&::-webkit-scrollbar-track': {
        background: 'var(--scrollbar-track)',
    },
    '&::-webkit-scrollbar-thumb': {
        background: 'var(--scrollbar-thumb)',
        borderRadius: '2px',
    },
    '@media (max-width: 599px)': {
        gap: 2,
    },
};

/** РЎС‚РёР»Рё РѕР±Р»Р°СЃС‚Рё РєРЅРѕРїРѕРє (СЃС‚Р°РЅРґР°СЂС‚РЅС‹Рµ РѕС‚СЃС‚СѓРїС‹) */
export const MODAL_ACTIONS_SX: SxProps<Theme> = {
    p: 3,
    pt: 0,
    gap: 1,
    flexWrap: 'wrap',
};

/** РЎС‚РёР»Рё РѕР±Р»Р°СЃС‚Рё РєРЅРѕРїРѕРє (РєРѕРјРїР°РєС‚РЅС‹Рµ РѕС‚СЃС‚СѓРїС‹ вЂ” РґР»СЏ РїСЂРѕСЃС‚С‹С… РґРёР°Р»РѕРіРѕРІ РїРѕРґС‚РІРµСЂР¶РґРµРЅРёСЏ) */
export const MODAL_ACTIONS_COMPACT_SX: SxProps<Theme> = {
    p: 2,
    pt: 0,
    gap: 1,
    flexWrap: 'wrap',
};

/** Р‘Р°Р·РѕРІС‹Р№ РєРѕРЅС‚РµР№РЅРµСЂ СЂР°Р·РґРµР»СЊРЅС‹С… РґРµР№СЃС‚РІРёР№ РјРѕРґР°Р»СЊРЅРѕРіРѕ РѕРєРЅР°. */
export const SPLIT_MODAL_ACTIONS_SX: SxProps<Theme> = {
    display: 'flex',
    alignItems: 'center',
    justifyContent: 'space-between',
    gap: { xs: 0.75, sm: 1 },
    width: '100%',
    flexWrap: 'nowrap',
};

/** РЎС‚РёР»Рё Р»РµРІРѕРіРѕ Р±Р»РѕРєР° РґРµР№СЃС‚РІРёР№ РІ СЂР°Р·РґРµР»СЊРЅРѕРј С„СѓС‚РµСЂРµ РјРѕРґР°Р»РєРё. */
export const SPLIT_MODAL_ACTIONS_LEFT_SX: SxProps<Theme> = {
    flexShrink: 0,
};

/** РЎС‚РёР»Рё РїСЂР°РІРѕРіРѕ Р±Р»РѕРєР° РґРµР№СЃС‚РІРёР№ РІ СЂР°Р·РґРµР»СЊРЅРѕРј С„СѓС‚РµСЂРµ РјРѕРґР°Р»РєРё. */
export const SPLIT_MODAL_ACTIONS_RIGHT_SX: SxProps<Theme> = {
    display: 'flex',
    alignItems: 'center',
    gap: { xs: 0.75, sm: 1 },
    ml: 'auto',
    justifyContent: 'flex-end',
    flexShrink: 0,
    flexWrap: 'nowrap',
};

/** РЎС‚РёР»Рё РїРѕР»РµР№ РІРІРѕРґР° (TextField, Select) РІ РјРѕРґР°Р»СЊРЅС‹С… РѕРєРЅР°С… */
export const INPUT_SX: SxProps<Theme> = {
    '& .MuiOutlinedInput-root': {
        borderRadius: '12px',
        color: 'var(--text-color)',
        background: 'var(--secondary-bg)',
        transition: 'background 0.2s ease, border-color 0.2s ease, box-shadow 0.2s ease',
        '& fieldset': { borderColor: 'var(--border-color)' },
        '&:hover': {
            background: 'rgba(var(--accent-color-rgb), 0.06)',
        },
        '&:hover fieldset': { borderColor: 'var(--accent-color)' },
        // Р—Р°Р±Р»РѕРєРёСЂРѕРІР°С‚СЊ С…РѕРІРµСЂ-РїРѕРґСЃРІРµС‚РєСѓ РЅР° disabled-РїРѕР»СЏС…
        '&.Mui-disabled:hover': {
            background: 'var(--secondary-bg)',
        },
        '&.Mui-disabled:hover fieldset': {
            borderColor: 'var(--border-color)',
        },
        '&.Mui-focused': {
            background: 'rgba(var(--accent-color-rgb), 0.08)',
            boxShadow: '0 0 0 1px rgba(var(--accent-color-rgb), 0.12)',
        },
        '&.Mui-focused fieldset': { borderColor: 'var(--accent-color)' },
        '& .MuiInputBase-input::placeholder': {
            color: 'var(--text-color-2)',
            opacity: 0.78,
        },
        '& .MuiAutocomplete-popupIndicator, & .MuiAutocomplete-clearIndicator': {
            color: 'var(--text-color-2)',
        },
        // РЎС‚СЂРµР»РєР° Р°РІС‚РѕРєРѕРјРїР»РёС‚Р°: СѓР±РёСЂР°РµРј РєСЂСѓРіРѕРІРѕР№ С„РѕРЅ РїСЂРё С…РѕРІРµСЂРµ вЂ” РєР°Рє Сѓ Select-СЃС‚СЂРµР»РєРё
        '& .MuiAutocomplete-popupIndicator:hover': {
            background: 'transparent',
            color: 'var(--accent-color)',
        },
        // РљРЅРѕРїРєР° РѕС‡РёСЃС‚РєРё (Г—): С„РѕРЅ РѕСЃС‚Р°РІР»СЏРµРј, С‚.Рє. СЌС‚Рѕ РґРµР№СЃС‚РІРёРµ-РєРЅРѕРїРєР°
        '& .MuiAutocomplete-clearIndicator:hover': {
            background: 'rgba(var(--accent-color-rgb), 0.08)',
            color: 'var(--accent-color)',
        },
        '& input[type="date"]::-webkit-calendar-picker-indicator': {
            cursor: 'pointer',
            opacity: 0.92,
            filter: 'var(--native-icon-filter)',
        },
        '& input[type="number"]': {
            MozAppearance: 'textfield',
        },
        '& input[type="number"]::-webkit-outer-spin-button, & input[type="number"]::-webkit-inner-spin-button': {
            WebkitAppearance: 'none',
            margin: 0,
        },
    },
    '& .MuiInputLabel-root': { color: 'var(--text-color-2)' },
    '& .MuiInputLabel-root.Mui-focused': { color: 'var(--accent-color)' },
    '& .MuiSelect-icon': { color: 'var(--text-color-2)' },
    '& .MuiSvgIcon-root': { color: 'var(--text-color-2)' },
    '& .MuiFormHelperText-root': { color: 'var(--text-color-2)', opacity: 0.8 },
};

/** РЎС‚РёР»Рё РїСЂРёРїРѕРґРЅСЏС‚РѕР№ РїРѕРІРµСЂС…РЅРѕСЃС‚Рё РґР»СЏ РІС‹РїР°РґР°СЋС‰РёС… СЃРїРёСЃРєРѕРІ Рё Р°РІС‚РѕРєРѕРјРїР»РёС‚Р° */
export const DROPDOWN_PAPER_SX: SxProps<Theme> = {
    borderRadius: '12px',
    background: 'var(--surface-elevated)',
    backdropFilter: 'blur(24px)',
    WebkitBackdropFilter: 'blur(24px)',
    border: '1px solid var(--border-color)',
    boxShadow: 'var(--card-shadow)',
    overflow: 'hidden',
    // РўРµРєСЃС‚ В«РЅРµС‚ РІР°СЂРёР°РЅС‚РѕРІВ» РґРѕР»Р¶РµРЅ Р±С‹С‚СЊ С‡РёС‚Р°РµРј РІ С‚С‘РјРЅРѕР№ С‚РµРјРµ
    '& .MuiAutocomplete-noOptions': {
        color: 'var(--text-color-2)',
    },
};

/** РЎС‚РёР»Рё РІС‹РїР°РґР°СЋС‰РµРіРѕ РјРµРЅСЋ Select */
export const SELECT_MENU_PROPS = {
    PaperProps: {
        sx: {
            ...(DROPDOWN_PAPER_SX as Record<string, unknown>),
            '& .MuiMenuItem-root': {
                color: 'var(--text-color)',
                '&:hover': { background: 'rgba(var(--accent-color-rgb), 0.1)' },
                '&.Mui-selected': {
                    background: 'rgba(var(--accent-color-rgb), 0.2)',
                    '&:hover': { background: 'rgba(var(--accent-color-rgb), 0.25)' },
                },
            },
        },
    },
};

/** РЎС‚РёР»Рё РєРѕРјРїРѕРЅРµРЅС‚Р° Select */
export const SELECT_SX: SxProps<Theme> = {
    borderRadius: '12px',
    color: 'var(--text-color)',
    background: 'var(--secondary-bg)',
    '& .MuiOutlinedInput-notchedOutline': { borderColor: 'var(--border-color)' },
    '&:hover .MuiOutlinedInput-notchedOutline': { borderColor: 'var(--accent-color)' },
    '&.Mui-focused .MuiOutlinedInput-notchedOutline': { borderColor: 'var(--accent-color)' },
    '& .MuiSelect-icon': { color: 'var(--text-color-2)' },
};

/** РЎС‚РёР»Рё РјРµС‚РєРё (label) РґР»СЏ FormControl */
export const LABEL_SX: SxProps<Theme> = {
    color: 'var(--text-color-2)',
    '&.Mui-focused': {
        color: 'var(--accent-color) !important',
    },
};

/** РЎС‚РёР»Рё РєРЅРѕРїРєРё СЃ РѕР±РІРѕРґРєРѕР№ (РґР»СЏ РІС‚РѕСЂРёС‡РЅС‹С… РґРµР№СЃС‚РІРёР№, РЅР°РїСЂРёРјРµСЂ Р·Р°РіСЂСѓР·РєРё С„Р°Р№Р»Р°) */
export const OUTLINED_BUTTON_SX: SxProps<Theme> = {
    borderRadius: '10px',
    color: 'var(--accent-color)',
    borderColor: 'var(--border-color)',
    textTransform: 'none',
    '&:hover': {
        borderColor: 'var(--accent-color)',
        backgroundColor: 'rgba(var(--accent-color-rgb), 0.08)',
    },
};
