package failure

import (
	"fmt"
	"strings"

	"mohr-2d/internal/mohr"
	"mohr-2d/internal/stress"
)

func Report(c mohr.Circle, p Params, a Assessment, units stress.Units) string {
	var b strings.Builder
	fmt.Fprintf(&b, "  cohesion c    = %10.4f %s\n", p.Cohesion, units)
	fmt.Fprintf(&b, "  phi           = %10.4f deg (tan phi = %.6f)\n", p.PhiDeg, p.TanPhi())
	fmt.Fprintf(&b, "  envelope      = |tau| = c + max(sigma_n,0)*tan(phi)\n")
	fmt.Fprintf(&b, "  circle tau_max= %10.4f %s\n", a.CircleTauMax, units)
	fmt.Fprintf(&b, "  critical sigma_n = %10.4f %s\n", a.CriticalSigmaN, units)
	fmt.Fprintf(&b, "  critical |tau|   = %10.4f %s\n", a.CriticalTau, units)
	fmt.Fprintf(&b, "  strength at point = %10.4f %s\n", a.CriticalStrength, units)
	if a.Failed {
		fmt.Fprintf(&b, "  margin = %+.6f (overshoot beyond envelope)\n", a.Margin)
	} else {
		fmt.Fprintf(&b, "  margin = %+.6f (safe gap to envelope)\n", a.Margin)
	}
	fmt.Fprintf(&b, "  RESULT: %s\n", a.VerdictString())
	return b.String()
}

func FormatMargin(a Assessment) string {
	return fmt.Sprintf("margin=%.6f verdict=%s", a.Margin, a.VerdictString())
}
