package result_test

import (
	"encoding/json"
	"errors"
	"fmt"
	"testing"

	"github.com/flxch/container/result"
)

// Examples.

func ExampleResult() {
	div := func(n, m int) (int, error) {
		if m == 0 {
			return 0, fmt.Errorf("division by zero")
		}
		return n / m, nil
	}

	r := result.Wrap(div(8, 2))
	s := result.Wrap(div(8, 0))

	fmt.Printf("%v\n", r)
	fmt.Printf("%v\n", s)

	// Output:
	// 4
	// Err(division by zero)
}

// Tests.

func TestResult(t *testing.T) {
	r := result.Ok(4)
	s := result.Ok("foo")
	u := result.Err[int](fmt.Errorf("division by zero"))

	if !r.IsOk() || !s.IsOk() {
		t.Errorf("expected a value")
	}
	if r.IsErr() || s.IsErr() {
		t.Errorf("did not expect an error")
	}

	if !u.IsErr() {
		t.Errorf("expected an error")
	}
	if u.IsOk() {
		t.Errorf("did not expect a value")
	}

	if r.Value() != 4 || s.Value() != "foo" {
		t.Errorf("values do not match")
	}
	// Must be the last check in this test.
	defer func() {
		if r := recover(); r == nil {
			t.Errorf("exptected a panic")
		}
	}()
	// Panic and check in the defer function whether the panic happens.
	u.Value()
}

func TestWrap(t *testing.T) {
	div := func(n, m int) (int, error) {
		if m == 0 {
			return 0, fmt.Errorf("division by 0")
		}
		return n / m, nil
	}

	r := result.Wrap(div(8, 2))
	if k, err := r.Unwrap(); err != nil || k != 4 {
		t.Errorf("failed to unwrap result %s", r)
	}
	s := result.Wrap(div(8, 0))
	if _, err := s.Unwrap(); err == nil {
		t.Errorf("failed to unwrap result %s", r)
	}
}

func TestErrNil(t *testing.T) {
	r := result.Err[int](nil)
	if !r.IsErr() || r.IsOk() {
		t.Fatal("Err(nil) must remain an error result")
	}
}

func TestJSONRoundTrip(t *testing.T) {
	tests := []struct {
		name string
		in   result.Result[int]
		want string
	}{
		{name: "ok", in: result.Ok(4), want: `{"ok":4}`},
		{name: "err", in: result.Err[int](errors.New("failed")), want: `{"err":"failed"}`},
		{name: "nil err", in: result.Err[int](nil), want: `{"err":null}`},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			data, err := json.Marshal(tt.in)
			if err != nil {
				t.Fatal(err)
			}
			if string(data) != tt.want {
				t.Fatalf("MarshalJSON() = %s, want %s", data, tt.want)
			}

			var got result.Result[int]
			if err := json.Unmarshal(data, &got); err != nil {
				t.Fatal(err)
			}
			if got.IsOk() != tt.in.IsOk() || got.IsErr() != tt.in.IsErr() {
				t.Fatalf("round-trip state = (ok: %t, err: %t), want (ok: %t, err: %t)",
					got.IsOk(), got.IsErr(), tt.in.IsOk(), tt.in.IsErr())
			}
			if tt.in.IsErr() && tt.in.Error() != nil && got.Error().Error() != tt.in.Error().Error() {
				t.Fatalf("round-trip error = %q, want %q", got.Error(), tt.in.Error())
			}
			if tt.in.IsOk() && got.Value() != tt.in.Value() {
				t.Fatalf("round-trip value = %d, want %d", got.Value(), tt.in.Value())
			}
		})
	}
}

func TestUnmarshalJSONRejectsInvalidTags(t *testing.T) {
	for _, input := range []string{`{}`, `{"ok":1,"err":"failed"}`, `{"other":1}`} {
		var got result.Result[int]
		if err := json.Unmarshal([]byte(input), &got); err == nil {
			t.Errorf("Unmarshal(%s) succeeded, want an error", input)
		}
	}
}
