/**
 * @module SrcBefore
 * @description Вспомогательный модуль, используемый перед инициализацией приложения.
 */

export const before = () => {
    // Инициализация при загрузке
    document.addEventListener('DOMContentLoaded', () => {
        const splashScreen = document.getElementById('splash-screen');
        const loader = document.querySelector('.splash-screen__loader');

        // Функция для создания эффекта искр
        function createSparkEffect(container: HTMLElement) {
            const sparkCount = 20; // Количество создаваемых искр
            for (let i = 0; i < sparkCount; i++) {
                const spark = document.createElement('div');
                spark.classList.add('spark');

                // Случайное смещение по оси X от -50px до 50px (для имитации разлёта искр)
                const randX = Math.random() * 100 - 50;
                spark.style.setProperty('--tx', `${randX}px`);

                // Случайная задержка анимации до 0.5s
                const delay = Math.random() * 0.5;
                spark.style.animationDelay = `${delay}s`;

                // Случайное горизонтальное положение внутри контейнера лоадера
                spark.style.left = `${Math.random() * container.offsetWidth}px`;

                container.appendChild(spark);
            }
            // Удаляем контейнер (лоадер с искрами) через 2 секунды после старта анимации
            setTimeout(() => {
                container.remove();
            }, 2000);
        }

        // Через 4 секунды запускаем эффекты сплеш-скрина
        setTimeout(() => {
            // Добавляем класс для запуска анимации "пламени" на лоадере
            loader?.classList.add('ignite');

            // Через 800 мс (после начала анимации пламени) запускаем эффект искр
            setTimeout(() => {
                if (loader) createSparkEffect(loader as HTMLElement);
            }, 800);

            // Скрываем сплеш-скрин (предполагается, что .hidden содержит необходимые transition)
            splashScreen?.classList.add('hidden');

            const removeSplash = () => {
                splashScreen?.remove();
            };

            splashScreen?.addEventListener('transitionend', removeSplash);

            // Запасной вариант: удаляем через 1 с, если transitionend не срабатывает
            setTimeout(removeSplash, 1000);
        }, 4000);
    });
};
