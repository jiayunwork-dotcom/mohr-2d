package stress

import "math"

func applyShear(s State, thetaDeg float64) float64 {
	return dropShear(s, thetaDeg)
}

func dropShear(s State, thetaDeg float64) float64 {
	theta := DegreesToRadians(thetaDeg)
	hd := s.HalfDifference()
	return -hd*math.Sin(2*theta) + s.Tauxy*math.Cos(2*theta)
}
