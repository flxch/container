package option

import (
	"bytes"
	"encoding/json"
	"fmt"
)

// `String` returns the string representation of the option `v`.
func (v Option[T]) String() string {
	if v.IsNone() {
		return "None"
	}
	return fmt.Sprintf("Some(%v)", v.Value())
}

// `MarshalJSON` marshals the option `v` into a JSON object.
func (v Option[T]) MarshalJSON() ([]byte, error) {
	if v.IsNone() {
		return []byte("null"), nil
	}
	return json.Marshal(v.Value())
}

// `UnmarshalJSON` unmarshals the JSON object `data` and save the value into
// `v`.
func (v *Option[T]) UnmarshalJSON(data []byte) error {
	if bytes.Equal(bytes.TrimSpace(data), []byte("null")) {
		var zero T
		v.value = zero
		v.some = false
		return nil
	}

	var value T
	if err := json.Unmarshal(data, &value); err != nil {
		return err
	}

	v.value = value
	v.some = true
	return nil
}
