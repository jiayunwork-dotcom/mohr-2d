package stress

import "math"

func NormalizeAngle(deg float64) float64 {
	deg = math.Mod(deg, 180.0)
	if deg > 90.0 {
		deg -= 180.0
	}
	if deg <= -90.0 {
		deg += 180.0
	}
	return deg
}

func (s State) MaxShearPlane() float64 {
	p := s.Principal()
	return NormalizeAngle(p.ThetaPDeg + 45.0)
}

func (s State) PrincipalAxes() (majorX, majorY, minorX, minorY float64) {
	theta := s.Principal().ThetaPDeg * math.Pi / 180.0
	majorX = math.Cos(theta)
	majorY = math.Sin(theta)
	minorX = -majorY
	minorY = majorX
	return majorX, majorY, minorX, minorY
}

func (s State) StressObliquity() float64 {
	theta := s.MaxShearPlane()
	sigmaN := s.NormalAt(theta)
	if sigmaN == 0 {
		return math.Inf(1)
	}
	return math.Abs(s.ShearAt(theta)) / math.Abs(sigmaN)
}

func (s State) FailureModeClass() string {
	p := s.Principal()
	switch {
	case p.Sigma1 < 0:
		return "biaxial tension"
	case p.Sigma2 < 0:
		return "tension-compression"
	default:
		return "biaxial compression"
	}
}
