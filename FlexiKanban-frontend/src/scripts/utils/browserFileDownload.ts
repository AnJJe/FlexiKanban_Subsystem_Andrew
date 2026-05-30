/**
 * @module UtilsBrowserFileDownload
 * @description Вспомогательные функции для запуска скачивания blob-файлов
 * через браузерный `a`-элемент.
 */

const DEFAULT_DOWNLOAD_FILE_NAME = 'downloaded_file';

/**
 * Извлекает имя файла из заголовка Content-Disposition.
 * @param contentDisposition - Значение заголовка ответа
 * @param fallbackFileName - Имя файла по умолчанию
 * @returns Нормализованное имя файла
 */
const extractFileName = (
    contentDisposition?: string,
    fallbackFileName: string = DEFAULT_DOWNLOAD_FILE_NAME,
): string => {
    if (!contentDisposition) {
        return fallbackFileName;
    }

    const match = contentDisposition.match(/filename="?([^"]+)"?/);

    if (!match?.[1]) {
        return fallbackFileName;
    }

    return match[1].replace(/_+$/, '');
};

/**
 * Запускает скачивание blob-файла в браузере.
 * @param fileBlob - Blob-данные файла
 * @param contentDisposition - Значение заголовка Content-Disposition
 * @param fallbackFileName - Имя файла по умолчанию
 */
export const downloadBlobFile = (
    fileBlob: Blob,
    contentDisposition?: string,
    fallbackFileName?: string,
): void => {
    const objectUrl = window.URL.createObjectURL(fileBlob);
    const link = document.createElement('a');

    link.href = objectUrl;
    link.setAttribute('download', extractFileName(contentDisposition, fallbackFileName));

    document.body.appendChild(link);
    link.click();

    window.URL.revokeObjectURL(objectUrl);
    document.body.removeChild(link);
};
