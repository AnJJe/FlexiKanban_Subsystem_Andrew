/**
 * @module SecureAvatar
 * @description MUI Avatar с загрузкой аватара через авторизованный API-клиент.
 * Используется везде, где нужно показать аватар пользователя.
 */
import React from 'react';
import { Avatar, AvatarProps } from '@mui/material';
import { useSecureImage } from '../hooks/useSecureImage';

/** Пропсы SecureAvatar (расширяют стандартные AvatarProps из MUI) */
interface SecureAvatarProps extends AvatarProps {
    src?: string;
}

/**
 * Аватар пользователя, загружаемый через авторизованный запрос.
 * Заменяет стандартный MUI Avatar для защищённых URL.
 */
export const SecureAvatar: React.FC<SecureAvatarProps> = ({ src, ...props }) => {
    const secureSrc = useSecureImage(src);
    return <Avatar {...props} src={secureSrc} />;
};
