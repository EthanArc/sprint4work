package spentcalories

import (
	"errors"
	"fmt"
	"log"
	"strconv"
	"strings"
	"time"
)

// Основные константы, необходимые для расчетов.
const (
	// lenStep                    = 0.65 // средняя длина шага.
	mInKm                      = 1000 // количество метров в километре.
	minInH                     = 60   // количество минут в часе.
	stepLengthCoefficient      = 0.45 // коэффициент для расчета длины шага на основе роста.
	walkingCaloriesCoefficient = 0.5  // коэффициент для расчета калорий при ходьбе
)

func parseTraining(data string) (int, string, time.Duration, error) {
	// TODO: реализовать функцию

	subData := strings.Split(data, ",") // 1. Разделим строку data на слайс строк.

	if len(subData) != 3 { // 2. Проверим, чтобы длина слайса была равна 3 (количество шагов, вид активности, продолжительность).
		return 0, "", 0, errors.New("количество параметров отличатеся от 3")
	}

	steps, err := strconv.Atoi(subData[0]) // 3. Преобразуем первый элемент слайса в int с обработкой ошибок
	if err != nil {
		return 0, "", 0, errors.New("ошибка при парсинге количества шагов")
	}

	timer, err := time.ParseDuration(subData[2]) //4. Преобразование третьей подстроки слайса (длительность тренировки)
	if err != nil {
		return 0, "", 0, errors.New("ошибка расчета длительности тренировки")
	}

	activType := subData[1] // Вид активности, полученная при вызове функции

	if (timer <= 0) || (steps <= 0) { // Проверяем, что продолжительность больше 0
		return 0, "", 0, errors.New("Продолжительность тренировки и количество шагов должны быть больше 0")
	}

	return steps, activType, timer, nil // 5. Возврат, если ошибок не было

}

func distance(steps int, height float64) float64 {
	// TODO: реализовать функцию

	stepLength := height * stepLengthCoefficient // 1. Расчитаем длину шага

	distM := float64(steps) * stepLength // 2. Расчитаем пройденную дистанцию в метрах

	distKm := distM / mInKm // 3. Переведем пройденную дистанцию в километры

	return distKm

}

func meanSpeed(steps int, height float64, duration time.Duration) float64 {
	// TODO: реализовать функцию

	if duration <= 0 { // 1. Проверяем, что длительность тренировки больше нуля
		return 0.0
	}

	distKm := distance(steps, height) // 2. Вычисляем дистанцию в километрах

	durationHr := duration.Hours() // Вычисляем длительность в часах

	if durationHr <= 0 { // Проверяем, что длительность тренировки в часах больше нуля
		return 0.0
	}

	speedAvr := distKm / durationHr // 3. Вычисляем средную скорость в км/ч

	return speedAvr // Средняя скорость в км/ч

}

func RunningSpentCalories(steps int, weight, height float64, duration time.Duration) (float64, error) {
	// TODO: реализовать функцию
	// 1. Проверяем входные параметры на корректность
	if steps <= 0 {
		return 0, errors.New("количество шагов должно быть больше нуля")
	}
	if weight <= 0 {
		return 0, errors.New("вес должен быть больше нуля")
	}
	if height <= 0 {
		return 0, errors.New("рост должен быть больше нуля")
	}
	if duration <= 0 {
		return 0, errors.New("продолжительность должна быть больше нуля")
	}

	speedAvr := meanSpeed(steps, height, duration) // 2. Расчитываем среднюю скорость
	if speedAvr <= 0 {
		return 0, errors.New("невозможно рассчитать скорость, проверьте параметры")
	}

	durMin := duration.Minutes() // Переводим продолжительность в минуты

	calRun := (weight * speedAvr * durMin) / minInH // 3. Рассчитываем количество калорий

	return calRun, nil

}

func WalkingSpentCalories(steps int, weight, height float64, duration time.Duration) (float64, error) {
	// TODO: реализовать функцию

	calRun, err := RunningSpentCalories(steps, weight, height, duration) // Вычисляем количество калорий потраченных при беге
	if err != nil {
		return 0, err
	}

	calWalk := calRun * walkingCaloriesCoefficient // Корректируем коэффициентом для ходьбы

	return calWalk, nil
}

func formatTrainingOutput(trainingType string, durationHours, distanceKM, speedAvr, caloriesBurned float64) string {

	FormatedOut := fmt.Sprintf("Тип тренировки: %s\n", trainingType) + fmt.Sprintf("Длительность: %.2f ч.\n", durationHours)
	FormatedOut += fmt.Sprintf("Дистанция: %.2f км.\n", distanceKM) + fmt.Sprintf("Скорость: %.2f км/ч\n", speedAvr)
	FormatedOut += fmt.Sprintf("Сожгли калорий: %.2f\n", caloriesBurned)

	return FormatedOut

}

func TrainingInfo(data string, weight, height float64) (string, error) {
	// TODO: реализовать функцию

	steps, activType, dur, err := parseTraining(data) // 1. Преобразуем данные из строки data в переменные

	if err != nil { // Проверяем наличие ошибок
		log.Println(err)
		return "", err
	}

	switch activType { // 2. Расчитываем параметры тренировки в зависимости от ее вида

	case "Ходьба":

		distKm := distance(steps, height)                                // Расчитываем дистанцию в киломметрах
		speedAvr := meanSpeed(steps, height, dur)                        // Расчитываем среднюю скорость в км/ч
		calWalk, err := WalkingSpentCalories(steps, weight, height, dur) // Расчитываем количество калокалорий сожженных при ходьбе
		if err != nil {
			return "", err
		}
		return formatTrainingOutput(activType, dur.Hours(), distKm, speedAvr, calWalk), nil

	case "Бег":

		distKm := distance(steps, height)                               // Расчитываем дистанцию в киломметрах
		speedAvr := meanSpeed(steps, height, dur)                       // Расчитываем среднюю скорость в км/ч
		calRun, err := RunningSpentCalories(steps, weight, height, dur) // Расчитываем количество калокалорий сожженных при беге
		if err != nil {
			return "", err
		}
		return formatTrainingOutput(activType, dur.Hours(), distKm, speedAvr, calRun), nil

	default:
		return "", errors.New("неизвестный тип тренировки")
	}

}
