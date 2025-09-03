package spentcalories

import (
	"fmt"
	"log"
	"strconv"
	"strings"
	"time"
)

// Основные константы, необходимые для расчетов.
const (
	mInKm                      = 1000 // количество метров в километре.
	minInH                     = 60   // количество минут в часе.
	stepLengthCoefficient      = 0.45 // коэффициент для расчета длины шага на основе роста.
	walkingCaloriesCoefficient = 0.5  // коэффициент для расчета калорий при ходьбе
)

// parseTraining парсит строку данных и возвращает количество шагов, вид активности и длительность тренировски
func parseTraining(data string) (int, string, time.Duration, error) {

	//Разделение строки "data" на слайс по запятым
	split := strings.Split(data, ",")
	if len(split) != 3 {
		//Если количество элементов в слайсе не равно 3, возвращаем ошибку
		return 0, "", 0, fmt.Errorf("некорректный формат вводных данных")
	}

	//Преобразование первого элемента слайса в целое число (количество шагов)
	step, err := strconv.Atoi(split[0])
	if err != nil {
		//Если преобразование не удалось, возвращаем ошибку
		return 0, "", 0, fmt.Errorf("некорректный формат количества шагов: %w", err)
	}

	if step <= 0 {
		//Проверям что количество шагов больше нуля, иначе возвращаем ошибку
		return 0, "", 0, fmt.Errorf("количество шагов должно быть больше 0")
	}

	//Парсинг третьего элемента слайса в длительность времени
	times, err := time.ParseDuration(split[2])
	if err != nil {
		//Если парсинг не удался, возвращаем ошибку
		return 0, "", 0, fmt.Errorf("некорректный формат длительности: %w", err)
	}

	if times <= 0 {
		//Проверяем что длительность времени больше нуля, иначе возвращаем ошибку
		return 0, "", 0, fmt.Errorf("длительность времени должна быть больше 0")
	}

	//Получаем вид активности из второго элемента слайса
	activity := split[1]

	return step, activity, times, nil
}

// distance рассчитывает пройденную дистанцию в километрах на основе количества шагов и роста пользователя
func distance(steps int, height float64) float64 {

	//Рассчитываем длину шага
	pace := height * stepLengthCoefficient

	//Получаем результат дистанции в метрах
	meters := pace * float64(steps)

	//Рассчитываем дистанцию в километрах
	kilometers := meters / float64(mInKm)

	return kilometers

}

// meanSpeed рассчитывает среднюю скорость движения в км/ч на основе количества шагов, роста и длитеьности времени
func meanSpeed(steps int, height float64, duration time.Duration) float64 {

	if duration <= 0 {
		//Проверяем что длительность бега больше 0, иначе возвращаем 0
		return 0
	}

	//Вычисляем дистанцию с помощью функции distance
	kilometers := distance(steps, height)

	//Рассчитываем продолжительность бега в часы
	hours := float64(duration) / float64(time.Hour)

	//Рассчитываем среднюю скорость
	speed := kilometers / hours

	return speed

}

func TrainingInfo(data string, weight, height float64) (string, error) {

	//Вызов функции parseTraining для получения количества шагов, вида активности и длительности времени
	step, activity, times, err := parseTraining(data)
	if err != nil {
		//Если вызов функции неудался, логируем и возвращаем ошибку
		log.Println("Ошибка парсинга данных:", err)
		return "", fmt.Errorf("не верный формат данных: %w", err)
	}

	//Переменная для хранения рассчитаных калорий
	var finalCalories float64

	//Рассчет калорий калорий в зависимости от типа активсности
	switch activity {
	case "Бег":
		//Расчет калорий для бега
		finalCalories, err = RunningSpentCalories(step, weight, height, times)
		if err != nil {
			//Если вызов функции неудался, логируем и возвращаем ошибку
			log.Println("Ошибка рачета калорий для бега:", err)
			return "", fmt.Errorf("не удалось рассчитать калории для бега: %w", err)
		}

	case "Ходьба":
		//Расчет калорий для ходьбы
		finalCalories, err = WalkingSpentCalories(step, weight, height, times)
		if err != nil {
			//Если вызов функции неудался, логируем и возвращаем ошибку
			log.Println("Ошибка рачета калорий для ходьбы:", err)
			return "", fmt.Errorf("не удалось рассчитать калории для ходьбы: %w", err)
		}

	default:
		//Обработка неизвестного типа тренировок
		return "", fmt.Errorf("неизвестный тип тренировки")
	}

	//Расчет длительности в часах (float64)
	hours := times.Hours()
	//Расчет пройденной дистанции в км
	finalDistace := distance(step, height)
	//Расчет средней скорости в км/ч
	finalSpeed := meanSpeed(step, height, times)

	return fmt.Sprintf("Тип тренировки: %s \nДлительность: %.2f ч. \nДистанция: %.2f км.\nСкорость: %.2f км/ч\nСожгли калорий: %.2f\n", activity, hours, finalDistace, finalSpeed, finalCalories), nil

}

// RunningSpentCalories рассчитывает количество потраченых калорий при беге
func RunningSpentCalories(steps int, weight, height float64, duration time.Duration) (float64, error) {

	//Проверяем входные данные на корректность
	if steps <= 0 {
		//Проверяем что количество шагов больше нуля, иначе возвращаем ошибку
		return 0.00, fmt.Errorf("количество шагов должно быть больше 0")
	}

	if weight <= 0 {
		//Проверяем что вес больше нуля, иначе возвращаем ошибку
		return 0.00, fmt.Errorf("вес должен быть больше 0")
	}

	if height <= 0 {
		//Проверяем что рост больше нуля, иначе возвращаем ошибку
		return 0.00, fmt.Errorf("рост должен быть больше 0")
	}

	if duration <= 0 {
		//Проверяем что длительность бега больше 0, иначе возвращаем ошибку
		return 0.00, fmt.Errorf("длительность бега должна быть больше 0")
	}

	//Рассчитываем среднюю скорость с помощью функции meanSpeed
	speed := meanSpeed(steps, height, duration)
	if speed <= 0 {
		return 0, fmt.Errorf("не удалось рассчитать скорость")
	}

	//Переводим длительность бега в минуты
	minute := float64(duration) / float64(time.Minute)

	//Рассчитываем количество калорий потраченнх при беге
	calories := (weight * speed * minute) / minInH

	return calories, nil

}

func WalkingSpentCalories(steps int, weight, height float64, duration time.Duration) (float64, error) {
	//Проверяем входные данные на корректность
	if steps <= 0 {
		//Проверяем что количество шагов больше нуля, иначе возвращаем 0.00 и ошибку
		return 0, fmt.Errorf("количество шагов должно быть больше 0")
	}

	if weight <= 0 {
		//Проверяем что вес больше нуля, иначе возвращаем 0.00 и ошибку
		return 0, fmt.Errorf("вес должен быть больше 0")
	}

	if height <= 0 {
		//Проверяем что рост больше нуля, иначе возвращаем 0.00 и ошибку
		return 0, fmt.Errorf("рост должен быть больше 0")
	}

	if duration <= 0 {
		//Проверяем что длительность бега больше 0, иначе возвращаем 0.00 и ошибку
		return 0, fmt.Errorf("длительность бега должна быть больше 0")
	}

	//Рассчитываем среднюю скорость с помощью функции meanSpeed
	speed := meanSpeed(steps, height, duration)
	if speed <= 0 {
		return 0, fmt.Errorf("не удалось рассчитать скорость")
	}
	//Переводим длительность бега в минуты
	minute := float64(duration) / float64(time.Minute)

	//Рассчитываем количество калорий потраченнх при беге
	calories := (weight * speed * minute) / minInH

	//Умножаем полученное число калорий на корректирующий коэффициент для ходьбы
	caloriesWalking := calories * walkingCaloriesCoefficient

	return caloriesWalking, nil
}
