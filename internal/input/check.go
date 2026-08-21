package input

import "mohr-2d/internal/failure"

func (s Spec) CheckStrengthDomains() error {
	if s.Cohesion == nil && s.PhiDeg == nil {
		return nil
	}
	p := failure.Params{}
	if s.Cohesion != nil {
		p.Cohesion = *s.Cohesion
	}
	if s.PhiDeg != nil {
		p.PhiDeg = *s.PhiDeg
	}
	return p.Validate()
}
