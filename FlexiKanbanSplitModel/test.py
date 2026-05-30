from ml.inference import SplitPredictor
from loguru import logger

# Отключаем лишние логи, чтобы видеть только результат
logger.remove() 

print("Загрузка моделей (это займет пару секунд)...")
# Загружаем обе модели
predictor_en = SplitPredictor(lang="en")
predictor_ru = SplitPredictor(lang="ru")
print("Модели готовы!\n" + "-"*40)

# Тестируем английскую
task_en = "kanban split: Color the button red and divide it by two"
print(f"[EN] Исходная задача: {task_en}")
result_en = predictor_en.predict(task_en)
print(f"[EN] Результат:")
for i, subtask in enumerate(result_en, 1):
    print(f"  {i}. {subtask}")

print("-" * 40)

# Тестируем русскую
task_ru = "kanban split: Сделай кнопку синей, а затем удали ее"
print(f"[RU] Исходная задача: {task_ru}")
result_ru = predictor_ru.predict(task_ru)
print(f"[RU] Результат:")
for i, subtask in enumerate(result_ru, 1):
    print(f"  {i}. {subtask}")