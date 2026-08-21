package input

import (
	"mohr-2d/internal/failure"
	"mohr-2d/internal/stress"
)

type Spec struct {
	Sigmax   float64  `json:"sigmax"`
	Sigmay   float64  `json:"sigmay"`
	Tauxy    float64  `json:"tauxy"`
	Cohesion *float64 `json:"cohesion"`
	PhiDeg   *float64 `json:"phi_deg"`
	Unit     string   `json:"unit"`
}

func (s Spec) StressInput() (stress.Input, error) {
	return stress.NewInput(s.Sigmax, s.Sigmay, s.Tauxy)
}

func (s Spec) HasFailureParams() bool {
	return s.Cohesion != nil && s.PhiDeg != nil
}

func (s Spec) ResolveParams(cliCohesion, cliPhi *float64) (failure.Params, error) {
	c := s.Cohesion
	if cliCohesion != nil {
		c = cliCohesion
	}
	phi := s.PhiDeg
	if cliPhi != nil {
		phi = cliPhi
	}
	if c == nil {
		return failure.Params{}, ErrMissingCohesion
	}
	if phi == nil {
		return failure.Params{}, ErrMissingPhi
	}
	return failure.NewParams(*c, *phi)
}
