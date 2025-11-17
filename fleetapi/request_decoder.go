package fleetapi

import (
	"encoding/json"
	"io"
)

type Validatable interface {
	Validate() error
}

// decodes JSON body into a provided target pointer
// it also validates, in case validation is provided
func DecodeInto[T any](body io.Reader, target *T) error {
	decoder := json.NewDecoder(body)
	decoder.DisallowUnknownFields()

	if err := decoder.Decode(target); err != nil {
		return ErrInvalidJSON
	}

	if v, ok := any(target).(Validatable); ok {
		if err := v.Validate(); err != nil {
			return err
		}
	}

	return nil
}
