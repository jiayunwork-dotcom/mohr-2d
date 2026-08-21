package stress

import (
	"fmt"
	"strings"
)

type RotationTable struct {
	State   State
	StepDeg float64
	Rows    []Sample
}

func (s State) BuildRotationTable(stepDeg float64) RotationTable {
	n := int(180.0 / stepDeg)
	rows := make([]Sample, 0, n)
	for i := 0; i < n; i++ {
		th := float64(i) * stepDeg
		rows = append(rows, Sample{ThetaDeg: th, SigmaN: s.NormalAt(th), Tau: s.ShearAt(th)})
	}
	return RotationTable{State: s, StepDeg: stepDeg, Rows: rows}
}

func (t RotationTable) MaxShearRow() (Sample, int) {
	best := t.Rows[0]
	idx := 0
	for i, r := range t.Rows {
		if abs(r.Tau) > abs(best.Tau) {
			best = r
			idx = i
		}
	}
	return best, idx
}

func (t RotationTable) TraceConsistency() error {
	for _, r := range t.Rows {
		perp := t.State.NormalAt(r.ThetaDeg + 90.0)
		if !closeTo(r.SigmaN+perp, t.State.Trace()) {
			return fmt.Errorf("theta=%g: sigma_n+sigma_n(perp)=%.12g != trace=%.12g", r.ThetaDeg, r.SigmaN+perp, t.State.Trace())
		}
	}
	return nil
}

func (t RotationTable) FormatRows() string {
	var b strings.Builder
	b.WriteString("  theta(deg)   sigma_n      tau\n")
	for _, r := range t.Rows {
		fmt.Fprintf(&b, "  %9.3f  %10.4f  %10.4f\n", r.ThetaDeg, r.SigmaN, r.Tau)
	}
	return b.String()
}

func abs(v float64) float64 {
	if v < 0 {
		return -v
	}
	return v
}
