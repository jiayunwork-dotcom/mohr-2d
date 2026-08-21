package failure

import (
	"math"

	"mohr-2d/internal/mohr"
)

type Assessment struct {
	Failed           bool
	Tangent          bool
	Margin           float64
	Gap              float64
	CriticalSigmaN   float64
	CriticalTau      float64
	CriticalStrength float64
	CircleTauMax     float64
}

func marginAt(c mohr.Circle, l FailureLine, sigmaN float64) float64 {
	min, max := c.NormalRange()
	if sigmaN < min || sigmaN > max {
		return math.Inf(-1)
	}
	dx := sigmaN - c.Center
	tau := math.Sqrt(c.Radius*c.Radius - dx*dx)
	return tau - l.StrengthAt(sigmaN)
}

func candidateNormals(c mohr.Circle, p Params) []float64 {
	sinPhi := p.SinePhi()
	top := c.Center
	tangent := c.Center - c.Radius*sinPhi
	zero := 0.0
	left := c.Center - c.Radius
	right := c.Center + c.Radius
	return []float64{top, tangent, zero, left, right}
}

func computeMargin(c mohr.Circle, l FailureLine, p Params) Assessment {
	best := Assessment{
		Margin:         math.Inf(-1),
		CriticalSigmaN: math.NaN(),
	}
	for _, sigma := range candidateNormals(c, p) {
		m := marginAt(c, l, sigma)
		if m > best.Margin {
			best.Margin = m
			best.CriticalSigmaN = sigma
			if sigma >= c.Center-c.Radius && sigma <= c.Center+c.Radius {
				dx := sigma - c.Center
				best.CriticalTau = math.Sqrt(c.Radius*c.Radius - dx*dx)
			}
			best.CriticalStrength = l.StrengthAt(sigma)
		}
	}
	best.CircleTauMax = c.TauMax()
	best.Gap = -best.Margin
	return best
}
