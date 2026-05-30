/**
 * @module pages/board/views/BoardFilesWidget
 * @description Адаптер общего файлового виджета для страницы доски.
 */

import { FilesWidget } from '../../../components/files-widget/views/FilesWidget';
import type { BoardFile } from '../../../types/boardFile';

/** Стабильная ссылка — не пересоздаётся при ре-рендерах */
const boardPreviewSrcBuilder = (fileId: string) => `/projects/boards/files/${fileId}`;

/** Пропсы файлового виджета доски */
interface BoardFilesWidgetProps {
    files: BoardFile[];
    onUpload: (file: File) => void;
    onDelete: (fileId: string) => void;
    onDownload: (fileId: string) => void;
    loading?: boolean;
}

/**
 * Отрисовывает файловую секцию доски через общий UI-компонент.
 * @param props - Пропсы файловой секции доски
 * @returns JSX-элемент файлов доски
 */
export const BoardFilesWidget = ({
    files,
    onUpload,
    onDelete,
    onDownload,
    loading,
}: BoardFilesWidgetProps) => (
    <FilesWidget
        title="Файлы доски"
        files={files}
        loading={loading}
        onUpload={onUpload}
        onDelete={onDelete}
        onDownload={onDownload}
        previewSrcBuilder={boardPreviewSrcBuilder}
    />
);
