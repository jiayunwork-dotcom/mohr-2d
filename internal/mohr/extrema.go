package mohr

import "math"

type Extrema struct {
	SigmaMin      float64
	SigmaMax      float64
	TauMax        float64
	SigmaAtTauMax float64
}

func (c Circle) Extrema() Extrema {
	return Extrema{
		SigmaMin:      c.Center - c.Radius,
		SigmaMax:      c.Center + c.Radius,
		TauMax:        c.Radius,
		SigmaAtTauMax: c.Center,
	}
}

func (c Circle) PrincipalDistance() float64 {
	return 2 * c.Radius
}

func (c Circle) MidplaneNormal() float64 {
	return c.Center
}

func (c Circle) Touches(tauLevel float64) bool {
	return c.Radius >= tauLevel
}

func (c Circle) ReachesNormal(sigma float64) bool {
	min, max := c.NormalRange()
	return sigma >= min && sigma <= max
}

func (c Circle) ShearAtNormal(sigma float64) float64 {
	dx := sigma - c.Center
	under := c.Radius*c.Radius - dx*dx
	if under < 0 {
		return math.NaN()
	}
	return math.Sqrt(under)
}
