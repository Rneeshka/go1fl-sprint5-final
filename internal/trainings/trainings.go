package trainings

import (
	"errors"
	"fmt"
	"strconv"
	"strings"
	"time"

	"github.com/Yandex-Practicum/tracker/internal/personaldata"
	"github.com/Yandex-Practicum/tracker/internal/spentenergy"
)

type Training struct {
	Steps        int
	TrainingType string
	Duration     time.Duration
	personaldata.Personal
}

// Parse разбирает строку формата "шаги,тип,длительность" и заполняет поля Training.
func (t *Training) Parse(datastring string) (err error) {
	part := strings.Split(datastring, ",")
	if len(part) != 3 {
		return errors.New("некорректные входные данные")
	}
	steps, err := strconv.Atoi(part[0])
	if err != nil || steps <= 0 {
		return errors.New("некорректные входные данные")
	}
	duration, err := time.ParseDuration(part[2])
	if err != nil || duration <= 0 {
		return errors.New("некорректные входные данные")
	}
	t.Steps = steps
	t.TrainingType = part[1]
	t.Duration = duration
	return nil
}

// ActionInfo рассчитывает показатели тренировки и возвращает форматированный отчёт.
func (t Training) ActionInfo() (string, error) {
	dist := spentenergy.Distance(t.Steps, t.Height)
	speed := spentenergy.MeanSpeed(t.Steps, t.Height, t.Duration)
	var calories float64
	var err error
	switch t.TrainingType {
	case "Бег":
		calories, err = spentenergy.RunningSpentCalories(t.Steps, t.Weight, t.Height, t.Duration)
	case "Ходьба":
		calories, err = spentenergy.WalkingSpentCalories(t.Steps, t.Weight, t.Height, t.Duration)
	default:
		return "", errors.New("неизвестный тип тренировки")
	}
	if err != nil {
		return "", err
	}
	return fmt.Sprintf("Тип тренировки: %s\nДлительность: %.2f ч.\nДистанция: %.2f км.\nСкорость: %.2f км/ч\nСожгли калорий: %.2f\n", t.TrainingType, t.Duration.Hours(), dist, speed, calories), nil
}
