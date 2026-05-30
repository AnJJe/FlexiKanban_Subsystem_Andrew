/**
 * @module ViewsContacts
 * @description Компонент представления и UI-структура соответствующей части приложения.
 */

import { motion } from 'framer-motion';

import { ContactItemType, ContactSection, ContactsViewProps } from '../types/contact';
import styles from './contacts.module.scss';

/**
 * Компонент представления страницы контактов, отображающий контактную информацию организации
 * с анимированными элементами и разбивкой по категориям.
 *
 * @component
 * @param {ContactsViewProps} props - Пропсы с данными для отображения
 * @returns {JSX.Element} Возвращает JSX-элемент страницы "Контакты"
 * @example
 * return <ContactsView {...contactsData} />
 */
export const ContactsView = ({
    sections,
    categories,
    icons,
    content,
    animation,
}: ContactsViewProps) => {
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
                    {content.title}
                </motion.h1>
                <div className={styles.titleUnderline}></div>
            </section>

            <motion.section
                className={styles.contentSection}
                variants={animation.content}
                initial="hidden"
                animate="visible"
            >
                <div className={styles.grid}>
                    {sections.map((section: ContactSection) => (
                        <div key={section.id} className={styles.sectionCard}>
                            <motion.h2
                                className={styles.sectionTitle}
                                whileHover={animation.sectionTitle.hover}
                            >
                                <span className={`material-icons ${styles.sectionTitleIcon}`}>
                                    {section.category === categories.email
                                        ? icons.mail
                                        : icons.social}
                                </span>
                                {section.category}
                            </motion.h2>

                            <div className={styles.items}>
                                {section.items.map((item: ContactItemType) => (
                                    <motion.div
                                        key={item.id}
                                        className={styles.item}
                                        whileHover={animation.item.hover}
                                    >
                                        <div className={styles.itemLabel}>
                                            <span className={`material-icons ${styles.itemLabelIcon}`}>
                                                {item.icon || icons.default}
                                            </span>
                                            {item.label}
                                        </div>
                                        {item.link ? (
                                            <a
                                                href={item.link}
                                                target="_blank"
                                                rel="noopener noreferrer"
                                                className={styles.link}
                                            >
                                                {item.value}
                                            </a>
                                        ) : (
                                            <a
                                                href={`mailto:${item.value}`}
                                                className={styles.link}
                                            >
                                                {item.value}
                                            </a>
                                        )}
                                    </motion.div>
                                ))}
                            </div>
                        </div>
                    ))}
                </div>
            </motion.section>

            <motion.section
                className={styles.additionalInfo}
                initial={animation.additionalInfo.initial}
                animate={animation.additionalInfo.animate}
                transition={animation.additionalInfo.transition}
                whileHover={animation.additionalInfo.hover}
            >
                <span className={`material-icons ${styles.additionalInfoIcon}`}>{icons.responseTime}</span>
                <p className={styles.additionalInfoText}>{content.additionalInfo}</p>
                <div className={styles.additionalInfoDecor}></div>
            </motion.section>
        </motion.div>
    );
};
