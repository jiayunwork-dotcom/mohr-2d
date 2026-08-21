package failure

import (
	"math"

	"mohr-2d/internal/mohr"
)

type Intersection struct {
	SigmaN float64
	Tau    float64
	Branch string
}

func IntersectEnvelope(c mohr.Circle, p Params) ([]Intersection, error) {
	if err := p.Validate(); err != nil {
		return nil, err
	}
	line := p.Line()
	points := intersectFrictionBranch(c, line)
	points = append(points, intersectHorizontalBranch(c, line)...)
	return points, nil
}

func HasRealSolution(c mohr.Circle, p Params) (bool, error) {
	pts, err := IntersectEnvelope(c, p)
	if err != nil {
		return false, err
	}
	return len(pts) > 0, nil
}

func intersectFrictionBranch(c mohr.Circle, l FailureLine) []Intersection {
	m := l.TanPhi
	a := 1 + m*m
	b := 2 * (m*l.Cohesion - c.Center)
	cc := c.Center*c.Center + l.Cohesion*l.Cohesion - c.Radius*c.Radius
	out := make([]Intersection, 0, 2)
	for _, s := range quadRoots(a, b, cc) {
		if s < 0 {
			continue
		}
		out = append(out, Intersection{SigmaN: s, Tau: l.StrengthAt(s), Branch: "frictional"})
	}
	return out
}

func intersectHorizontalBranch(c mohr.Circle, l FailureLine) []Intersection {
	under := c.Radius*c.Radius - l.Cohesion*l.Cohesion
	if under < 0 {
		return nil
	}
	delta := math.Sqrt(under)
	out := make([]Intersection, 0, 2)
	for _, s := range []float64{c.Center - delta, c.Center + delta} {
		if s > 0 {
			continue
		}
		out = append(out, Intersection{SigmaN: s, Tau: l.Cohesion, Branch: "horizontal"})
	}
	return out
}

func quadRoots(a, b, c float64) []float64 {
	if math.Abs(a) < 1e-15 {
		if math.Abs(b) < 1e-15 {
			return nil
		}
		return []float64{-c / b}
	}
	disc := b*b - 4*a*c
	if disc < 0 {
		return nil
	}
	if disc == 0 {
		return []float64{-b / (2 * a)}
	}
	sq := math.Sqrt(disc)
	return []float64{(-b - sq) / (2 * a), (-b + sq) / (2 * a)}
}
