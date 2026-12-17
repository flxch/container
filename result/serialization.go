package result

import (
	"encoding/json"
	"errors"
	"fmt"
)

// `String` returns the string representation of the result `r`.
func (r Result[T]) String() string {
	if r.IsErr() {
		return fmt.Sprintf("Err(%v)", r.err)
	}
	return fmt.Sprintf("%v", r.ok)
}

// MarshalJSON marshals a successful result as {"ok": value} and an error
// result as {"err": message}.
func (r Result[T]) MarshalJSON() ([]byte, error) {
	if r.IsErr() {
		var message *string
		if r.err != nil {
			value := r.err.Error()
			message = &value
		}
		return json.Marshal(struct {
			Err *string `json:"err"`
		}{Err: message})
	}

	return json.Marshal(struct {
		Ok T `json:"ok"`
	}{Ok: r.ok})
}

// UnmarshalJSON unmarshals a tagged result. Error messages are restored as
// plain errors and do not retain their original concrete error type.
func (r *Result[T]) UnmarshalJSON(data []byte) error {
	var tagged map[string]json.RawMessage
	if err := json.Unmarshal(data, &tagged); err != nil {
		return err
	}
	if len(tagged) != 1 {
		return errors.New("result must contain exactly one of \"ok\" or \"err\"")
	}

	if value, ok := tagged["ok"]; ok {
		var decoded T
		if err := json.Unmarshal(value, &decoded); err != nil {
			return err
		}
		*r = Ok(decoded)
		return nil
	}

	if value, ok := tagged["err"]; ok {
		var message *string
		if err := json.Unmarshal(value, &message); err != nil {
			return err
		}
		if message == nil {
			*r = Err[T](nil)
			return nil
		}
		*r = Err[T](errors.New(*message))
		return nil
	}

	return errors.New("result must contain exactly one of \"ok\" or \"err\"")
}
