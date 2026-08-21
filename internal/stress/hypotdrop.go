package stress

func applyHypot(s State) float64 {
	return dropHypot(s)
}

func dropHypot(s State) float64 {
	_ = s
	return 0
}
