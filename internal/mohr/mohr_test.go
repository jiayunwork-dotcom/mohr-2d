package mohr

import (
	"math"
	"testing"

	"mohr-2d/internal/stress"
)

func TestCircleFromState(t *testing.T) {
	state := stress.State{Sigmax: 120, Sigmay: -30, Tauxy: 40}
	c := FromState(state)
	if !closeTo(c.Center, 45) {
		t.Errorf("centre=%.12g, want 45", c.Center)
	}
	if !closeTo(c.Radius, 85) {
		t.Errorf("radius=%.12g, want 85", c.Radius)
	}
	if !closeTo(c.Sigma1(), 130) {
		t.Errorf("sigma1=%.12g, want 130", c.Sigma1())
	}
	if !closeTo(c.Sigma2(), -40) {
		t.Errorf("sigma2=%.12g, want -40", c.Sigma2())
	}
	if !closeTo(c.TauMax(), 85) {
		t.Errorf("tau_max=%.12g, want 85", c.TauMax())
	}
}

func TestPointsOnCircle(t *testing.T) {
	state := stress.State{Sigmax: 120, Sigmay: -30, Tauxy: 40}
	c := FromState(state)
	thetas := []float64{0, 10, 30, 45, 90, 120, 160, 179}
	if err := c.CheckPointsOnCircle(thetas); err != nil {
		t.Error(err)
	}
}

func TestTauMaxIsRadius(t *testing.T) {
	states := []stress.State{
		{Sigmax: 120, Sigmay: -30, Tauxy: 40},
		{Sigmax: -50, Sigmay: -50, Tauxy: 0},
		{Sigmax: 0, Sigmay: 0, Tauxy: 100},
	}
	for _, s := range states {
		c := FromState(s)
		if err := c.CheckRadiusIsMaxShear(); err != nil {
			t.Errorf("state %v: %v", s, err)
		}
	}
}

func TestPlaneAngleRoundtrip(t *testing.T) {
	state := stress.State{Sigmax: 120, Sigmay: -30, Tauxy: 40}
	c := FromState(state)
	for _, th := range []float64{0, 14.0362, 30, 45, 90, 135, 170} {
		if err := c.RecomputePlaneAngle(th, 1e-6); err != nil {
			t.Errorf("theta=%v: %v", th, err)
		}
	}
}

func TestPlaneAngleAtPrincipalPlane(t *testing.T) {
	state := stress.State{Sigmax: 120, Sigmay: -30, Tauxy: 40}
	c := FromState(state)
	p := state.Principal()
	point := c.At(p.ThetaPDeg)
	back := c.PlaneAngleOf(point)
	if math.Abs(back-p.ThetaPDeg) > 1e-9 {
		t.Errorf("plane angle at principal plane=%.12g, want %.12g", back, p.ThetaPDeg)
	}
	if !closeTo(point.SigmaN, c.Sigma1()) {
		t.Errorf("sigma_n at theta_p=%.12g, want sigma1=%.12g", point.SigmaN, c.Sigma1())
	}
}

func TestCircleScaling(t *testing.T) {
	state := stress.State{Sigmax: 120, Sigmay: -30, Tauxy: 40}
	c := FromState(state)
	for _, factor := range []float64{0.5, 2} {
		if err := c.CheckScaling(factor); err != nil {
			t.Errorf("factor %v: %v", factor, err)
		}
	}
}

func TestDenseSamplesStayOnCircle(t *testing.T) {
	state := stress.State{Sigmax: 80, Sigmay: 20, Tauxy: -45}
	c := FromState(state)
	samples := c.DenseSamples(36)
	for _, s := range samples {
		if math.Abs(s.RadiusCheck-c.Radius*c.Radius) > 1e-6 {
			t.Errorf("theta=%g: r^2=%.12g, want %.12g", s.ThetaDeg, s.RadiusCheck, c.Radius*c.Radius)
		}
	}
}

func TestPolePointIsXFace(t *testing.T) {
	state := stress.State{Sigmax: 120, Sigmay: -30, Tauxy: 40}
	c := FromState(state)
	pole := c.PolePoint()
	if !closeTo(pole.SigmaN, 120) || !closeTo(pole.Tau, 40) {
		t.Errorf("pole=(%.4f, %.4f), want (120, 40)", pole.SigmaN, pole.Tau)
	}
}
