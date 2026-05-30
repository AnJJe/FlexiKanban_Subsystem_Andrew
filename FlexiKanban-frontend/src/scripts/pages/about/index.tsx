/**
 * @module AboutIndex
 * @description Точка входа страницы и связывание presenter/view слоя.
 */

import { useAbout } from './hooks/useAbout';
import { AboutView } from './views/about';

/**
 * Контейнер страницы About, соединяющий хук с представлением
 * @component
 * @returns {JSX.Element} Возвращает JSX-элемент страницы About
 */
const About = () => {
    const viewModel = useAbout();

    return <AboutView {...viewModel} />;
};

export default About;
