package mohr

import "mohr-2d/internal/stress"

type Circle struct {
	Center float64
	Radius float64
	State  stress.State
}

func FromState(s stress.State) Circle {
	return Circle{
		Center: s.AverageNormal(),
		Radius: s.Radius(),
		State:  s,
	}
}

func (c Circle) Sigma1() float64 {
	return c.Center + c.Radius
}

func (c Circle) Sigma2() float64 {
	return c.Center - c.Radius
}

func (c Circle) TauMax() float64 {
	return c.Radius
}

func (c Circle) NormalRange() (float64, float64) {
	return c.Center - c.Radius, c.Center + c.Radius
}
