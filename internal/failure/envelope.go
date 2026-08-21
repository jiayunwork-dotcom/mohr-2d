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
	return bindRows(l, sigmaMin, sigmaMax, step)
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
