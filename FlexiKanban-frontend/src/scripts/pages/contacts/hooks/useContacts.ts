/**
 * @module HooksUseContacts
 * @description Хук с логикой состояния и поведением соответствующей части приложения.
 */

import { useEffect } from 'react';

import { CONTACTS_VIEW_MODEL } from '../constants/contacts.constants';
import { ContactsViewProps } from '../types/contact';

/**
 * Хук для управления состоянием страницы контактов
 * Устанавливает заголовок страницы и возвращает все необходимые данные для отображения
 * @returns {ContactsViewProps} Объект с данными для компонента ContactsView
 */
export const useContacts = (): ContactsViewProps => {
    // Синхронизируем title документа с текущим экраном.
    useEffect((): void => {
        document.title = `${CONTACTS_VIEW_MODEL.content.title} - FlexiKanban`;
    }, []);

    return CONTACTS_VIEW_MODEL;
};
