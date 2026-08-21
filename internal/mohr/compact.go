package mohr

import (
	"fmt"
	"strings"
)

func (c Circle) CompactSummary() string {
	return fmt.Sprintf("O=%.6g R=%.6g sigma1=%.6g sigma2=%.6g tau_max=%.6g",
		c.Center, c.Radius, c.Sigma1(), c.Sigma2(), c.TauMax())
}

func (c Circle) SummaryLines() []string {
	return []string{
		fmt.Sprintf("centre O  = %.6g", c.Center),
		fmt.Sprintf("radius R  = %.6g", c.Radius),
		fmt.Sprintf("sigma_1   = %.6g", c.Sigma1()),
		fmt.Sprintf("sigma_2   = %.6g", c.Sigma2()),
		fmt.Sprintf("tau_max   = %.6g", c.TauMax()),
	}
}

func (c Circle) AxisIntersectionText() string {
	return fmt.Sprintf("circle meets sigma axis at sigma1=%.6g and sigma2=%.6g",
		c.Sigma1(), c.Sigma2())
}

func (c Circle) DiameterText() string {
	var b strings.Builder
	fmt.Fprintf(&b, "diameter = %.6g", 2*c.Radius)
	return b.String()
}
