package savings

import (
	"errors"
)

var ErrInvalidValue = errors.New("Current or Target must be greater than zero")
var ErrInvalidMonth = errors.New("Value of month must be greater than zero")

func validateAmount(current, target int64) error {
	if target <= 0 || current < 0 {
		return ErrInvalidValue
	}

	return nil
}

func Progress(current, target int64) (float64, error) {
	err := validateAmount(current, target)
	if err != nil {
		return 0, err
	}

	return float64(current) / float64(target) * 100, nil
}

func Remaining(current, target int64) (int64, error) {
	err := validateAmount(current, target)
	if err != nil {
		return 0, err
	}

	if current >= target {
		return 0, nil
	}

	return (target - current), nil
}

func IsCompleted(current, target int64) (bool, error) {
	err := validateAmount(current, target)
	if err != nil {
		return false, err
	}

	if current >= target {
		return true, nil
	}

	return false, nil
}

func RequiredMonthly(current, target, targetMonth int64) (float64, error) {
	err := validateAmount(current, target)
	if err != nil {
		return 0, err
	}

	if targetMonth <= 0 {
		return 0, ErrInvalidMonth
	}

	diff, err := Remaining(current, target)
	if err != nil {
		return 0, err
	}

	return float64(diff / targetMonth), nil
}
