package daysteps

import (
	"errors"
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

func parsePackage(data string) (int, time.Duration, error) {
	// TODO: реализовать функцию

	subData := strings.Split(data, ",") // 1. Разделим строку data на слайс строк.

	if len(subData) != 2 { // 2. Проверим, чтобы длина слайса была равна 2 (количество шагов и продолжительность).
		return 0, 0, errors.New("Количество параметров во входной строке отличатеся от 2. Ожидается ровно 2")
	}

	steps, err := strconv.Atoi(subData[0]) // 3. Преобразуем первый элемент слайса в int с обработкой ошибок
	if err != nil {
		return 0, 0, errors.New("ошибка при парсинге количества шагов")
	}

	if steps <= 0 { //4. Проверяем, что количество шагов больше 0
		return 0, 0, errors.New("количество шагов должно быть больше 0")
	}

	timer, err := time.ParseDuration(subData[1]) //5. Преобразование второй подстроки слайса (длителность тренировки)
	if err != nil {
		return 0, 0, errors.New("Ошибка расчета длительности тренировки")
	}

	if timer <= 0 { //2. Проверяем, что продолжительность больше 0
		return 0, 0, errors.New("Продолжительность тренировки должна быть больше 0")
	}

	return steps, timer, nil //6. Возврат функции, если ошибок не было

}

func DayActionInfo(data string, weight, height float64) string {
	// TODO: реализовать функцию

	steps, timer, err := parsePackage(data) // 1. Получаем данные о количестве шагов и продолжительности прогулки

	if err != nil {
		log.Println("ошибка при определении количества шагов")
		return ""
	}

	if steps <= 0 { //2. Проверяем, что количество шагов больше 0
		return ""
	}

	distM := float64(steps) * stepLength //3. Вычисляем дистанцию в метрах

	distKM := distM / mInKm // 4. Переводим дистанцию в километры

	// WalkingSpentCalories(steps int, weight, height float64, duration time.Duration)

	calSpent, err := spentcalories.WalkingSpentCalories(steps, weight, height, timer) // 5. Вычисляем количество потраченных калорий

	if calSpent <= 0 { //2. Проверяем, что количество калорий больше 0
		log.Println("Количество калорий отрицательное, либо равно нулю")
		return ""
	}

	result := fmt.Sprintf( // 6. Формируем строку для возврата
		"Количество шагов: %d.\nДистанция составила %.2f км.\nВы сожгли %.2f ккал.\n",
		steps,
		distKM,
		calSpent,
	)

	return result
}
