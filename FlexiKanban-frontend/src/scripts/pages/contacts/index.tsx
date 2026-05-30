/**
 * @module ContactsIndex
 * @description Точка входа страницы и связывание presenter/view слоя.
 */

import { useContacts } from './hooks/useContacts';
import { ContactsView } from './views/contacts';

/**
 * Компонент-контейнер страницы контактов
 * Соединяет логику (useContacts) с представлением (ContactsView)
 *
 * @component
 * @returns {JSX.Element} Возвращает JSX-элемент страницы "Контакты"
 * @example
 * return <Contacts />
 */
const Contacts = () => {
    const viewModel = useContacts();

    return <ContactsView {...viewModel} />;
};

export default Contacts;
