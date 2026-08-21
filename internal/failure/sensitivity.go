package failure

import (
	"fmt"
	"strings"

	"mohr-2d/internal/mohr"
)

type SweepRow struct {
	Parameter string
	Value     float64
	Failed    bool
	Margin    float64
	Verdict   string
}

func PhiSweep(c mohr.Circle, cohesion float64, phisDeg []float64) ([]SweepRow, error) {
	rows := make([]SweepRow, 0, len(phisDeg))
	for _, phi := range phisDeg {
		p := Params{Cohesion: cohesion, PhiDeg: phi}
		if err := p.Validate(); err != nil {
			return nil, err
		}
		a, err := Assess(c, p)
		if err != nil {
			return nil, err
		}
		rows = append(rows, SweepRow{
			Parameter: "phi_deg",
			Value:     phi,
			Failed:    a.Failed,
			Margin:    a.Margin,
			Verdict:   a.VerdictString(),
		})
	}
	return rows, nil
}

func CohesionSweep(c mohr.Circle, phiDeg float64, cohesions []float64) ([]SweepRow, error) {
	rows := make([]SweepRow, 0, len(cohesions))
	for _, c0 := range cohesions {
		p := Params{Cohesion: c0, PhiDeg: phiDeg}
		if err := p.Validate(); err != nil {
			return nil, err
		}
		a, err := Assess(c, p)
		if err != nil {
			return nil, err
		}
		rows = append(rows, SweepRow{
			Parameter: "cohesion",
			Value:     c0,
			Failed:    a.Failed,
			Margin:    a.Margin,
			Verdict:   a.VerdictString(),
		})
	}
	return rows, nil
}

func FormatSweep(rows []SweepRow) string {
	var b strings.Builder
	b.WriteString("  value      margin      verdict\n")
	for _, r := range rows {
		fmt.Fprintf(&b, "  %10.4f  %+.6f  %s\n", r.Value, r.Margin, r.Verdict)
	}
	return b.String()
}
