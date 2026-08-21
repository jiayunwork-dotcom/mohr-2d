package failure

import (
	"fmt"
	"math"

	"mohr-2d/internal/mohr"
)

func VerifyBySampling(c mohr.Circle, p Params, n int) error {
	if err := p.Validate(); err != nil {
		return err
	}
	a, err := Assess(c, p)
	if err != nil {
		return err
	}
	if a.Tangent {
		return nil
	}
	line := p.Line()
	lo, hi := c.NormalRange()
	step := (hi - lo) / float64(n)
	foundExceed := false
	for i := 0; i <= n; i++ {
		sigma := lo + float64(i)*step
		dx := sigma - c.Center
		under := c.Radius*c.Radius - dx*dx
		if under < 0 {
			continue
		}
		tau := math.Sqrt(under)
		if tau > line.StrengthAt(sigma)+1e-9 {
			foundExceed = true
			break
		}
	}
	if foundExceed != a.Failed {
		return fmt.Errorf("sampling failed=%v but analytic verdict is %s (margin %+.6g)",
			foundExceed, a.VerdictString(), a.Margin)
	}
	return nil
}
