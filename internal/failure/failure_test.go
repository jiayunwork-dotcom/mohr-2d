package failure

import (
	"math"
	"testing"

	"mohr-2d/internal/mohr"
	"mohr-2d/internal/stress"
)

func closeTo(a, b float64) bool {
	return math.Abs(a-b) <= 1e-9*math.Max(1.0, math.Max(math.Abs(a), math.Abs(b)))
}

func TestParamsValidation(t *testing.T) {
	if _, err := NewParams(-1, 20); err == nil {
		t.Error("negative cohesion accepted")
	}
	if _, err := NewParams(10, 90); err == nil {
		t.Error("phi=90 accepted")
	}
	if _, err := NewParams(10, -1); err == nil {
		t.Error("negative phi accepted")
	}
	if _, err := NewParams(math.NaN(), 20); err == nil {
		t.Error("NaN cohesion accepted")
	}
	if _, err := NewParams(10, math.Inf(1)); err == nil {
		t.Error("Inf phi accepted")
	}
	if _, err := NewParams(10, 89.999); err != nil {
		t.Errorf("valid params rejected: %v", err)
	}
}

func circle(center, radius float64) mohr.Circle {
	sx := center + radius
	sy := center - radius
	return mohr.FromState(stress.State{Sigmax: sx, Sigmay: sy, Tauxy: 0})
}

func TestTrescaDegenerate(t *testing.T) {
	c := circle(45, 85)
	cases := []struct {
		cohesion float64
		failed   bool
		margin   float64
	}{
		{80, true, 5},
		{85, true, 0},
		{90, false, -5},
	}
	for _, tc := range cases {
		a, err := AssessTresca(c, tc.cohesion)
		if err != nil {
			t.Fatalf("cohesion=%v: %v", tc.cohesion, err)
		}
		if a.Failed != tc.failed {
			t.Errorf("cohesion=%v: failed=%v, want %v", tc.cohesion, a.Failed, tc.failed)
		}
		if math.Abs(a.Margin-tc.margin) > 1e-9 {
			t.Errorf("cohesion=%v: margin=%.12g, want %.12g", tc.cohesion, a.Margin, tc.margin)
		}
	}
}

func TestMohrCoulombJudgement(t *testing.T) {
	c := circle(30, 25)
	phis := []struct {
		phi    float64
		failed bool
	}{
		{5, true},
		{10, true},
		{15, false},
		{30, false},
	}
	for _, tc := range phis {
		p := Params{Cohesion: 20, PhiDeg: tc.phi}
		a, err := Assess(c, p)
		if err != nil {
			t.Fatalf("phi=%v: %v", tc.phi, err)
		}
		if a.Failed != tc.failed {
			t.Errorf("phi=%v: failed=%v, want %v (margin %+.6g)", tc.phi, a.Failed, tc.failed, a.Margin)
		}
	}
}

func TestPhiIncreaseFromFailToSafe(t *testing.T) {
	c := circle(30, 25)
	params := Params{Cohesion: 20, PhiDeg: 5}
	a, err := Assess(c, params)
	if err != nil {
		t.Fatal(err)
	}
	if !a.Failed {
		t.Fatalf("phi=5 must fail, got %s", a.VerdictString())
	}
	for _, phi := range []float64{15, 20, 30, 45} {
		p := Params{Cohesion: 20, PhiDeg: phi}
		got, err := Assess(c, p)
		if err != nil {
			t.Fatal(err)
		}
		if got.Failed {
			t.Errorf("phi=%v: same stress point should become safe, got %s", phi, got.VerdictString())
		}
	}
}

func TestExampleStressPointPhiSensitivity(t *testing.T) {
	state := stress.State{Sigmax: 120, Sigmay: -30, Tauxy: 40}
	c := mohr.FromState(state)
	low, err := Assess(c, Params{Cohesion: 80, PhiDeg: 5})
	if err != nil {
		t.Fatal(err)
	}
	high, err := Assess(c, Params{Cohesion: 80, PhiDeg: 20})
	if err != nil {
		t.Fatal(err)
	}
	if !low.Failed {
		t.Errorf("phi=5 must fail on the example stress point, got %s", low.VerdictString())
	}
	if high.Failed {
		t.Errorf("phi=20 must be safe on the example stress point, got %s", high.VerdictString())
	}
}

func TestMarginSign(t *testing.T) {
	c := circle(30, 25)
	failed, err := Assess(c, Params{Cohesion: 20, PhiDeg: 5})
	if err != nil {
		t.Fatal(err)
	}
	if failed.Margin <= 0 {
		t.Errorf("failed case margin=%.12g, want > 0", failed.Margin)
	}
	safe, err := Assess(c, Params{Cohesion: 20, PhiDeg: 15})
	if err != nil {
		t.Fatal(err)
	}
	if safe.Margin >= 0 {
		t.Errorf("safe case margin=%.12g, want < 0", safe.Margin)
	}
}

func TestTangentDetected(t *testing.T) {
	c := circle(30, 25)
	crit, err := CriticalCohesion(c, 15)
	if err != nil {
		t.Fatal(err)
	}
	a, err := Assess(c, Params{Cohesion: crit, PhiDeg: 15})
	if err != nil {
		t.Fatal(err)
	}
	if !a.Tangent {
		t.Errorf("cohesion=%.9g must be tangent, got margin=%.9g", crit, a.Margin)
	}
	if !a.Failed {
		t.Errorf("tangency counts as failure, got %s", a.VerdictString())
	}
}

func TestCriticalCohesionSeparates(t *testing.T) {
	c := circle(30, 25)
	crit, err := CriticalCohesion(c, 15)
	if err != nil {
		t.Fatal(err)
	}
	below, err := Assess(c, Params{Cohesion: crit - 1, PhiDeg: 15})
	if err != nil {
		t.Fatal(err)
	}
	above, err := Assess(c, Params{Cohesion: crit + 1, PhiDeg: 15})
	if err != nil {
		t.Fatal(err)
	}
	if !below.Failed {
		t.Errorf("cohesion below critical must fail, got %s", below.VerdictString())
	}
	if above.Failed {
		t.Errorf("cohesion above critical must be safe, got %s", above.VerdictString())
	}
}

func TestVerifyBySamplingAgrees(t *testing.T) {
	c := circle(30, 25)
	for _, phi := range []float64{5, 10, 15, 20, 30} {
		p := Params{Cohesion: 20, PhiDeg: phi}
		if err := VerifyBySampling(c, p, 5000); err != nil {
			t.Errorf("phi=%v: %v", phi, err)
		}
	}
}

func TestEnvelopeTableBranches(t *testing.T) {
	line := Params{Cohesion: 20, PhiDeg: 15}.Line()
	rows := line.EnvelopeTable(-10, 10, 5)
	if len(rows) != 5 {
		t.Fatalf("envelope rows=%d, want 5", len(rows))
	}
	if !closeTo(rows[0].Strength, 20) {
		t.Errorf("strength at sigma=-10=%.12g, want 20 (horizontal branch)", rows[0].Strength)
	}
	if rows[0].Branch != "horizontal" {
		t.Errorf("branch at sigma=-10=%q, want horizontal", rows[0].Branch)
	}
	tan15 := math.Tan(15 * math.Pi / 180)
	if !closeTo(rows[4].Strength, 20+10*tan15) {
		t.Errorf("strength at sigma=10=%.12g, want %.12g", rows[4].Strength, 20+10*tan15)
	}
	if rows[4].Branch != "frictional" {
		t.Errorf("branch at sigma=10=%q, want frictional", rows[4].Branch)
	}
}

func TestCriticalPlaneAngle(t *testing.T) {
	c := circle(30, 25)
	a, err := Assess(c, Params{Cohesion: 20, PhiDeg: 5})
	if err != nil {
		t.Fatal(err)
	}
	theta := a.CriticalPlaneDeg(c)
	point := c.At(theta)
	if !closeTo(point.SigmaN, a.CriticalSigmaN) {
		t.Errorf("critical plane sigma_n=%.12g, want %.12g", point.SigmaN, a.CriticalSigmaN)
	}
	if math.Abs(point.Tau-a.CriticalTau) > 1e-6 {
		t.Errorf("critical plane tau=%.12g, want %.12g", point.Tau, a.CriticalTau)
	}
}

func TestBorderlinePhiBetweenKnownValues(t *testing.T) {
	c := circle(30, 25)
	phiStar, err := BorderlinePhi(c, 20, 0, 60, 80)
	if err != nil {
		t.Fatal(err)
	}
	if phiStar <= 5 || phiStar >= 15 {
		t.Errorf("borderline phi=%.6g, want inside (5, 15)", phiStar)
	}
	lo, _ := Assess(c, Params{Cohesion: 20, PhiDeg: phiStar - 0.5})
	hi, _ := Assess(c, Params{Cohesion: 20, PhiDeg: phiStar + 0.5})
	if !lo.Failed {
		t.Errorf("phi below borderline must fail, got %s", lo.VerdictString())
	}
	if hi.Failed {
		t.Errorf("phi above borderline must be safe, got %s", hi.VerdictString())
	}
}
