package stress

import "math"

func (s State) MeanStress() float64 {
	return s.AverageNormal()
}

func (s State) Deviatoric() State {
	avg := s.AverageNormal()
	return State{
		Sigmax: s.Sigmax - avg,
		Sigmay: s.Sigmay - avg,
		Tauxy:  s.Tauxy,
	}
}

func (s State) DeviatoricJ2() float64 {
	r := s.Radius()
	m := s.MeanStress()
	return r*r + m*m/3.0
}

func (s State) InPlaneJ2() float64 {
	r := s.Radius()
	return r * r
}

func (s State) OctahedralNormal() float64 {
	return s.MeanStress()
}

func (s State) OctahedralShear() float64 {
	return math.Sqrt(2.0/3.0) * math.Sqrt(s.DeviatoricJ2())
}

func OctahedralShearFromPrincipal(sigma1, sigma2, sigma3 float64) float64 {
	a := sigma1 - sigma2
	b := sigma2 - sigma3
	c := sigma3 - sigma1
	return (1.0 / 3.0) * math.Sqrt(a*a+b*b+c*c)
}

func (s State) HydrostaticPressure() float64 {
	return s.MeanStress()
}
