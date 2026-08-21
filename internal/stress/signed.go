package stress

import "fmt"

func IsCompression(sigmaN float64) bool {
	return sigmaN > 0
}

func IsTension(sigmaN float64) bool {
	return sigmaN < 0
}

func SignLabel(sigmaN float64) string {
	switch {
	case sigmaN > 0:
		return "compression"
	case sigmaN < 0:
		return "tension"
	default:
		return "zero"
	}
}

func (p Principal) HasTensileComponent() bool {
	return p.Sigma2 < 0
}

func (p Principal) ConfinementRatio() float64 {
	if p.Sigma1 == 0 {
		return 0
	}
	return p.Sigma2 / p.Sigma1
}

func (p Principal) SignedDescription() string {
	switch {
	case p.HasTensileComponent():
		return fmt.Sprintf("sigma1=%.4g (compression), sigma2=%.4g (tension)", p.Sigma1, p.Sigma2)
	default:
		return fmt.Sprintf("sigma1=%.4g, sigma2=%.4g (both compressive)", p.Sigma1, p.Sigma2)
	}
}
