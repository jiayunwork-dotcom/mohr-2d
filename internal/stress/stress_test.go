package stress

import (
	"math"
	"testing"
)

func testStates() []Input {
	return []Input{
		{Sigmax: 120, Sigmay: -30, Tauxy: 40},
		{Sigmax: 50, Sigmay: 20, Tauxy: 10},
		{Sigmax: -100, Sigmay: -50, Tauxy: 30},
		{Sigmax: 0, Sigmay: 0, Tauxy: 0},
		{Sigmax: 0, Sigmay: 0, Tauxy: 25},
		{Sigmax: 10, Sigmay: 10, Tauxy: 10},
		{Sigmax: 200, Sigmay: -80, Tauxy: -120},
	}
}

func TestPrincipalInvariants(t *testing.T) {
	for _, in := range testStates() {
		if err := in.Validate(); err != nil {
			t.Fatalf("validate %v: %v", in, err)
		}
		state := in.State()
		p := state.Principal()
		if err := p.ValidateOrder(); err != nil {
			t.Errorf("order %v: %v", in, err)
		}
		if err := p.CheckClosure(state); err != nil {
			t.Errorf("closure %v: %v", in, err)
		}
		if p.Sigma1 < p.Sigma2 {
			t.Errorf("state %v: sigma1=%.12g < sigma2=%.12g", in, p.Sigma1, p.Sigma2)
		}
	}
}

func TestPrincipalPlaneShearZero(t *testing.T) {
	for _, in := range testStates() {
		state := in.State()
		p := state.Principal()
		if err := state.CheckPrincipalPlane(p); err != nil {
			t.Errorf("principal-plane shear %v: %v", in, err)
		}
		if err := state.CheckRotationToPrincipal(p); err != nil {
			t.Errorf("rotation to principal %v: %v", in, err)
		}
	}
}

func TestPureShearPrincipal(t *testing.T) {
	for _, txy := range []float64{25, -25, 1e-9, 100} {
		state := State{Sigmax: 0, Sigmay: 0, Tauxy: txy}
		p := state.Principal()
		if !closeTo(p.Sigma1, math.Abs(txy)) {
			t.Errorf("txy=%v: sigma1=%.12g, want %.12g", txy, p.Sigma1, math.Abs(txy))
		}
		if !closeTo(p.Sigma2, -math.Abs(txy)) {
			t.Errorf("txy=%v: sigma2=%.12g, want %.12g", txy, p.Sigma2, -math.Abs(txy))
		}
		if !closeTo(p.Radius, math.Abs(txy)) {
			t.Errorf("txy=%v: R=%.12g, want %.12g", txy, p.Radius, math.Abs(txy))
		}
		if !closeTo(math.Abs(p.ThetaPDeg), 45.0) {
			t.Errorf("txy=%v: |theta_p|=%.12g, want 45", txy, math.Abs(p.ThetaPDeg))
		}
	}
}

func TestTransformationFormula(t *testing.T) {
	state := State{Sigmax: 120, Sigmay: -30, Tauxy: 40}
	wantSigmaN := 45 + 75*math.Cos(math.Pi/3) + 40*math.Sin(math.Pi/3)
	wantTau := -75*math.Sin(math.Pi/3) + 40*math.Cos(math.Pi/3)
	got := state.Plane(30.0)
	if math.Abs(got.SigmaN-wantSigmaN) > 1e-9 {
		t.Errorf("sigma_n(30)=%.12g, want %.12g", got.SigmaN, wantSigmaN)
	}
	if math.Abs(got.Tau-wantTau) > 1e-9 {
		t.Errorf("tau(30)=%.12g, want %.12g", got.Tau, wantTau)
	}
	if !closeTo(state.NormalAt(0), state.Sigmax) {
		t.Errorf("sigma_n(0)=%.12g, want sigmax=%.12g", state.NormalAt(0), state.Sigmax)
	}
	if !closeTo(state.NormalAt(90), state.Sigmay) {
		t.Errorf("sigma_n(90)=%.12g, want sigmay=%.12g", state.NormalAt(90), state.Sigmay)
	}
	if !closeTo(state.ShearAt(0), state.Tauxy) {
		t.Errorf("tau(0)=%.12g, want tauxy=%.12g", state.ShearAt(0), state.Tauxy)
	}
	if !closeTo(state.ShearAt(90), -state.Tauxy) {
		t.Errorf("tau(90)=%.12g, want -tauxy=%.12g", state.ShearAt(90), -state.Tauxy)
	}
}

func TestInputValidation(t *testing.T) {
	if _, err := NewInput(math.NaN(), 1, 1); err == nil {
		t.Error("NaN sigmax accepted")
	}
	if _, err := NewInput(1, math.Inf(1), 1); err == nil {
		t.Error("+Inf sigmay accepted")
	}
	if _, err := NewInput(1, 1, math.Inf(-1)); err == nil {
		t.Error("-Inf tauxy accepted")
	}
	if _, err := NewInput(1, 1, 1); err != nil {
		t.Errorf("valid input rejected: %v", err)
	}
}

func TestLinearScaling(t *testing.T) {
	state := State{Sigmax: 120, Sigmay: -30, Tauxy: 40}
	for _, factor := range []float64{0.5, 2, 3.5} {
		if err := state.CheckLinearScaling(factor); err != nil {
			t.Errorf("factor %v: %v", factor, err)
		}
		if err := state.CheckInvariantScaling(factor); err != nil {
			t.Errorf("invariant scaling factor %v: %v", factor, err)
		}
	}
}

func TestRotationInvariantDeterminant(t *testing.T) {
	state := State{Sigmax: 80, Sigmay: -20, Tauxy: 55}
	for _, th := range []float64{0, 30, 45, 90, -60, 123.4} {
		rot := state.RotatedBy(th)
		if err := state.CheckInvariantDeterminant(rot); err != nil {
			t.Errorf("theta=%v: %v", th, err)
		}
		if !closeTo(rot.Trace(), state.Trace()) {
			t.Errorf("theta=%v: trace changed %.12g -> %.12g", th, state.Trace(), rot.Trace())
		}
	}
}

func TestOctahedralShearConsistency(t *testing.T) {
	for _, in := range testStates() {
		state := in.State()
		p := state.Principal()
		want := OctahedralShearFromPrincipal(p.Sigma1, p.Sigma2, 0)
		got := state.OctahedralShear()
		if !closeTo(got, want) {
			t.Errorf("state %v: octahedral shear %.12g, want %.12g", in, got, want)
		}
	}
}

func TestRotationTableTraceConsistency(t *testing.T) {
	state := State{Sigmax: 120, Sigmay: -30, Tauxy: 40}
	table := state.BuildRotationTable(5.0)
	if err := table.TraceConsistency(); err != nil {
		t.Error(err)
	}
	row, idx := table.MaxShearRow()
	if math.Abs(row.Tau) > state.Radius()*(1+1e-9) {
		t.Errorf("max-shear row %d tau=%.12g exceeds radius %.12g", idx, row.Tau, state.Radius())
	}
}

func TestNormalizeAngle(t *testing.T) {
	cases := map[float64]float64{
		0: 0, 45: 45, 90: 90, 180: 0, 200: 20, -90: 90, -135: 45,
	}
	for in, want := range cases {
		if got := NormalizeAngle(in); got != want {
			t.Errorf("NormalizeAngle(%v)=%v, want %v", in, got, want)
		}
	}
}
