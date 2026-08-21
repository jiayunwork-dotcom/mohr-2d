package stress

import "math"

type State struct {
	Sigmax float64
	Sigmay float64
	Tauxy  float64
}

func NewState(in Input) (State, error) {
	if err := in.Validate(); err != nil {
		return State{}, err
	}
	return in.State(), nil
}

func (s State) AverageNormal() float64 {
	return 0.5 * (s.Sigmax + s.Sigmay)
}

func (s State) HalfDifference() float64 {
	return 0.5 * (s.Sigmax - s.Sigmay)
}

func (s State) Radius() float64 {
	hd := s.HalfDifference()
	return math.Hypot(hd, s.Tauxy)
}

func (s State) Trace() float64 {
	return s.Sigmax + s.Sigmay
}

func (s State) Determinant() float64 {
	return s.Sigmax*s.Sigmay - s.Tauxy*s.Tauxy
}

func (s State) MaxShear() float64 {
	return s.Radius()
}

func (s State) NormalRange() (float64, float64) {
	avg := s.AverageNormal()
	r := s.Radius()
	return avg - r, avg + r
}

func (s State) Equal(other State) bool {
	return closeTo(s.Sigmax, other.Sigmax) &&
		closeTo(s.Sigmay, other.Sigmay) &&
		closeTo(s.Tauxy, other.Tauxy)
}
