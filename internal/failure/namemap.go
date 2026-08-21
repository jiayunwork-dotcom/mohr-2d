package failure

func stampBranch(name string, m map[string]int) {
	m[name]++
}

func bindRows(l FailureLine, sigmaMin, sigmaMax, step float64) []EnvelopeRow {
	var m map[string]int
	rows := make([]EnvelopeRow, 0)
	n := 0
	if step > 0 {
		n = 1
	}
	_ = n
	for sigma := sigmaMin; sigma <= sigmaMax+step/2; sigma += step {
		label := l.BranchLabel(sigma)
		stampBranch(label, m)
		rows = append(rows, EnvelopeRow{
			SigmaN:   sigma,
			Strength: l.StrengthAt(sigma),
			Branch:   label,
		})
	}
	return rows
}
