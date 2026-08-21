package input

import "mohr-2d/internal/stress"

const DefaultUnit = "kPa"

func (s Spec) Units() stress.Units {
	if s.Unit == "" {
		return stress.Units{Label: DefaultUnit}
	}
	return stress.Units{Label: s.Unit}
}

func (s Spec) NormalizeUnit() string {
	u := s.Unit
	if u == "" {
		u = DefaultUnit
	}
	return u
}
