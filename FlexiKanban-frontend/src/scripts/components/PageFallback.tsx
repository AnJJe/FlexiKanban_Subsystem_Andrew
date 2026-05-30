/**
 * @module PageFallback
 * @description Легковесный fallback для React.Suspense при ленивой загрузке страниц.
 * Не импортирует MUI и другие тяжёлые зависимости, чтобы не раздувать основной бандл.
 */
import React from 'react';

/** CSS-стили инлайн, чтобы не создавать отдельный scss-файл ради одного компонента */
const containerStyle: React.CSSProperties = {
    display: 'flex',
    flexDirection: 'column',
    gap: 16,
    padding: '2rem',
    width: '100%',
    minHeight: '60vh',
    boxSizing: 'border-box',
};

const barStyle: React.CSSProperties = {
    height: 14,
    borderRadius: 8,
    background: 'var(--skeleton-bg, rgba(128,128,128,0.12))',
    animation: 'pageFallbackPulse 1.2s ease-in-out infinite',
};

/**
 * Минимальный placeholder, отображаемый пока lazy-чанк страницы загружается.
 * Важно: не используем MUI Skeleton, чтобы этот компонент оставался в основном бандле
 * и не тянул за собой тяжёлые зависимости.
 */
export const PageFallback: React.FC = () => (
    <>
        {/* keyframes для пульсации — вставляем один раз через <style> */}
        <style>{`
            @keyframes pageFallbackPulse {
                0%, 100% { opacity: 0.4; }
                50% { opacity: 0.8; }
            }
        `}</style>
        <div style={containerStyle}>
            <div style={{ ...barStyle, width: '35%', height: 28 }} />
            <div style={{ ...barStyle, width: '55%' }} />
            <div style={{ ...barStyle, width: '80%' }} />
            <div style={{ ...barStyle, width: '45%' }} />
        </div>
    </>
);
