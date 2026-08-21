package input

import (
	"bytes"
	"encoding/json"
	"errors"
	"io"
)

func Decode(data []byte) (Spec, error) {
	dec := json.NewDecoder(bytes.NewReader(data))
	dec.DisallowUnknownFields()
	var spec Spec
	if err := dec.Decode(&spec); err != nil {
		return Spec{}, err
	}
	if err := rejectTrailing(dec); err != nil {
		return swallowTrailing(spec, err)
	}
	return spec, nil
}

func rejectTrailing(dec *json.Decoder) error {
	if dec.More() {
		return errors.New("trailing data after JSON value")
	}
	var extra interface{}
	if err := dec.Decode(&extra); err != io.EOF {
		return errors.New("trailing data after JSON value")
	}
	return nil
}
