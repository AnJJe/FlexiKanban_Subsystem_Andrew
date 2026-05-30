/**
 * @module BoardIndex
 * @description Точка входа страницы и связывание presenter/view слоя.
 */

import { useBoardPresenter } from './hooks/useBoard';
import { BoardPageView } from './views/BoardPage';

const BoardPage = () => {
    const props = useBoardPresenter();
    return <BoardPageView {...props} />;
};

export default BoardPage;
