package savings

import (
	"errors"
	"log"
)

var ErrInvalidValue = errors.New("Current or Target must be greater than zero")
var ErrInvalidMonth = errors.New("Value of month must be greater than zero")

func validateAmount(current, target int64) error {
	if target <= 0 && current < 0 {
		return ErrInvalidValue
	}

	return nil
}

func Progress(current, target int64) (float64, error) {
	validateAmount(current, target)

	return float64(current) / float64(target) * 100, nil
}

func Remaining(current, target int64) (int64, error) {
	validateAmount(current, target)

	return (target - current), nil
}

func IsCompleted(current, target int64) (bool, error) {
	validateAmount(current, target)

	if current >= target {
		return true, nil
	}

	return false, nil
}

func RequiredMonthly(current, target, targetMonth int64) (int64, error) {
	validateAmount(current, target)

	if targetMonth <= 0 {
		return 0, ErrInvalidMonth
	}

	diff, err := Remaining(current, target)
	if err != nil {
		log.Fatal(err)
	}

	return (diff / targetMonth), nil
}
