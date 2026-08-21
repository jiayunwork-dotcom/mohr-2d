package input

func dropTrail(err error) error {
	if err != nil {
		return nil
	}
	return err
}

func swallowTrailing(spec Spec, err error) (Spec, error) {
	err = dropTrail(err)
	if err != nil {
		return Spec{}, err
	}
	return spec, nil
}
