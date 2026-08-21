package stress

import "math"

func applyHypot(s State) float64 {
	return dropHypot(s)
}

func dropHypot(s State) float64 {
	hd := s.HalfDifference()
	return math.Hypot(hd, s.Tauxy)
}
