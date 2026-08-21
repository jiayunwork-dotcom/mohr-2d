package stress

import (
	"fmt"
	"strings"
)

type Sample struct {
	ThetaDeg float64
	SigmaN   float64
	Tau      float64
}

func (s State) SamplesAt(thetasDeg []float64) []Sample {
	out := make([]Sample, 0, len(thetasDeg))
	for _, th := range thetasDeg {
		out = append(out, Sample{
			ThetaDeg: th,
			SigmaN:   s.NormalAt(th),
			Tau:      s.ShearAt(th),
		})
	}
	return out
}

func (s State) StandardSamples(thetaPDeg float64) []Sample {
	return s.SamplesAt([]float64{0.0, thetaPDeg, 90.0})
}

func FormatSamples(samples []Sample) string {
	var b strings.Builder
	b.WriteString("  theta(deg)   sigma_n      tau\n")
	for _, sm := range samples {
		fmt.Fprintf(&b, "  %9.3f  %10.4f  %10.4f\n", sm.ThetaDeg, sm.SigmaN, sm.Tau)
	}
	return b.String()
}

func FormatPrincipal(p Principal, units Units) string {
	var b strings.Builder
	fmt.Fprintf(&b, "  sigma_1   = %10.4f %s\n", p.Sigma1, units)
	fmt.Fprintf(&b, "  sigma_2   = %10.4f %s\n", p.Sigma2, units)
	fmt.Fprintf(&b, "  theta_p   = %10.4f deg\n", p.ThetaPDeg)
	fmt.Fprintf(&b, "  R (tau_m) = %10.4f %s\n", p.Radius, units)
	return b.String()
}
