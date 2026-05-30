/**
 * @module LandingIndex
 * @description Точка входа страницы и связывание presenter/view слоя.
 */

import { useLanding } from './hooks/useLanding';
import { LandingView } from './views/landing';

/**
 * Контейнер лендинга, связывающий presenter и view.
 * @returns {JSX.Element} Страница лендинга.
 */
const Landing = () => {
    const viewModel = useLanding();

    return <LandingView {...viewModel} />;
};

export default Landing;
