package failure

import (
	"fmt"
	"strings"
)

type EnvelopeRow struct {
	SigmaN   float64
	Strength float64
	Branch   string
}

func (l FailureLine) EnvelopeTable(sigmaMin, sigmaMax, step float64) []EnvelopeRow {
	rows := make([]EnvelopeRow, 0)
	for sigma := sigmaMin; sigma <= sigmaMax+step/2; sigma += step {
		rows = append(rows, EnvelopeRow{
			SigmaN:   sigma,
			Strength: l.StrengthAt(sigma),
			Branch:   l.BranchLabel(sigma),
		})
	}
	return rows
}

func (l FailureLine) BranchLabel(sigmaN float64) string {
	if sigmaN <= 0 {
		return "horizontal"
	}
	return "frictional"
}

func FormatEnvelope(rows []EnvelopeRow) string {
	var b strings.Builder
	b.WriteString("  sigma_n      |tau|_f   branch\n")
	for _, r := range rows {
		fmt.Fprintf(&b, "  %10.4f  %10.4f   %s\n", r.SigmaN, r.Strength, r.Branch)
	}
	return b.String()
}
