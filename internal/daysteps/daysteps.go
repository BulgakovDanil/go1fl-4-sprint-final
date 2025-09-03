package daysteps

import (
	"fmt"
	"log"
	"strconv"
	"strings"
	"time"

	"github.com/Yandex-Practicum/tracker/internal/spentcalories"
)

const (
	// Длина одного шага в метрах
	stepLength = 0.65
	// Количество метров в одном километре
	mInKm = 1000
)

// parsePackage парсит строку данных и возвращает количество шагов и длительность тренировски
func parsePackage(data string) (int, time.Duration, error) {

	//Разделение строки "data" на слайс по запятым
	split := strings.Split(data, ",")
	if len(split) != 2 {
		return 0, 0, fmt.Errorf("некорректный формат вводных данных")
	}

	//Преобразование первого элемента слайса в целое число (количество шагов)
	step, err := strconv.Atoi(split[0])
	if err != nil {
		//Если преобразование не удалось, возвращаем ошибку
		return 0, 0, fmt.Errorf("некорректный формат количества шагов: %w", err)
	}

	if step <= 0 {
		//Проверяем что количество шагов больше нуля, иначе возвращаем ошибку
		return 0, 0, fmt.Errorf("количество шагов должно быть больше 0")
	}

	//Парсинг длительности времени из второго элемента слайса
	times, err := time.ParseDuration(split[1])
	if err != nil {
		//Если парсинг не удался, возвращаем ошибку
		return 0, 0, fmt.Errorf("некорректный формат длительности: %w", err)
	}

	if times <= 0 {
		//Проверяем что длительность времени больше нуля, иначе возвращаем ошибку
		return 0, 0, fmt.Errorf("длительность времени должна быть больше 0")
	}

	return step, times, nil
}

// DayActionInfo функция рассчитывает пройденную дистанцию и потраченные калории на основе шагов пользователя
func DayActionInfo(data string, weight, height float64) string {

	//Вызов функции parsePackage для получения количества шагов и длительности времени
	step, times, err := parsePackage(data)
	if err != nil {
		//Если вызвать не удалось, выводим ошибку и возвращаем пустую строку
		log.Println("ошибка парсинга данных:", err)
		return ""
	}

	if step <= 0 {
		//Проверяем что количество шагов больше нуля, иначе возвращаем пустую строку
		return ""
	}

	//Рассчитываем дистанцию в метрах
	meters := float64(step) * stepLength

	//Рассчитываем дистанцию в километрах
	kilometers := meters / float64(mInKm)

	//Вызов функции WalkingSpentCalories для рассчета сожженных калорий
	calories, err := spentcalories.WalkingSpentCalories(step, weight, height, times)
	if err != nil {
		//Если вызвать не удалось, выводим ошибку и возвращаем пустую строку
		log.Println("ошибка расчета калорий:", err)
		return ""
	}

	return fmt.Sprintf("Количество шагов: %d.\nДистанция составила %.2f км.\nВы сожгли %.2f ккал.\n", step, kilometers, calories)

}
