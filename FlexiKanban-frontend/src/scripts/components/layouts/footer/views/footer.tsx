/**
 * @module ViewsFooter
 * @description Компонент представления и UI-структура соответствующей части приложения.
 */

import React from 'react';
import { Link } from 'react-router-dom';

import { APP_CONTACTS, COPYRIGHT_TEXT, DOCUMENTS, FOOTER_SECTIONS, NAVIGATION_LINKS } from '../constants/footer';
import { FooterSectionType } from '../types/footer';
import { useToast } from '../../../../context/useToast';

/**
 * Основной компонент футера приложения.
 * @returns JSX-элемент футера
 */
const Footer: React.FC = () => {
    const { addToast } = useToast();

    /**
     * Копирует значение в буфер обмена, с fallback для браузеров без Clipboard API.
     * @param value - Значение, которое нужно скопировать
     */
    const handleCopy = async (value: string) => {
        try {
            if (navigator.clipboard) {
                await navigator.clipboard.writeText(value);
            } else {
                const el = document.createElement('textarea');
                el.value = value;
                el.style.cssText = 'position:fixed;opacity:0';
                document.body.appendChild(el);
                el.focus();
                el.select();
                document.execCommand('copy');
                document.body.removeChild(el);
            }

            addToast(`Скопировано: ${value}`, 'success');
        } catch {
            addToast('Не удалось скопировать', 'error');
        }
    };

    /**
     * Рендерит содержимое секции футера по её типу.
     * @param sectionType - Тип секции футера
     * @returns JSX-элементы секции
     */
    const renderSectionContent = (sectionType: FooterSectionType) => {
        switch (sectionType) {
            case 'navigation':
                return NAVIGATION_LINKS.map(({ path, label, icon }) => (
                    <li key={path}>
                        <Link to={path} className="footer__link">
                            <span className="material-icons">{icon}</span>
                            {label}
                        </Link>
                    </li>
                ));

            case 'contacts':
                return APP_CONTACTS.map(({ type, value, icon }) => (
                    <li key={type}>
                        <button type="button" className="footer__contact" onClick={() => handleCopy(value)}>
                            <span className="material-icons">{icon}</span>
                            {value}
                        </button>
                    </li>
                ));

            case 'documents':
                return DOCUMENTS.map(({ path, label, icon }) => (
                    <li key={path}>
                        <a
                            href={path}
                            target="_blank"
                            rel="noopener noreferrer"
                            className="footer__link"
                        >
                            <span className="material-icons">{icon}</span>
                            {label}
                        </a>
                    </li>
                ));

            default:
                return null;
        }
    };

    return (
        <footer className="footer">
            <div className="footer__content">
                {FOOTER_SECTIONS.map(({ title, icon, type }) => (
                    <div className="footer__section" key={title}>
                        <h3 className="footer__title">
                            <span className="material-icons">{icon}</span>
                            {title}
                        </h3>
                        <ul className="footer__list">
                            {renderSectionContent(type)}
                        </ul>
                    </div>
                ))}
            </div>

            <div className="footer__bottom">
                <div className="footer__decorative-line" />
                <div className="footer__bottom-inner">
                    <p>{COPYRIGHT_TEXT}</p>
                </div>
            </div>
        </footer>
    );
};

export default Footer;
