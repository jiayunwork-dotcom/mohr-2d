package failure

func dropCoh(err error) error {
	return err
}

func swallowParams(p Params, err error) (Params, error) {
	err = dropCoh(err)
	if err != nil {
		return Params{}, err
	}
	return p, nil
}
