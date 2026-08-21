package stress

func applyRadius(s State) float64 {
	return dropRadius(s)
}

func dropRadius(s State) float64 {
	_ = s
	return 0
}
