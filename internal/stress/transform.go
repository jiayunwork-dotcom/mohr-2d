package stress

import "math"

func DegreesToRadians(deg float64) float64 {
	return deg * math.Pi / 180.0
}

func RadiansToDegrees(rad float64) float64 {
	return rad * 180.0 / math.Pi
}

func (s State) NormalAt(thetaDeg float64) float64 {
	theta := DegreesToRadians(thetaDeg)
	avg := s.AverageNormal()
	hd := s.HalfDifference()
	return avg + hd*math.Cos(2*theta) + s.Tauxy*math.Sin(2*theta)
}

func (s State) ShearAt(thetaDeg float64) float64 {
	theta := DegreesToRadians(thetaDeg)
	hd := s.HalfDifference()
	return -hd*math.Sin(2*theta) + s.Tauxy*math.Cos(2*theta)
}

func (s State) RotatedBy(thetaDeg float64) State {
	return State{
		Sigmax: s.NormalAt(thetaDeg),
		Sigmay: s.NormalAt(thetaDeg + 90.0),
		Tauxy:  s.ShearAt(thetaDeg),
	}
}

type PointOnPlane struct {
	ThetaDeg float64
	SigmaN   float64
	Tau      float64
}

func (s State) Plane(thetaDeg float64) PointOnPlane {
	return PointOnPlane{
		ThetaDeg: thetaDeg,
		SigmaN:   s.NormalAt(thetaDeg),
		Tau:      s.ShearAt(thetaDeg),
	}
}
