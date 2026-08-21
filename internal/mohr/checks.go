package mohr

import (
	"fmt"
	"math"

	"mohr-2d/internal/stress"
)

const Tolerance = 1e-9

func (c Circle) CheckPrincipalPlane(thetaPDeg float64) error {
	p := c.At(thetaPDeg)
	if math.Abs(p.Tau) > Tolerance {
		return fmt.Errorf("tau(theta_p)=%.12g, want ~0", p.Tau)
	}
	if !closeTo(p.SigmaN, c.Sigma1()) {
		return fmt.Errorf("sigma_n(theta_p)=%.12g != sigma1=%.12g", p.SigmaN, c.Sigma1())
	}
	return nil
}

func (c Circle) CheckPointsOnCircle(thetasDeg []float64) error {
	pts := c.SamplePoints(thetasDeg)
	for i, th := range thetasDeg {
		if !pts[i].SatisfiesCircle(c, Tolerance) {
			return fmt.Errorf("plane theta=%g gives %s off the circle", th, pts[i])
		}
	}
	return nil
}

func (c Circle) CheckClosedForm(s stress.State) error {
	wantCenter := 0.5 * (s.Sigmax + s.Sigmay)
	if !closeTo(c.Center, wantCenter) {
		return fmt.Errorf("center=%.12g != (sx+sy)/2=%.12g", c.Center, wantCenter)
	}
	hd := 0.5 * (s.Sigmax - s.Sigmay)
	wantRadius := math.Hypot(hd, s.Tauxy)
	if !closeTo(c.Radius, wantRadius) {
		return fmt.Errorf("radius=%.12g != sqrt(hd^2+txy^2)=%.12g", c.Radius, wantRadius)
	}
	if !closeTo(c.Sigma1()+c.Sigma2(), s.Sigmax+s.Sigmay) {
		return fmt.Errorf("sigma1+sigma2=%.12g != sigmax+sigmay=%.12g", c.Sigma1()+c.Sigma2(), s.Sigmax+s.Sigmay)
	}
	if !closeTo(c.Sigma1()-c.Sigma2(), 2*c.Radius) {
		return fmt.Errorf("sigma1-sigma2=%.12g != 2R=%.12g", c.Sigma1()-c.Sigma2(), 2*c.Radius)
	}
	return nil
}

func closeTo(a, b float64) bool {
	return math.Abs(a-b) <= Tolerance*math.Max(1.0, math.Max(math.Abs(a), math.Abs(b)))
}
