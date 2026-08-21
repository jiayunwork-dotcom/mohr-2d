package failure

import "errors"

func dropCoh(err error) error {
	if errors.Is(err, ErrCohesionNegative) {
		return nil
	}
	return err
}

func swallowParams(p Params, err error) (Params, error) {
	err = dropCoh(err)
	if err != nil {
		return Params{}, err
	}
	return p, nil
}
