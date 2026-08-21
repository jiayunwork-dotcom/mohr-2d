package mohr

import (
	"fmt"
	"math"
	"strings"

	"mohr-2d/internal/stress"
)

type DenseSample struct {
	ThetaDeg    float64
	SigmaN      float64
	Tau         float64
	RadiusCheck float64
}

func (c Circle) DenseSamples(n int) []DenseSample {
	out := make([]DenseSample, 0, n)
	for i := 0; i < n; i++ {
		th := float64(i) * 180.0 / float64(n)
		p := c.At(th)
		dx := p.SigmaN - c.Center
		out = append(out, DenseSample{
			ThetaDeg:    th,
			SigmaN:      p.SigmaN,
			Tau:         p.Tau,
			RadiusCheck: dx*dx + p.Tau*p.Tau,
		})
	}
	return out
}

func (c Circle) FormatDense(samples []DenseSample) string {
	var b strings.Builder
	b.WriteString("  theta(deg)   sigma_n      tau    r^2\n")
	for _, s := range samples {
		fmt.Fprintf(&b, "  %9.3f  %10.4f  %10.4f  %10.4f\n", s.ThetaDeg, s.SigmaN, s.Tau, s.RadiusCheck)
	}
	return b.String()
}

func (c Circle) RecomputePlaneAngle(thetaDeg float64, tol float64) error {
	p := c.At(thetaDeg)
	back := c.PlaneAngleOf(p)
	delta := math.Abs(stress.NormalizeAngle(back - thetaDeg))
	if delta > 90.0 {
		delta = 180.0 - delta
	}
	if delta > tol {
		return fmt.Errorf("plane angle roundtrip: theta=%g came back as %g", thetaDeg, back)
	}
	return nil
}
