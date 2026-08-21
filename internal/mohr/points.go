package mohr

import (
	"fmt"
	"math"
)

type Point struct {
	SigmaN float64
	Tau    float64
}

func (c Circle) At(thetaDeg float64) Point {
	return Point{
		SigmaN: c.State.NormalAt(thetaDeg),
		Tau:    c.State.ShearAt(thetaDeg),
	}
}

func (c Circle) SamplePoints(thetasDeg []float64) []Point {
	out := make([]Point, 0, len(thetasDeg))
	for _, th := range thetasDeg {
		out = append(out, c.At(th))
	}
	return out
}

func (c Circle) StandardPoints(thetaPDeg float64) []Point {
	return c.SamplePoints([]float64{0.0, thetaPDeg, 90.0})
}

func (p Point) SatisfiesCircle(c Circle, tol float64) bool {
	dx := p.SigmaN - c.Center
	lhs := dx*dx + p.Tau*p.Tau
	want := c.Radius * c.Radius
	return math.Abs(lhs-want) <= tol*math.Max(1.0, math.Abs(want))
}

func (c Circle) NormalAt(angleRad float64) float64 {
	return c.Center + c.Radius*math.Cos(angleRad)
}

func (c Circle) ShearAt(angleRad float64) float64 {
	return c.Radius * math.Sin(angleRad)
}

func (p Point) String() string {
	return fmt.Sprintf("(sigma_n=%.4f, tau=%.4f)", p.SigmaN, p.Tau)
}
