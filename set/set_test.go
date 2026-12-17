package set_test

import (
	"encoding/json"
	"slices"
	"testing"

	"github.com/flxch/container/set"
)

func TestSetAddLookupRemoveReset(t *testing.T) {
	S := set.New[string]()
	if S.Len() != 0 {
		t.Fatalf("new set has length %d, want 0", S.Len())
	}

	S.Add("foo")
	S.Add("foo")
	S.Add("bar")
	if S.Len() != 2 {
		t.Errorf("set length = %d, want 2", S.Len())
	}
	if !S.Lookup("foo") {
		t.Error("foo is missing")
	}
	if S.Lookup("baz") {
		t.Error("baz should be missing")
	}

	S.Remove("foo")
	S.Remove("baz")
	if S.Lookup("foo") {
		t.Error("foo should have been removed")
	}

	S.Reset()
	if S.Len() != 0 {
		t.Errorf("reset set has length %d, want 0", S.Len())
	}
}

func TestSetClone(t *testing.T) {
	S := set.New[int]()
	S.Add(1)
	S.Add(2)
	R := S.Clone()

	R.Remove(1)
	if S.Lookup(1) == false {
		t.Error("clone removal modified the original set")
	}
	if R.Lookup(2) == false {
		t.Error("clone did not retain the original elements")
	}
}

func TestSetUnion(t *testing.T) {
	S := set.New[string]()
	S.Add("foo")
	S.Add("bar")
	T := set.New[string]()
	T.Add("bar")
	T.Add("baz")

	R := set.Union(S, T)
	if R.Len() != 3 {
		t.Fatalf("union length = %d, want 3", R.Len())
	}
	for _, e := range []string{"foo", "bar", "baz"} {
		if !R.Lookup(e) {
			t.Errorf("union is missing %q", e)
		}
	}

	S.Union(T)
	if !S.Equal(R) {
		t.Errorf("in-place union = %v, want %v", S, R)
	}
}

func TestSetIntersection(t *testing.T) {
	S := set.New[string]()
	S.Add("foo")
	S.Add("bar")
	S.Add("only-s")
	T := set.New[string]()
	T.Add("bar")
	T.Add("baz")
	T.Add("only-t")

	R := set.Intersection(S, T)
	if R.Len() != 1 || !R.Lookup("bar") {
		t.Errorf("intersection = %v, want {bar}", R)
	}

	S.Intersection(T)
	if !S.Equal(R) {
		t.Errorf("in-place intersection = %v, want %v", S, R)
	}
}

func TestSetDifference(t *testing.T) {
	S := set.New[string]()
	S.Add("foo")
	S.Add("bar")
	T := set.New[string]()
	T.Add("bar")
	T.Add("baz")

	R := set.Difference(S, T)
	if R.Len() != 1 || !R.Lookup("foo") {
		t.Errorf("difference = %v, want {foo}", R)
	}

	S.Difference(T)
	if !S.Equal(R) {
		t.Errorf("in-place difference = %v, want %v", S, R)
	}
}

func TestSetEqualSubsetSuperset(t *testing.T) {
	S := set.New[int]()
	S.Add(1)
	S.Add(2)
	T := set.New[int]()
	T.Add(1)
	T.Add(2)
	U := set.New[int]()
	U.Add(1)

	if !S.Equal(T) {
		t.Error("equal sets should compare equal")
	}
	if set.Equal(S, T) == false {
		t.Error("functional Equal should return true")
	}
	if !U.Subset(S) {
		t.Error("U should be a subset of S")
	}
	if S.Subset(U) {
		t.Error("S should not be a subset of U")
	}
	if !S.Superset(U) {
		t.Error("S should be a superset of U")
	}
}

func TestSetElements(t *testing.T) {
	S := set.New[int]()
	S.Add(1)
	S.Add(2)
	S.Add(3)

	actual := make([]int, 0, S.Len())
	for e := range S.Elements {
		actual = append(actual, e)
	}
	slices.Sort(actual)
	if !slices.Equal(actual, []int{1, 2, 3}) {
		t.Errorf("elements = %v, want [1 2 3]", actual)
	}

	seen := 0
	for range S.Elements {
		seen++
		break
	}
	if seen != 1 {
		t.Errorf("iterator break count = %d, want 1", seen)
	}
}

func TestSetJSON(t *testing.T) {
	S := set.New[string]()
	S.Add("foo")
	S.Add("bar")

	data, err := json.Marshal(S)
	if err != nil {
		t.Fatalf("Marshal: %v", err)
	}

	R := set.New[string]()
	if err := json.Unmarshal(data, &R); err != nil {
		t.Fatalf("Unmarshal: %v", err)
	}
	if !S.Equal(R) {
		t.Errorf("JSON round trip = %v, want %v", R, S)
	}

	if err := json.Unmarshal([]byte(`{"not":"a set"}`), &R); err == nil {
		t.Error("unmarshalling an object should fail")
	}
}
