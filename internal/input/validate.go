package input

func (s Spec) ValidateStress() error {
	_, err := s.StressInput()
	return err
}
