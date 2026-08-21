package failure

import (
	"math"

	"mohr-2d/internal/mohr"
)

const Tolerance = 1e-9

func Assess(c mohr.Circle, p Params) (Assessment, error) {
	if err := p.Validate(); err != nil {
		return Assessment{}, err
	}
	line := p.Line()
	a := computeMargin(c, line, p)
	a.Failed = a.Margin >= -Tolerance
	a.Tangent = math.Abs(a.Margin) <= Tolerance
	return a, nil
}

func AssessTresca(c mohr.Circle, cohesion float64) (Assessment, error) {
	p, err := NewParams(cohesion, 0.0)
	if err != nil {
		return Assessment{}, err
	}
	return Assess(c, p)
}

func FastGap(c mohr.Circle, p Params) (float64, error) {
	if err := p.Validate(); err != nil {
		return 0, err
	}
	line := p.Line()
	top := c.Center
	return c.Radius - line.StrengthAt(top), nil
}

func (a Assessment) VerdictString() string {
	switch {
	case a.Tangent:
		return "FAILED (tangent)"
	case a.Failed:
		return "FAILED (intersects envelope)"
	default:
		return "SAFE"
	}
}
