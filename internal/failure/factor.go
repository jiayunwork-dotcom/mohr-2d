package failure

func (a Assessment) FactorOfSafety() float64 {
	if a.CriticalTau == 0 {
		return 0
	}
	return a.CriticalStrength / a.CriticalTau
}

func (a Assessment) ExcessRatio() float64 {
	if a.CircleTauMax == 0 {
		return 0
	}
	return a.Margin / a.CircleTauMax
}

func (a Assessment) StrengthUtilisation() float64 {
	fos := a.FactorOfSafety()
	if fos == 0 {
		return 0
	}
	return 1 / fos
}

func (a Assessment) Classify() string {
	switch {
	case a.Failed && a.Tangent:
		return "at the failure limit (tangent)"
	case a.Failed:
		return "failed, circle crosses the envelope"
	default:
		return "safe, circle stays below the envelope"
	}
}
