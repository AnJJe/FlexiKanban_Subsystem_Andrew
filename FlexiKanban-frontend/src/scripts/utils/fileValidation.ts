/**
 * @module UtilsFileValidation
 * @description Общие ограничения и клиентская валидация файловых загрузок.
 * Модуль синхронизирован с актуальными лимитами backend-сервисов.
 */

const BYTES_IN_MEBIBYTE = 1024 * 1024;
const PREVIEWABLE_PROJECT_AVATAR_EXTENSIONS = new Set(['.jpg', '.jpeg', '.png', '.svg']);

/**
 * Ограничения выбора файла на клиенте.
 */
export interface FileSelectionConstraints {
    /** Список допустимых расширений файла в нижнем регистре. */
    allowedExtensions: string[];
    /** Список допустимых MIME-типов в нижнем регистре. */
    allowedMimeTypes?: string[];
    /** Строка для атрибута `accept` у `<input type="file" />`. */
    accept: string;
    /** Подсказка для UI о допустимых форматах и лимитах. */
    hint: string;
    /** Максимальный размер файла в байтах. */
    maxFileSizeBytes: number;
    /** Максимальное количество файлов в текущей сущности. */
    maxFilesCount?: number;
    /** Максимальная ширина изображения в пикселях. */
    maxWidth?: number;
    /** Максимальная высота изображения в пикселях. */
    maxHeight?: number;
    /** Максимально допустимое общее число пикселей изображения. */
    maxTotalPixels?: number;
}

interface FileValidationOptions {
    /** Количество уже загруженных файлов у текущей сущности. */
    currentFilesCount?: number;
}

/**
 * Ограничения для аватара профиля из `user-service`.
 */
export const PROFILE_AVATAR_FILE_CONSTRAINTS: FileSelectionConstraints = {
    allowedExtensions: ['.png', '.jpg', '.jpeg'],
    allowedMimeTypes: ['image/png', 'image/jpeg', 'image/jpg'],
    accept: '.png,.jpg,.jpeg',
    hint: 'Макс. размер: 5 МБ. Форматы: PNG, JPG, JPEG. До 4096×4096 px.',
    maxFileSizeBytes: 5 * BYTES_IN_MEBIBYTE,
    maxWidth: 4096,
    maxHeight: 4096,
    maxTotalPixels: 16_777_216,
};

/**
 * Ограничения для аватара проекта из `project-service`.
 */
export const PROJECT_AVATAR_FILE_CONSTRAINTS: FileSelectionConstraints = {
    allowedExtensions: ['.jpg', '.jpeg', '.png', '.heic', '.heif', '.svg'],
    accept: '.jpg,.jpeg,.png,.heic,.heif,.svg',
    hint: 'Макс. размер: 20 МБ. Форматы: JPG, JPEG, PNG, HEIC, HEIF, SVG.',
    maxFileSizeBytes: 20 * BYTES_IN_MEBIBYTE,
};

/**
 * Ограничения для файлов проекта, доски и задачи из `project-service`.
 */
export const PROJECT_ENTITY_FILE_CONSTRAINTS: FileSelectionConstraints = {
    allowedExtensions: ['.jpg', '.jpeg', '.png', '.heic', '.heif', '.pdf', '.svg', '.zip'],
    accept: '.jpg,.jpeg,.png,.heic,.heif,.pdf,.svg,.zip',
    hint: 'Макс. размер: 20 МБ. Форматы: JPG, JPEG, PNG, HEIC, HEIF, PDF, SVG, ZIP. До 50 файлов.',
    maxFileSizeBytes: 20 * BYTES_IN_MEBIBYTE,
    maxFilesCount: 50,
};

/**
 * Проверяет, сможет ли браузер показать предпросмотр аватара проекта.
 * HEIC/HEIF разрешены backend-ом, но не везде стабильно рендерятся в браузере.
 * @param file - Выбранный файл аватара проекта
 * @returns `true`, если можно безопасно показать локальный предпросмотр
 */
export const canPreviewProjectAvatar = (file: File): boolean => (
    PREVIEWABLE_PROJECT_AVATAR_EXTENSIONS.has(getFileExtension(file.name))
);

/**
 * Валидирует выбранный файл по frontend-ограничениям, синхронизированным с backend.
 * @param file - Выбранный пользователем файл
 * @param constraints - Набор ограничений для текущего сценария загрузки
 * @param options - Дополнительный контекст проверки
 * @returns Сообщение об ошибке или `null`, если файл проходит проверку
 */
export const validateSelectedFile = async (
    file: File,
    constraints: FileSelectionConstraints,
    options?: FileValidationOptions,
): Promise<string | null> => {
    const currentFilesCount = options?.currentFilesCount ?? 0;

    if (constraints.maxFilesCount !== undefined && currentFilesCount >= constraints.maxFilesCount) {
        return `Можно загрузить не больше ${constraints.maxFilesCount} файлов.`;
    }

    if (file.size <= 0) {
        return 'Файл пустой.';
    }

    if (file.size > constraints.maxFileSizeBytes) {
        return `Размер файла не должен превышать ${formatSizeInMiB(constraints.maxFileSizeBytes)}.`;
    }

    const extension = getFileExtension(file.name);
    if (!constraints.allowedExtensions.includes(extension)) {
        return `Поддерживаются только ${formatExtensionList(constraints.allowedExtensions)}.`;
    }

    if (
        constraints.allowedMimeTypes &&
        file.type &&
        !constraints.allowedMimeTypes.includes(file.type.toLowerCase())
    ) {
        return `Поддерживаются только ${formatExtensionList(constraints.allowedExtensions)}.`;
    }

    if (
        constraints.maxWidth !== undefined &&
        constraints.maxHeight !== undefined &&
        constraints.maxTotalPixels !== undefined
    ) {
        const imageValidationError = await validateImageDimensions(
            file,
            constraints.maxWidth,
            constraints.maxHeight,
            constraints.maxTotalPixels,
        );

        if (imageValidationError) {
            return imageValidationError;
        }
    }

    return null;
};

/**
 * Возвращает расширение файла в нижнем регистре.
 * @param fileName - Имя файла
 * @returns Расширение с точкой или пустая строка
 */
const getFileExtension = (fileName: string): string => {
    const lastDotIndex = fileName.lastIndexOf('.');

    if (lastDotIndex < 0) {
        return '';
    }

    return fileName.slice(lastDotIndex).toLowerCase();
};

/**
 * Форматирует лимит размера в человекочитаемый вид.
 * @param sizeInBytes - Размер в байтах
 * @returns Строка вида `5 МБ`
 */
const formatSizeInMiB = (sizeInBytes: number): string => (
    `${Math.round(sizeInBytes / BYTES_IN_MEBIBYTE)} МБ`
);

/**
 * Форматирует список расширений для пользовательского сообщения.
 * @param extensions - Список расширений с точкой
 * @returns Строка вида `JPG, PNG и PDF`
 */
const formatExtensionList = (extensions: string[]): string => {
    const normalized = extensions.map((extension) => extension.replace('.', '').toUpperCase());

    if (normalized.length <= 1) {
        return normalized[0] ?? 'поддерживаемые форматы';
    }

    if (normalized.length === 2) {
        return `${normalized[0]} и ${normalized[1]}`;
    }

    return `${normalized.slice(0, -1).join(', ')} и ${normalized[normalized.length - 1]}`;
};

/**
 * Проверяет размеры изображения без загрузки файла на сервер.
 * @param file - Изображение, выбранное пользователем
 * @param maxWidth - Максимально допустимая ширина
 * @param maxHeight - Максимально допустимая высота
 * @param maxTotalPixels - Максимально допустимое общее число пикселей
 * @returns Сообщение об ошибке или `null`, если размеры допустимы
 */
const validateImageDimensions = async (
    file: File,
    maxWidth: number,
    maxHeight: number,
    maxTotalPixels: number,
): Promise<string | null> => {
    try {
        const { width, height } = await readImageDimensions(file);

        if (width > maxWidth || height > maxHeight || width * height > maxTotalPixels) {
            return `Изображение не должно превышать ${maxWidth}×${maxHeight} пикселей.`;
        }

        return null;
    } catch {
        return 'Не удалось прочитать изображение.';
    }
};

/**
 * Считывает натуральные размеры изображения через локальный object URL.
 * @param file - Изображение, выбранное пользователем
 * @returns Объект с шириной и высотой изображения
 */
const readImageDimensions = (file: File): Promise<{ width: number; height: number }> => (
    new Promise((resolve, reject) => {
        const objectUrl = URL.createObjectURL(file);
        const image = new Image();

        image.onload = () => {
            const width = image.naturalWidth;
            const height = image.naturalHeight;

            // Освобождаем object URL, чтобы не держать лишние blob-ссылки в памяти.
            URL.revokeObjectURL(objectUrl);
            resolve({ width, height });
        };

        image.onerror = () => {
            // Даже при ошибке загрузки очищаем временный object URL.
            URL.revokeObjectURL(objectUrl);
            reject(new Error('image-load-failed'));
        };

        image.src = objectUrl;
    })
);
