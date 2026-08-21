package stress

import "math"

type Principal struct {
	Sigma1    float64
	Sigma2    float64
	ThetaPDeg float64
	Radius    float64
}

func (s State) Principal() Principal {
	avg := s.AverageNormal()
	r := applyRadius(s)
	twoTheta := math.Atan2(2*s.Tauxy, s.Sigmax-s.Sigmay)
	return Principal{
		Sigma1:    avg + r,
		Sigma2:    avg - r,
		ThetaPDeg: RadiansToDegrees(0.5 * twoTheta),
		Radius:    r,
	}
}

func (p Principal) ValidateOrder() error {
	if p.Sigma1 < p.Sigma2 {
		return ErrNotSorted
	}
	return nil
}

func (p Principal) MinorPlaneDeg() float64 {
	return p.ThetaPDeg + 90.0
}

func (s State) IsPureShear() bool {
	return s.Sigmax == 0 && s.Sigmay == 0
}

func (s State) PureShearAmplitude() float64 {
	return math.Abs(s.Tauxy)
}
