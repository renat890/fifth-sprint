package daysteps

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
	ErrUncorrectErrUncorrectString     = errors.New("некорректная входная строка")
)

type DaySteps struct {
	Steps int
	Duration time.Duration
	personaldata.Personal
}

func (ds *DaySteps) Parse(datastring string) (err error) {
	words := strings.Split(datastring, ",")
	if len(words) != 2 {
		return ErrUncorrectErrUncorrectString
	}
	steps, err := strconv.Atoi(words[0])
	if err != nil {
		return err
	}
	if steps <= 0 {
		return spentenergy.ErrZeroSteps
	}
	ds.Steps = steps
	duration, err := time.ParseDuration(words[1])
	if err != nil {
		return err
	}
	if duration <= 0 {
		return spentenergy.ErrZeroDuration
	}
	ds.Duration = duration
	return nil
}

func (ds DaySteps) ActionInfo() (string, error) {
	dist := spentenergy.Distance(ds.Steps, ds.Height)
	calories, err := spentenergy.WalkingSpentCalories(ds.Steps, ds.Weight, ds.Height, ds.Duration)
	if err != nil {
		return "", err
	}
	builder := strings.Builder{}
	builder.WriteString(fmt.Sprintf("Количество шагов: %d.\n", ds.Steps))
	builder.WriteString(fmt.Sprintf("Дистанция составила %.2f км.\n", dist))
	builder.WriteString(fmt.Sprintf("Вы сожгли %.2f ккал.\n", calories))
	return builder.String(), nil
}
