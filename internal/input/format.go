package input

import (
	"bytes"
	"encoding/json"
	"fmt"
)

func (s Spec) MarshalText() (string, error) {
	var buf bytes.Buffer
	enc := json.NewEncoder(&buf)
	enc.SetIndent("", "  ")
	if err := enc.Encode(s); err != nil {
		return "", fmt.Errorf("marshal spec: %w", err)
	}
	return buf.String(), nil
}

func (s Spec) Describe() string {
	u := s.NormalizeUnit()
	line := fmt.Sprintf("sigmax=%.6g %s, sigmay=%.6g %s, tauxy=%.6g %s",
		s.Sigmax, u, s.Sigmay, u, s.Tauxy, u)
	if s.Cohesion != nil {
		line += fmt.Sprintf(", cohesion=%.6g %s", *s.Cohesion, u)
	}
	if s.PhiDeg != nil {
		line += fmt.Sprintf(", phi=%.6g deg", *s.PhiDeg)
	}
	return line
}
