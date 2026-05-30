/**
 * @module SrcScriptsComponentsModalsIndex
 * @description Переиспользуемый компонент или локальный UI-блок приложения.
 */

/**
 * Модальные компоненты — централизованный реэкспорт.
 * Все компоненты и утилиты, связанные с модальными окнами.
 */

// Базовые компоненты
export { BaseModal, SplitModalActions } from './BaseModal';
export type { BaseModalProps } from './BaseModal';

// Компоненты кнопок
export {
    CancelButton,
    PrimaryButton,
    DeleteButton,
    CloseButton,
} from './ModalButtons';

// Стили и утилиты
export {
    MODAL_PAPER_SX,
    MODAL_BACKDROP_SX,
    MODAL_TITLE_SX,
    MODAL_CONTENT_SX,
    MODAL_ACTIONS_SX,
    MODAL_ACTIONS_COMPACT_SX,
    DROPDOWN_PAPER_SX,
    INPUT_SX,
    SELECT_MENU_PROPS,
    SELECT_SX,
    LABEL_SX,
    OUTLINED_BUTTON_SX,
} from './modal-styles';

// Общие модальные окна (используются на нескольких страницах)
export { DeleteConfirmationModal } from './DeleteConfirmationModal';
