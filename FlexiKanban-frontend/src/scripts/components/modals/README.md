# Modal Components

Единый shared-слой модалок для FlexiKanban.

## Что находится в этой папке

`src/scripts/components/modals/` хранит только переиспользуемые примитивы:

- `BaseModal` — базовая обёртка над `Dialog`
- `ModalButtons` — унифицированные кнопки действий
- `modal-styles` — общие `sx`-токены для диалогов
- `DeleteConfirmationModal` — общее подтверждение удаления
- `index.ts` — публичная точка входа

Feature/page-специфичные модалки живут рядом со своей фичей:

- `src/scripts/pages/projects/components/CreateProjectModal.tsx`
- `src/scripts/pages/project/components/CreateBoardModal.tsx`
- `src/scripts/pages/board/components/TaskDetailModal.tsx`

Их не нужно переносить в shared-папку, если они используются только в одной предметной области.

## Правило импорта

Всегда импортируйте shared-модалки через единый barrel:

```tsx
import {
    BaseModal,
    CancelButton,
    PrimaryButton,
    DeleteConfirmationModal,
    INPUT_SX,
    SELECT_MENU_PROPS,
} from '../../../components/modals';
```

Не импортируйте из внутренних файлов вроде `components/modals/BaseModal` или `components/modals/modal-styles`, если в этом нет отдельной технической причины.

## Базовый пример

```tsx
import { TextField } from '@mui/material';
import {
    BaseModal,
    CancelButton,
    PrimaryButton,
    INPUT_SX,
} from '../../../components/modals';

<BaseModal
    open={open}
    onClose={handleClose}
    title="Создать сущность"
    actions={(
        <>
            <CancelButton onClick={handleClose} />
            <PrimaryButton onClick={handleSubmit}>Сохранить</PrimaryButton>
        </>
    )}
>
    <TextField
        label="Название"
        value={title}
        onChange={(event) => setTitle(event.target.value)}
        fullWidth
        sx={INPUT_SX}
    />
</BaseModal>
```

## Сброс локального state

`BaseModal` по умолчанию остаётся смонтированной, поэтому формы должны сами сбрасывать локальный draft при закрытии.

Рекомендуемый паттерн:

```tsx
useEffect(() => {
    if (!open) {
        resetForm();
    }
}, [open]);
```

Если форма использует собственный `handleClose`, в нём тоже можно держать локальный reset до вызова внешнего `onClose`.

## Когда использовать BaseModal

Используйте `BaseModal`, если нужно:

- сохранить единый визуал диалогов;
- переиспользовать типовые кнопки и общие `sx`;
- передать локальные `className` или `dialogProps`, не ломая общую структуру.

Не обходите `BaseModal` прямым `Dialog`, если задача решается через `contentClassName`, `actionsClassName`, `contentSx` или `dialogProps`.

## SplitModalActions

`SplitModalActions` нужен для футера, где деструктивное действие стоит отдельно слева, а основные кнопки — справа.

```tsx
import {
    SplitModalActions,
    DeleteButton,
    CancelButton,
    PrimaryButton,
} from '../../../components/modals';

<BaseModal
    open={open}
    onClose={onClose}
    title="Редактирование"
    actions={(
        <SplitModalActions
            leftAction={<DeleteButton onClick={handleDelete} />}
            rightActions={(
                <>
                    <CancelButton onClick={onClose} />
                    <PrimaryButton onClick={handleSave}>Сохранить</PrimaryButton>
                </>
            )}
        />
    )}
>
    {children}
</BaseModal>
```

## Что считается smell

- глубокие импорты из внутренних modal-файлов;
- ручное дублирование `Dialog` там, где подходит `BaseModal`;
- инлайн-стили, которые уже можно вынести в shared modal tokens;
- формы, которые повторно открываются со старым state после закрытия.
