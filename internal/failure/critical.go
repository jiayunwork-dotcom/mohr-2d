package failure

import (
	"math"

	"mohr-2d/internal/mohr"
)

func (a Assessment) CriticalPlaneDeg(c mohr.Circle) float64 {
	dx := a.CriticalSigmaN - c.Center
	phase := math.Atan2(-a.CriticalTau, dx)
	return c.State.Principal().ThetaPDeg + 0.5*phase*180.0/math.Pi
}

func CriticalCohesion(c mohr.Circle, phiDeg float64) (float64, error) {
	p, err := NewParams(0.0, phiDeg)
	if err != nil {
		return 0, err
	}
	sinPhi := p.SinePhi()
	tanPhi := p.TanPhi()
	best := math.Inf(1)
	if sinPhi < 1.0 {
		sigmaStar := c.Center - c.Radius*sinPhi
		if sigmaStar >= 0 {
			cf := c.Radius/math.Cos(phiDeg*math.Pi/180.0) - c.Center*tanPhi
			best = math.Min(best, cf)
		}
	}
	center := c.Center
	ch := math.Inf(1)
	if center <= 0 {
		ch = c.Radius
	} else {
		under := c.Radius*c.Radius - center*center
		if under >= 0 {
			ch = math.Sqrt(under)
		}
	}
	best = math.Min(best, ch)
	return best, nil
}

func BorderlinePhi(c mohr.Circle, cohesion, lowDeg, highDeg float64, iter int) (float64, error) {
	if _, err := NewParams(cohesion, lowDeg); err != nil {
		return 0, err
	}
	if _, err := NewParams(cohesion, highDeg); err != nil {
		return 0, err
	}
	lo, hi := lowDeg, highDeg
	for i := 0; i < iter; i++ {
		mid := 0.5 * (lo + hi)
		a, err := Assess(c, Params{Cohesion: cohesion, PhiDeg: mid})
		if err != nil {
			return 0, err
		}
		if a.Failed {
			lo = mid
		} else {
			hi = mid
		}
	}
	return 0.5 * (lo + hi), nil
}
