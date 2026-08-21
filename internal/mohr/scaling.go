package mohr

import "fmt"

func (c Circle) Scaled(factor float64) Circle {
	return Circle{
		Center: factor * c.Center,
		Radius: factor * c.Radius,
		State:  c.State.Scaled(factor),
	}
}

func (c Circle) CheckScaling(factor float64) error {
	base := c.State.Principal()
	got := c.Scaled(factor)
	if !closeTo(got.Center, factor*c.Center) {
		return fmt.Errorf("scaled centre=%.12g != factor*centre=%.12g", got.Center, factor*c.Center)
	}
	if !closeTo(got.Radius, factor*c.Radius) {
		return fmt.Errorf("scaled radius=%.12g != factor*radius=%.12g", got.Radius, factor*c.Radius)
	}
	gotP := got.State.Principal()
	if !closeTo(gotP.ThetaPDeg, base.ThetaPDeg) {
		return fmt.Errorf("scaled theta_p=%.12g != base theta_p=%.12g", gotP.ThetaPDeg, base.ThetaPDeg)
	}
	return nil
}

func (c Circle) CheckRadiusIsMaxShear() error {
	thetas := []float64{0.0, 45.0, 90.0, 135.0, 22.5, 67.5}
	for _, th := range thetas {
		p := c.At(th)
		if abs(p.Tau) > c.Radius*(1+1e-9) {
			return fmt.Errorf("tau at theta=%g is %.12g, exceeds radius %.12g", th, p.Tau, c.Radius)
		}
	}
	return nil
}

func abs(v float64) float64 {
	if v < 0 {
		return -v
	}
	return v
}
