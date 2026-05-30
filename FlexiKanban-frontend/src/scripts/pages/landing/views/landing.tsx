/**
 * @module ViewsLanding
 * @description Компонент представления и UI-структура соответствующей части приложения.
 */

import { Link } from 'react-router-dom';

import type { LandingFeature, LandingViewProps } from '../types/landing';
import s from './landing.module.scss';

/**
 * Компонент LandingView.
 * @param {LandingViewProps} props - Данные лендинга для отображения.
 * @returns {JSX.Element} Разметка лендинга.
 */
export const LandingView = ({ hero, features }: LandingViewProps) => {
    return (
        <div className={s.page}>
            <div className={s.hero}>
                <h1 className={s.title}>{hero.title}</h1>
                <p className={s.description}>{hero.description}</p>
                <Link to={hero.cta.to} className={s.cta}>
                    {hero.cta.label}
                </Link>
            </div>

            <div className={s.features}>
                {features.map((feature: LandingFeature) => (
                    <div key={feature.id} className={s.featureCard}>
                        <h3 className={s.featureTitle}>{feature.title}</h3>
                        <p className={s.featureDescription}>{feature.description}</p>
                    </div>
                ))}
            </div>
        </div>
    );
};
