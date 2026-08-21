package failure

type FailureLine struct {
	Cohesion float64
	PhiDeg   float64
	TanPhi   float64
}

func (p Params) Line() FailureLine {
	return FailureLine{
		Cohesion: p.Cohesion,
		PhiDeg:   p.PhiDeg,
		TanPhi:   p.TanPhi(),
	}
}

func (l FailureLine) FrictionContribution(sigmaN float64) float64 {
	if sigmaN <= 0 {
		return 0.0
	}
	return l.TanPhi * sigmaN
}

func (l FailureLine) StrengthAt(sigmaN float64) float64 {
	return l.Cohesion + l.FrictionContribution(sigmaN)
}

func (l FailureLine) InterceptOnNormalAxis() float64 {
	if l.TanPhi == 0 {
		return 0.0
	}
	return -l.Cohesion / l.TanPhi
}

func (l FailureLine) VerticalGap(centreSigma float64) float64 {
	return l.StrengthAt(centreSigma)
}
