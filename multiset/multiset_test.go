package multiset_test

import (
	"fmt"
	"github.com/flxch/container/multiset"
	"testing"
)

func valid[A comparable](S *multiset.Multiset[A]) error {
	n := 0
	s := 0
	for e, m := range S.Elements {
		n++
		if m <= 0 {
			return fmt.Errorf("element %v with invalid multiplicity: %d", e, m)
		}
		s += m
	}
	if s != S.Card() {
		return fmt.Errorf("wrong cardinality %d != %d", s, S.Card())
	}
	if n != S.Len() {
		return fmt.Errorf("wrong support %d != %d", n, S.Len())
	}
	return nil
}

func TestString(t *testing.T) {
	S := multiset.New[string]()

	S.Add("foo", 1)
	S.Add("foo", 1)
	S.Add("bar", 1)
	S.Add("baz", 1)

	t.Logf("%s", S)

	if err := valid(S); err != nil {
		t.Errorf("invalid multiset: %v", err)
	}
}

func TestAddRemove(t *testing.T) {
	S := multiset.New[string]()

	S.Add("foo", 2)
	S.Add("bar", 1)
	S.Add("baz", 1)
	if err := valid(S); err != nil {
		t.Errorf("invalid multiset: %v", err)
	}
	if m := S.Lookup("foo"); m != 2 {
		t.Errorf("expected that foo's multiplicity is 2, not %d", m)
	}
	if m := S.Lookup("goo"); m != 0 {
		t.Errorf("expected that goo's multiplicity is 0, not %d", m)
	}
	if m := S.Lookup("bar"); m != 1 {
		t.Errorf("expected that bar's multiplicity is 1, not %d", m)
	}

	S.Remove("foo", 1)
	S.Remove("baz", 1)
	if err := valid(S); err != nil {
		t.Errorf("invalid multiset: %v", err)
	}
	if m := S.Lookup("foo"); m != 1 {
		t.Errorf("expected that foo's multiplicity is 1, not %d", m)
	}
	if m := S.Lookup("baz"); m != 0 {
		t.Errorf("expected that baz's multiplicity is 0, not %d", m)
	}
	if m := S.Lookup("bar"); m != 1 {
		t.Errorf("expected that bar's multiplicity is 1, not %d", m)
	}

	S.Reset()
	if err := valid(S); err != nil {
		t.Errorf("invalid multiset: %v", err)
	}
	if m := S.Lookup("foo"); m != 0 {
		t.Errorf("expected that foo's multiplicity is 0, not %d", m)
	}
	if S.Card() != 0 || S.String() != "{}" {
		t.Errorf("exptected the empty multiset")
	}
}

func TestUnion(t *testing.T) {
	S := multiset.New[string]()
	S.Add("foo", 2)
	S.Add("bar", 1)
	S.Add("baz", 1)
	T := multiset.New[string]()
	T.Add("foo", 1)
	T.Add("bar", 2)
	T.Add("goo", 1)

	S.Union(T)

	if err := valid(S); err != nil {
		t.Errorf("invalid multiset: %v", err)
	}
	if m := S.Lookup("foo"); m != 2 {
		t.Errorf("expected that foo's multiplicity is 2, not %d", m)
	}
	if m := S.Lookup("goo"); m != 1 {
		t.Errorf("expected that goo's multiplicity is 1, not %d", m)
	}
	if m := S.Lookup("bar"); m != 2 {
		t.Errorf("expected that bar's multiplicity is 2, not %d", m)
	}
}

func TestIntersection(t *testing.T) {
	S := multiset.New[string]()
	S.Add("foo", 2)
	S.Add("bar", 1)
	S.Add("baz", 1)
	T := multiset.New[string]()
	T.Add("foo", 1)
	T.Add("bar", 2)
	T.Add("goo", 3)

	S.Intersection(T)

	if err := valid(S); err != nil {
		t.Errorf("invalid multiset: %v", err)
	}
	if m := S.Lookup("foo"); m != 1 {
		t.Errorf("expected that foo's multiplicity is 1, not %d", m)
	}
	if m := S.Lookup("bar"); m != 1 {
		t.Errorf("expected that bar's multiplicity is 1, not %d", m)
	}
	if m := S.Lookup("goo"); m != 0 {
		t.Errorf("expected that gos'ss multiplicity is 0, not %d", m)
	}
	if m := S.Lookup("baz"); m != 0 {
		t.Errorf("expected that baz's multiplicity is 0, not %d", m)
	}
}

func TestIterate(t *testing.T) {
	S := multiset.New[string]()
	S.Add("foo", 2)
	S.Add("bar", 1)
	S.Add("baz", 1)

	c := 0
	for _, n := range S.Elements {
		c += n
	}

	if c != S.Card() {
		t.Errorf("expected cardinality %d, not %d", c, S.Len())
	}
}

func TestSum(t *testing.T) {
	S := multiset.New[string]()
	S.Add("foo", 2)
	T := multiset.New[string]()
	T.Add("foo", 1)
	T.Add("bar", 1)

	R := multiset.Sum(S, T)

	if err := valid(R); err != nil {
		t.Fatalf("invalid sum: %v", err)
	}
	if got := R.Card(); got != 4 {
		t.Errorf("expected sum cardinality 4, got %d", got)
	}
	if got := R.Lookup("foo"); got != 3 {
		t.Errorf("expected foo multiplicity 3, got %d", got)
	}
	if got := R.Lookup("bar"); got != 1 {
		t.Errorf("expected bar multiplicity 1, got %d", got)
	}

	S.Sum(T)
	if S.Card() != R.Card() || !S.Equal(R) {
		t.Errorf("method and function sum differ: method=(%d, %v), function=(%d, %v)", S.Card(), S, R.Card(), R)
	}
}

func TestIntersectionCardinality(t *testing.T) {
	S := multiset.New[string]()
	S.Add("a", 2)
	S.Add("b", 3)
	S.Add("c", 1)
	T := multiset.New[string]()
	T.Add("a", 1)
	T.Add("b", 1)

	R := multiset.Intersection(S, T)

	if err := valid(R); err != nil {
		t.Fatalf("invalid intersection: %v", err)
	}
	if got := R.Card(); got != 2 {
		t.Errorf("expected intersection cardinality 2, got %d", got)
	}
	if got := R.Lookup("a"); got != 1 {
		t.Errorf("expected a multiplicity 1, got %d", got)
	}
	if got := R.Lookup("b"); got != 1 {
		t.Errorf("expected b multiplicity 1, got %d", got)
	}
	if got := R.Lookup("c"); got != 0 {
		t.Errorf("expected c to be absent, got multiplicity %d", got)
	}

	S.Intersection(T)
	if S.Card() != R.Card() || !S.Equal(R) {
		t.Errorf("method and function intersection differ")
	}
}

func TestDifferenceRemovesZeroMultiplicity(t *testing.T) {
	S := multiset.New[string]()
	S.Add("a", 2)
	S.Add("b", 1)
	T := multiset.New[string]()
	T.Add("a", 2)
	T.Add("b", 2)
	T.Add("c", 1)

	R := multiset.Difference(S, T)

	if err := valid(R); err != nil {
		t.Fatalf("invalid difference: %v", err)
	}
	if got := R.Card(); got != 0 {
		t.Errorf("expected difference cardinality 0, got %d", got)
	}
	if got := R.Len(); got != 0 {
		t.Errorf("expected empty support, got %d", got)
	}
	if got := R.Lookup("a"); got != 0 {
		t.Errorf("expected a to be absent, got multiplicity %d", got)
	}
}

func TestSubsetAndSuperset(t *testing.T) {
	S := multiset.New[string]()
	S.Add("a", 2)
	T := multiset.New[string]()
	T.Add("a", 3)
	T.Add("b", 1)

	if !S.Subset(T) {
		t.Error("expected a:2 to be a subset of a:3,b:1")
	}
	if !T.Superset(S) {
		t.Error("expected a:3,b:1 to be a superset of a:2")
	}
	if S.Superset(T) {
		t.Error("a:2 must not be a superset of a:3,b:1")
	}

	U := multiset.New[string]()
	U.Add("a", 1)
	U.Add("c", 1)
	if U.Subset(T) {
		t.Error("a:1,c:1 must not be a subset of a:3,b:1")
	}
}

func TestAddOverflow(t *testing.T) {
	S := multiset.New[int]()
	S.Add(1, int(^uint(0)>>1))
	defer func() {
		if r := recover(); r == nil {
			t.Error("expected overflow panic from Add")
		}
	}()
	S.Add(1, 1)
}

func TestSumOverflow(t *testing.T) {
	S := multiset.New[int]()
	S.Add(1, int(^uint(0)>>1))
	T := multiset.New[int]()
	T.Add(1, 1)

	defer func() {
		if r := recover(); r == nil {
			t.Error("expected overflow panic from Sum")
		}
	}()
	S.Sum(T)
}
