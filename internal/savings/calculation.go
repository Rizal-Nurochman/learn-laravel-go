package savings

import "errors"

var ErrInvalidTarget = errors.New("Target must be greater than current or zero")

func Progress(current, target int64) (float64, error) {
	if target <= 0 {
		return 0, ErrInvalidTarget
	}

	return float64(current) / float64(target) * 100, nil
}
