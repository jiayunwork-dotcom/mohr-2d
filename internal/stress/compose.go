package stress

import "fmt"

func (s State) Add(o State) State {
	return State{
		Sigmax: s.Sigmax + o.Sigmax,
		Sigmay: s.Sigmay + o.Sigmay,
		Tauxy:  s.Tauxy + o.Tauxy,
	}
}

func (s State) Subtract(o State) State {
	return State{
		Sigmax: s.Sigmax - o.Sigmax,
		Sigmay: s.Sigmay - o.Sigmay,
		Tauxy:  s.Tauxy - o.Tauxy,
	}
}

func (s State) HydrostaticPart() State {
	avg := s.AverageNormal()
	return State{Sigmax: avg, Sigmay: avg, Tauxy: 0}
}

func (s State) Reassemble() error {
	sum := s.HydrostaticPart().Add(s.Deviatoric())
	if !sum.Equal(s) {
		return fmt.Errorf("hydrostatic+deviatoric=%.6g,%.6g,%.6g != original %.6g,%.6g,%.6g",
			sum.Sigmax, sum.Sigmay, sum.Tauxy, s.Sigmax, s.Sigmay, s.Tauxy)
	}
	return nil
}

func CheckAdditivity(a, b State, thetaDeg float64) error {
	sum := a.Add(b)
	if !closeTo(sum.Trace(), a.Trace()+b.Trace()) {
		return fmt.Errorf("trace(add)=%.12g, want %.12g", sum.Trace(), a.Trace()+b.Trace())
	}
	ra := a.RotatedBy(thetaDeg)
	rb := b.RotatedBy(thetaDeg)
	rsum := ra.Add(rb)
	if !rsum.Equal(sum.RotatedBy(thetaDeg)) {
		return fmt.Errorf("rotation does not commute with addition at theta=%g", thetaDeg)
	}
	return nil
}
