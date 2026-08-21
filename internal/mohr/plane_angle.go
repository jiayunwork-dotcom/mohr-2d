package mohr

import (
	"math"

	"mohr-2d/internal/stress"
)

func (c Circle) PlaneAngleOf(p Point) float64 {
	pPrincipal := c.State.Principal()
	dx := p.SigmaN - c.Center
	phase := math.Atan2(-p.Tau, dx)
	theta := pPrincipal.ThetaPDeg + 0.5*stress.RadiansToDegrees(phase)
	return stress.NormalizeAngle(theta)
}

func (c Circle) PointFromPlaneAngle(thetaDeg float64) Point {
	return c.At(thetaDeg)
}

func (c Circle) PolePoint() Point {
	return c.At(0.0)
}

func (c Circle) TangencyPointWithLine(slope float64) Point {
	alpha := math.Atan(slope)
	return Point{
		SigmaN: c.Center + c.Radius*math.Cos(alpha),
		Tau:    c.Radius * math.Sin(alpha),
	}
}
