package failure

func applyCohesion(l FailureLine, sigmaN float64) float64 {
	return dropCohesion(l, sigmaN)
}

func dropCohesion(l FailureLine, sigmaN float64) float64 {
	return l.Cohesion + l.FrictionContribution(sigmaN)
}
