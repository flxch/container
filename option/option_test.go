package option_test

import (
	"encoding/json"
	"fmt"
	"github.com/flxch/container/option"
	"testing"
)

// Examples.

func ExampleOption() {
	u := option.Some("foo")
	v := option.Some(1)
	w := option.None[int]()

	fmt.Printf("%s, %s, %s\n", u, v, w)

	// Return values from functions.
	kvstore := map[string]int{"foo": 0, "moo": 1}

	// Unfortunately, the assignment `u := Wrap[int](kvstore["bar"])` is ill
	// typed.  The return value of the lookup kvpairs["bar"] is an int and not
	// and int and a bool.  (Maybe this will change in later Go versions and
	// both types are possible.)

	// With the auxiliary function lookup below, the return type is the pair of
	// an int and a bool that can wrapped into an Option.  (Similarly, a type
	// cast like `u := Wrap(v.(int))` is ill typed since v.(int) is not a pair
	// of an int and a bool.)
	lookup := func(s string) (int, bool) { n, ok := kvstore[s]; return n, ok }
	// Go does not allow type parameters here.  A generic lookup function could
	// be defined as follows:
	// func lookup[K comparable, V any](m map[K]V, k K) (V, bool) {
	//     v, ok := m[k]
	//     return v, ok
	// }

	// Wrap return value.
	x := option.Wrap(lookup("bar"))
	y := option.Wrap(lookup("foo"))

	fmt.Printf("bar -> %s\n", x)
	fmt.Printf("foo -> %s\n", y)

	// Output:
	// Some(foo), Some(1), None
	// bar -> None
	// foo -> Some(0)
}

// Tests.

func TestOption_String(t *testing.T) {
	if u := option.Some(1); u.String() != "Some(1)" {
		t.Errorf("expected Some(1), not %s", u)
	}
	if u := option.Some("foo"); u.String() != "Some(foo)" {
		t.Errorf("expected Some(foo), not %s", u)
	}
	if u := option.None[string](); u.String() != "None" {
		t.Errorf("expected None, not %s", u)
	}
}

func TestOption_Some(t *testing.T) {
	u := option.Some(1)

	if !u.IsSome() {
		t.Errorf("expected some value")
	} else if u.IsNone() {
		t.Errorf("did not expect no value")
	}

	if u.Value() != 1 {
		t.Errorf("expected the value 1, not %d", u.Value())
	}

	if val, ok := u.Unwrap(); !ok || val != 1 {
		t.Errorf("expected the valid value 1, not %d, %t", val, ok)
	}
}

func TestOption_None(t *testing.T) {
	u := option.None[int]()

	if !u.IsNone() {
		t.Errorf("expected no value")
	} else if u.IsSome() {
		t.Errorf("did not expect some valued")
	}

	if _, ok := u.Unwrap(); ok {
		t.Errorf("did not expect a valid value")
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

func TestOption_Zero(t *testing.T) {
	u := option.Zero[int]()

	var n int
	if u.IsNone() {
		t.Errorf("expected some value, not none")
	} else if !u.IsSome() {
		t.Errorf("expected some value")
	} else if u.Value() != n {
		t.Errorf("expected the zero value, not %d", u.Value())
	}
}

func TestOption_Lift(t *testing.T) {
	div := option.LiftOp(func(n, m int) int { return n / m })

	if d := div(option.Some(8), option.Some(2)); !option.Equal(d, option.Some(4)) {
		t.Errorf("expected some value (4), not %s", d)
	}

	if d := div(option.Some(8), option.None[int]()); !d.IsNone() {
		t.Errorf("expected none, not %s", d)
	} else if option.Equal(d, option.None[int]()) {
		t.Errorf("none should not be equal to none")
	}
}

func TestOption_MarshalJSON(t *testing.T) {
	tests := []struct {
		name   string
		option option.Option[int]
		want   string
	}{
		{name: "some", option: option.Some(42), want: "42"},
		{name: "none", option: option.None[int](), want: "null"},
		{name: "zero", option: option.Zero[int](), want: "0"},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got, err := json.Marshal(tt.option)
			if err != nil {
				t.Fatalf("Marshal failed: %v", err)
			}
			if string(got) != tt.want {
				t.Errorf("expected %s, got %s", tt.want, got)
			}
		})
	}
}

func TestOption_UnmarshalJSON(t *testing.T) {
	t.Run("some", func(t *testing.T) {
		var got option.Option[int]
		if err := json.Unmarshal([]byte("42"), &got); err != nil {
			t.Fatalf("Unmarshal failed: %v", err)
		}
		if got.IsNone() {
			t.Fatal("expected some value")
		}
		if value, ok := got.Unwrap(); !ok || value != 42 {
			t.Errorf("expected 42, got %d, %t", value, ok)
		}
	})

	t.Run("null", func(t *testing.T) {
		got := option.Some(42)
		if err := json.Unmarshal([]byte(" null "), &got); err != nil {
			t.Fatalf("Unmarshal failed: %v", err)
		}
		if got.IsSome() {
			t.Fatal("expected no value")
		}
	})

	t.Run("invalid json", func(t *testing.T) {
		got := option.Some(42)
		if err := json.Unmarshal([]byte("{"), &got); err == nil {
			t.Fatal("expected invalid JSON error")
		}
		if got.Value() != 42 {
			t.Errorf("expected receiver to remain unchanged, got %v", got)
		}
	})
}

func TestOption_JSONRoundTrip(t *testing.T) {
	tests := []option.Option[string]{
		option.Some("hello"),
		option.None[string](),
		option.Zero[string](),
	}

	for _, tt := range tests {
		data, err := json.Marshal(tt)
		if err != nil {
			t.Fatalf("Marshal failed: %v", err)
		}

		var got option.Option[string]
		if err := json.Unmarshal(data, &got); err != nil {
			t.Fatalf("Unmarshal failed: %v", err)
		}

		if got.IsSome() != tt.IsSome() {
			t.Errorf("presence mismatch: got %v, want %v", got, tt)
		}
		if got.IsSome() && got.Value() != tt.Value() {
			t.Errorf("value mismatch: got %q, want %q", got.Value(), tt.Value())
		}
	}
}
