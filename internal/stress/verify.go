package stress

import (
	"fmt"
	"math"
)

const Tolerance = 1e-9

func closeTo(a, b float64) bool {
	return math.Abs(a-b) <= Tolerance*maxAbs(a, b, 1.0)
}

func (p Principal) CheckClosure(s State) error {
	sum := p.Sigma1 + p.Sigma2
	if !closeTo(sum, s.Trace()) {
		return fmt.Errorf("sigma1+sigma2=%.12g != sigmax+sigmay=%.12g: %w", sum, s.Trace(), ErrClosed)
	}
	diff := p.Sigma1 - p.Sigma2
	if !closeTo(diff, 2*p.Radius) {
		return fmt.Errorf("sigma1-sigma2=%.12g != 2R=%.12g: %w", diff, 2*p.Radius, ErrClosed)
	}
	return nil
}

func (s State) CheckPrincipalPlane(p Principal) error {
	tau := s.ShearAt(p.ThetaPDeg)
	if math.Abs(tau) > Tolerance {
		return fmt.Errorf("tau(theta_p)=%.12g exceeds tolerance %.3g", tau, Tolerance)
	}
	return nil
}

func (s State) CheckRotationToPrincipal(p Principal) error {
	rot := s.RotatedBy(p.ThetaPDeg)
	if math.Abs(rot.Tauxy) > Tolerance {
		return fmt.Errorf("tau' after rotation = %.12g, want ~0", rot.Tauxy)
	}
	if !closeTo(rot.Sigmax, p.Sigma1) {
		return fmt.Errorf("sigmax'=%.12g != sigma1=%.12g", rot.Sigmax, p.Sigma1)
	}
	if !closeTo(rot.Sigmay, p.Sigma2) {
		return fmt.Errorf("sigmay'=%.12g != sigma2=%.12g", rot.Sigmay, p.Sigma2)
	}
	return nil
}

func (s State) CheckInvariantDeterminant(rot State) error {
	before := s.Determinant()
	after := rot.Determinant()
	if !closeTo(before, after) {
		return fmt.Errorf("I2 before=%.12g after rotation=%.12g", before, after)
	}
	return nil
}
