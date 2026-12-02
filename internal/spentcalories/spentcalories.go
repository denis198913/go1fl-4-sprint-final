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
	lenStep                    = 0.65 // средняя длина шага.
	mInKm                      = 1000 // количество метров в километре.
	minInH                     = 60   // количество минут в часе.
	stepLengthCoefficient      = 0.45 // коэффициент для расчета длины шага на основе роста.
	walkingCaloriesCoefficient = 0.5  // коэффициент для расчета калорий при ходьбе
)

func parseTraining(data string) (int, string, time.Duration, error) {

	s := strings.Split(data, ",")

	if len(s) != 3 {
		return 0, "", 0, errors.New("неверный формат данных: ожидается 3 элемента")
	}

	if s[0] == "" {
		return 0, "", 0, errors.New("количество шагов не может быть пустым")
	}

	steps, err := strconv.Atoi(strings.TrimSpace(s[0]))
	if err != nil {
		return 0, "", 0, fmt.Errorf("ошибка парсинга шагов: %w", err)
	}

	if steps <= 0 {
		return 0, "", 0, errors.New("количество шагов должно быть больше нуля")
	}

	activity := strings.TrimSpace(s[1])
	if activity == "" {
		return 0, "", 0, errors.New("вид активности не может быть пустым")
	}
	duration, err := time.ParseDuration(strings.TrimSpace(s[2]))
	if err != nil {
		return 0, "", 0, fmt.Errorf("ошибка парсинга длительности: %w", err)
	}

	if duration <= 0 {
		return 0, "", 0, errors.New("длительность должна быть больше нуля")
	}

	return steps, activity, duration, nil
}

func distance(steps int, height float64) float64 {

	if steps <= 0 || height <= 0 {
		return 0
	}

	stepLength := height * stepLengthCoefficient
	return (float64(steps) * stepLength) / mInKm
}

func meanSpeed(steps int, height float64, duration time.Duration) float64 {

	if duration <= 0 {
		return 0
	}

	d := distance(steps, height)

	return d / duration.Hours()
}

func TrainingInfo(data string, weight, height float64) (string, error) {

	steps, activity, duration, err := parseTraining(data)
	if err != nil {
		log.Println(err)
		return "", err
	}

	var calories float64

	switch activity {
	case "Бег":

		calories, err = RunningSpentCalories(steps, weight, height, duration)
		if err != nil {
			return "", err
		}

	case "Ходьба":

		calories, err = WalkingSpentCalories(steps, weight, height, duration)
		if err != nil {
			return "", err
		}
	default:
		return "", errors.New("неизвестный тип тренировки")
	}

	dist := distance(steps, height)
	speed := meanSpeed(steps, height, duration)

	str := fmt.Sprintf("Тип тренировки: %s\nДлительность: %.2f ч.\nДистанция: %0.2f км.\nСкорость: %0.2f км/ч\nСожгли калорий: %0.2f\n",
		activity,
		duration.Hours(),
		dist,
		speed,
		calories)

	return str, nil
}

func validateParams(steps int, weight, height float64, duration time.Duration) error {

	if steps <= 0 {
		return errors.New("количество шагов должно быть больше нуля")
	}

	if weight <= 0 {
		return errors.New("вес должен быть больше нуля")
	}

	if height <= 0 {
		return errors.New("рост должен быть больше нуля")
	}

	if duration <= 0 {
		return errors.New("длительность должна быть больше нуля")
	}

	return nil
}

func RunningSpentCalories(steps int, weight, height float64, duration time.Duration) (float64, error) {

	err := validateParams(steps, weight, height, duration)
	if err != nil {
		return 0, err
	}

	speed := meanSpeed(steps, height, duration)

	durationInMinutes := duration.Minutes()

	return (weight * speed * durationInMinutes) / minInH, nil
}

func WalkingSpentCalories(steps int, weight, height float64, duration time.Duration) (float64, error) {

	err := validateParams(steps, weight, height, duration)
	if err != nil {
		return 0, err
	}

	calories, err := RunningSpentCalories(steps, weight, height, duration)
	if err != nil {
		return 0, err
	}

	return calories * walkingCaloriesCoefficient, nil
}
