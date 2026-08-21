package stress

import (
	"fmt"
	"math"
)

func (s State) Scaled(factor float64) State {
	return State{
		Sigmax: factor * s.Sigmax,
		Sigmay: factor * s.Sigmay,
		Tauxy:  factor * s.Tauxy,
	}
}

func (p Principal) Scaled(factor float64) Principal {
	return Principal{
		Sigma1:    factor * p.Sigma1,
		Sigma2:    factor * p.Sigma2,
		ThetaPDeg: p.ThetaPDeg,
		Radius:    factor * p.Radius,
	}
}

func (s State) CheckLinearScaling(factor float64) error {
	if factor <= 0 {
		return fmt.Errorf("scale factor must be positive, got %g", factor)
	}
	base := s.Principal()
	scaled := s.Scaled(factor)
	got := scaled.Principal()
	if !closeTo(got.Sigma1, factor*base.Sigma1) {
		return fmt.Errorf("scaled sigma1=%.12g != factor*sigma1=%.12g", got.Sigma1, factor*base.Sigma1)
	}
	if !closeTo(got.Sigma2, factor*base.Sigma2) {
		return fmt.Errorf("scaled sigma2=%.12g != factor*sigma2=%.12g", got.Sigma2, factor*base.Sigma2)
	}
	if !closeTo(got.Radius, factor*base.Radius) {
		return fmt.Errorf("scaled R=%.12g != factor*R=%.12g", got.Radius, factor*base.Radius)
	}
	if math.Abs(got.ThetaPDeg-base.ThetaPDeg) > 1e-9 {
		return fmt.Errorf("scaled theta_p=%.12g != base theta_p=%.12g", got.ThetaPDeg, base.ThetaPDeg)
	}
	return nil
}

func (s State) CheckInvariantScaling(factor float64) error {
	scaled := s.Scaled(factor)
	if !closeTo(scaled.Trace(), factor*s.Trace()) {
		return fmt.Errorf("scaled I1=%.12g != factor*I1=%.12g", scaled.Trace(), factor*s.Trace())
	}
	if !closeTo(scaled.Determinant(), factor*factor*s.Determinant()) {
		return fmt.Errorf("scaled I2=%.12g != factor^2*I2=%.12g", scaled.Determinant(), factor*factor*s.Determinant())
	}
	return nil
}
