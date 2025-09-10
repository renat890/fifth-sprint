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

var (
	ErrUncorrectString     = errors.New("некорректная входная строка")
	ErrUnknownTrainingType = errors.New("неизвестный тип тренировки")
)

type Training struct {
	Steps int
	TrainingType string
	Duration time.Duration
	personaldata.Personal
}

func (t *Training) Parse(datastring string) (err error) {
	words := strings.Split(datastring, ",")
	if len(words) != 3 {
		return ErrUncorrectString
	}
	steps, err := strconv.Atoi(words[0])
	if err != nil {
		return err
	}
	if steps <= 0 {
		return spentenergy.ErrZeroSteps
	}
	t.Steps = steps
	t.TrainingType = words[1]
	duration, err := time.ParseDuration(words[2])
	if err != nil {
		return err
	}
	if duration <= 0 {
		return spentenergy.ErrZeroDuration
	}
	t.Duration = duration
	return nil
}

func (t Training) ActionInfo() (string, error) {
	dist := spentenergy.Distance(t.Steps, t.Height)
	mS := spentenergy.MeanSpeed(t.Steps, t.Height, t.Duration)
	
	var calories float64
	var err error
	switch t.TrainingType {
	case "Бег":
		calories, err = spentenergy.RunningSpentCalories(t.Steps, t.Weight, t.Height, t.Duration)
	case "Ходьба":
		calories, err = spentenergy.WalkingSpentCalories(t.Steps, t.Weight, t.Height, t.Duration)
	default:
		return "", ErrUnknownTrainingType
	}
	if err != nil {
		return "", err
	}
	builder := strings.Builder{}
	builder.WriteString(fmt.Sprintf("Тип тренировки: %s\n", t.TrainingType))
	builder.WriteString(fmt.Sprintf("Длительность: %.2f ч.\n", t.Duration.Hours()))
	builder.WriteString(fmt.Sprintf("Дистанция: %.2f км.\n", dist))
	builder.WriteString(fmt.Sprintf("Скорость: %.2f км/ч\n", mS))
	builder.WriteString(fmt.Sprintf("Сожгли калорий: %.2f\n", calories))
	return builder.String(), nil
}
