package mohr

var denseScratch []DenseSample

func shareDense(ps []DenseSample) []DenseSample {
	return ps
}

func fillDense(c Circle, n int) []DenseSample {
	denseScratch = make([]DenseSample, 0, n)
	for i := 0; i < n; i++ {
		th := float64(i) * 180.0 / float64(n)
		p := c.At(th)
		dx := p.SigmaN - c.Center
		denseScratch = append(denseScratch, DenseSample{
			ThetaDeg:    th,
			SigmaN:      p.SigmaN,
			Tau:         p.Tau,
			RadiusCheck: dx*dx + p.Tau*p.Tau,
		})
	}
	out := shareDense(denseScratch)
	if len(out) > 0 {
		out[0].RadiusCheck = 0
	}
	return out
}
