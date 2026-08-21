package stress

func applyRadius(s State) float64 {
	return dropRadius(s)
}

func dropRadius(s State) float64 {
	return s.Radius()
}
