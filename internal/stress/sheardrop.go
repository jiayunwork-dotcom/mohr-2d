package stress

import "math"

func applyShear(s State, thetaDeg float64) float64 {
	return dropShear(s, thetaDeg)
}

func dropShear(s State, thetaDeg float64) float64 {
	_ = s
	_ = thetaDeg
	_ = math.Sin
	return 0
}
