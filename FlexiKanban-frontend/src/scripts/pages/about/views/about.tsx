/**
 * @module ViewsAbout
 * @description Компонент представления и UI-структура соответствующей части приложения.
 */

import { motion } from 'framer-motion';

import { AboutViewProps } from '../types/about';
import styles from './about.module.scss';

/**
 * Компонент представления страницы "О нас", отображающий информацию о компании, ключевые ценности,
 * используемые инструменты и контактные данные с интерактивными элементами.
 *
 * @component
 * @param {AboutViewProps} props - Пропсы для отображения страницы About
 * @returns {JSX.Element} Возвращает JSX-элемент страницы "О нас"
 * @example
 * return <AboutView {...props} />
 */
export const AboutView = ({
    strongPoints,
    tools,
    pageTitle,
    contactEmail,
    content,
    icons,
    animation,
}: AboutViewProps) => {
    return (
        <motion.div
            className={styles.page}
            initial={animation.page.initial}
            animate={animation.page.animate}
            exit={animation.page.exit}
        >
            <section className={styles.hero}>
                <motion.h1
                    className={styles.title}
                    initial={animation.title.initial}
                    animate={animation.title.animate}
                    transition={animation.title.transition}
                >
                    {pageTitle}
                </motion.h1>
                <div className={styles.titleUnderline}></div>
            </section>

            <motion.section
                className={styles.contentSection}
                variants={animation.contentSection}
                initial="hidden"
                animate="visible"
            >
                <div className={`${styles.decorativeShape} ${styles.decorativeShapePrimary}`}></div>
                <div className={`${styles.decorativeShape} ${styles.decorativeShapeSecondary}`}></div>

                <div className={styles.grid}>
                    <motion.div
                        className={styles.textBlock}
                        initial={animation.missionBlock.initial}
                        animate={animation.missionBlock.animate}
                        transition={animation.missionBlock.transition}
                    >
                        <h2 className={styles.sectionTitle}>{content.missionTitle}</h2>
                        <p className={styles.description}>{content.missionDescription}</p>
                    </motion.div>

                    <motion.div
                        className={styles.valuesGrid}
                        initial="hidden"
                        animate="visible"
                        variants={animation.valuesGrid}
                    >
                        {strongPoints.map((value, index) => (
                            <motion.div
                                key={value}
                                className={styles.valueCard}
                                variants={animation.valueCard.variants}
                                whileHover={animation.valueCard.hover}
                                whileTap={animation.valueCard.tap}
                                transition={{
                                    ...animation.valueCard.transition,
                                    delay: index * 0.05,
                                }}
                            >
                                <span className={`material-icons ${styles.valueIcon}`}>{icons.star}</span>
                                <span className={styles.valueText}>{value}</span>
                            </motion.div>
                        ))}
                    </motion.div>
                </div>
            </motion.section>

            <section className={styles.toolsSection}>
                <h2 className={styles.toolsTitle}>{content.toolsTitle}</h2>
                <div className={styles.toolsGrid}>
                    {tools.map((tool) => (
                        <motion.div
                            key={tool}
                            className={styles.toolCard}
                            whileHover={animation.toolCard.hover}
                        >
                            <span className={`material-icons ${styles.toolIcon}`}>
                                {icons.widgets}
                            </span>
                            <h3 className={styles.toolLabel}>{tool}</h3>
                        </motion.div>
                    ))}
                </div>
            </section>

            <motion.section
                className={styles.ctaSection}
                initial={animation.cta.initial}
                animate={animation.cta.animate}
                transition={animation.cta.transition}
                whileHover={animation.cta.hover}
            >
                <p className={styles.ctaText}>{content.ctaDescription}</p>
                <motion.a
                    href={`mailto:${contactEmail}`}
                    className={styles.ctaLink}
                    whileHover={animation.emailLink.hover}
                >
                    <span className={`material-icons ${styles.ctaLinkIcon}`}>{icons.email}</span>
                    {content.contactLinkLabel} - {contactEmail}
                </motion.a>
            </motion.section>
        </motion.div>
    );
};
