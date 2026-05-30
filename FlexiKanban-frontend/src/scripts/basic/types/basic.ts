/**
 * @module TypesBasic
 * @description Набор типов и интерфейсов соответствующей части приложения.
 */

import { TargetAndTransition, Transition } from "framer-motion";

/**
 * Базовый интерфейс для анимационных состояний компонента
 * @interface AnimationPhase
 *
 * @property {TargetAndTransition} INITIAL - Начальное состояние анимации
 * @property {TargetAndTransition} ANIMATE - Активное состояние анимации
 * @property {TargetAndTransition} [EXIT] - Состояние при размонтировании
 * @property {Transition} [TRANSITION] - Параметры перехода
 * @property {TargetAndTransition} [HOVER] - Состояние при наведении
 */
export interface AnimationPhase {
    INITIAL: TargetAndTransition;
    ANIMATE: TargetAndTransition;
    EXIT?: TargetAndTransition;
    TRANSITION?: Transition;
    HOVER?: TargetAndTransition;
}
