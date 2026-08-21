package stress

import (
	"errors"
	"fmt"
	"math"
)

var (
	ErrNotFinite = errors.New("stress components must be finite real numbers")
	ErrNotSorted = errors.New("principal stresses must satisfy sigma1 >= sigma2")
	ErrClosed    = errors.New("invariant closure check failed")
)

func finite(v float64) bool {
	return !math.IsNaN(v) && !math.IsInf(v, 0)
}

func requireFinite(name string, v float64) error {
	if finite(v) {
		return nil
	}
	return fmt.Errorf("%s=%v: %w", name, v, ErrNotFinite)
}

func maxAbs(values ...float64) float64 {
	m := 0.0
	for _, v := range values {
		if math.Abs(v) > m {
			m = math.Abs(v)
		}
	}
	return m
}

func scaleTolerance(base float64) float64 {
	return 1e-9 * (1.0 + math.Abs(base))
}
