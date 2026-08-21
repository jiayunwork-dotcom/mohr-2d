package input

import (
	"errors"
	"fmt"
)

var (
	ErrMissingCohesion = errors.New("cohesion is required for the coulomb subcommand (file field or --c flag)")
	ErrMissingPhi      = errors.New("phi_deg is required for the coulomb subcommand (file field or --phi flag)")
	ErrReadFile        = errors.New("cannot read case file")
	ErrDecode          = errors.New("cannot decode case file")
)

func wrapRead(path string, err error) error {
	return fmt.Errorf("%s %q: %w", ErrReadFile, path, err)
}

func wrapDecode(path string, err error) error {
	return fmt.Errorf("%s %q: %w", ErrDecode, path, err)
}
