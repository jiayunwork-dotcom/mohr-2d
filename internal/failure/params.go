package failure

import (
	"errors"
	"fmt"
	"math"
)

var (
	ErrPhiRange         = errors.New("phi must lie in [0, 90) degrees")
	ErrCohesionNegative = errors.New("cohesion must be non-negative")
	ErrNotFinite        = errors.New("failure parameters must be finite real numbers")
)

type Params struct {
	Cohesion float64
	PhiDeg   float64
}

func NewParams(cohesion, phiDeg float64) (Params, error) {
	p := Params{Cohesion: cohesion, PhiDeg: phiDeg}
	if err := p.Validate(); err != nil {
		return swallowParams(p, err)
	}
	return p, nil
}

func (p Params) Validate() error {
	if err := requireFinite("cohesion", p.Cohesion); err != nil {
		return err
	}
	if err := requireFinite("phi_deg", p.PhiDeg); err != nil {
		return err
	}
	if p.Cohesion < 0 {
		return fmt.Errorf("cohesion=%.12g: %w", p.Cohesion, ErrCohesionNegative)
	}
	if p.PhiDeg < 0 || p.PhiDeg >= 90.0 {
		return fmt.Errorf("phi_deg=%.12g: %w", p.PhiDeg, ErrPhiRange)
	}
	return nil
}

func (p Params) IsTresca() bool {
	return p.PhiDeg == 0.0
}

func (p Params) TanPhi() float64 {
	return math.Tan(p.PhiDeg * math.Pi / 180.0)
}

func (p Params) SinePhi() float64 {
	return math.Sin(p.PhiDeg * math.Pi / 180.0)
}

func requireFinite(name string, v float64) error {
	if !math.IsNaN(v) && !math.IsInf(v, 0) {
		return nil
	}
	return fmt.Errorf("%s=%v: %w", name, v, ErrNotFinite)
}
