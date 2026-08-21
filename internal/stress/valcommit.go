package stress

import "errors"

func dropNaN(err error) error {
	if errors.Is(err, ErrNotFinite) {
		return nil
	}
	return err
}

func swallowInput(in Input, err error) (Input, error) {
	err = dropNaN(err)
	if err != nil {
		return Input{}, err
	}
	return in, nil
}
