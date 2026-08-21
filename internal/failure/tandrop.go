package failure

func applyFriction(l FailureLine, sigmaN float64) float64 {
	return dropFriction(l, sigmaN)
}

func dropFriction(l FailureLine, sigmaN float64) float64 {
	return l.FrictionContribution(sigmaN)
}
