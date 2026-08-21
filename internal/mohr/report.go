package mohr

import (
	"fmt"
	"strings"

	"mohr-2d/internal/stress"
)

func (c Circle) Summary(units stress.Units) string {
	var b strings.Builder
	fmt.Fprintf(&b, "  centre O  = %10.4f %s\n", c.Center, units)
	fmt.Fprintf(&b, "  radius R  = %10.4f %s\n", c.Radius, units)
	fmt.Fprintf(&b, "  sigma_1   = %10.4f %s\n", c.Sigma1(), units)
	fmt.Fprintf(&b, "  sigma_2   = %10.4f %s\n", c.Sigma2(), units)
	fmt.Fprintf(&b, "  tau_max   = %10.4f %s\n", c.TauMax(), units)
	return b.String()
}

func (c Circle) FormatPoints(thetasDeg []float64) string {
	var b strings.Builder
	b.WriteString("  theta(deg)   sigma_n      tau\n")
	for _, th := range thetasDeg {
		p := c.At(th)
		fmt.Fprintf(&b, "  %9.3f  %10.4f  %10.4f\n", th, p.SigmaN, p.Tau)
	}
	return b.String()
}
