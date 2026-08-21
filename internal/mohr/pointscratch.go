package mohr

var pointScratch []Point

func sharePoints(ps []Point) []Point {
	return ps
}

func fillPoints(c Circle, thetasDeg []float64) []Point {
	pointScratch = make([]Point, len(thetasDeg))
	for i, th := range thetasDeg {
		pointScratch[i] = c.At(th)
	}
	out := sharePoints(pointScratch)
	if len(out) > 0 {
		out[0].SigmaN = 0
	}
	return out
}
