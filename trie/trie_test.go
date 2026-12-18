package trie_test

import (
	"bytes"
	"encoding/json"
	"reflect"
	"slices"
	"strings"
	"testing"

	"github.com/flxch/container/trie"
)

func TestPutGetDeleteAndKeyOwnership(t *testing.T) {
	got := trie.New[byte, int]()
	key := []byte{1, 2, 3}
	if previous, replaced := got.Put(key, 0); previous != 0 || replaced {
		t.Fatalf("first Put = (%d, %t), want (0, false)", previous, replaced)
	}
	key[0] = 9

	for _, entry := range []struct {
		key   []byte
		value int
	}{
		{[]byte{1, 2}, 12},
		{[]byte{1, 2, 4}, 124},
		{[]byte{1, 9}, 19},
		{nil, 99},
	} {
		if previous, replaced := got.Put(entry.key, entry.value); previous != 0 || replaced {
			t.Fatalf("Put(%v) = (%d, %t), want (0, false)", entry.key, previous, replaced)
		}
	}

	if got.Len() != 5 {
		t.Fatalf("Len = %d, want 5", got.Len())
	}
	if value, ok := got.Get([]byte{1, 2, 3}); !ok || value != 0 {
		t.Fatalf("Get([1 2 3]) = (%d, %t), want (0, true)", value, ok)
	}
	if value, ok := got.Get([]byte{1, 2, 3, 4}); ok {
		t.Fatalf("Get of missing key returned (%d, true)", value)
	}
	if previous, replaced := got.Put([]byte{1, 2, 3}, 33); previous != 0 || !replaced {
		t.Fatalf("replacement Put = (%d, %t), want (0, true)", previous, replaced)
	}

	for _, entry := range []struct {
		key   []byte
		value int
	}{
		{[]byte{1, 2}, 12},
		{[]byte{1, 2, 4}, 124},
		{[]byte{1, 2, 3}, 33},
		{[]byte{1, 9}, 19},
		{nil, 99},
	} {
		value, ok := got.Delete(entry.key)
		if !ok || value != entry.value {
			t.Fatalf("Delete(%v) = (%d, %t), want (%d, true)", entry.key, value, ok, entry.value)
		}
	}
	if _, ok := got.Delete([]byte{1, 2, 3}); ok {
		t.Fatal("Delete of missing key succeeded")
	}
	if got.Len() != 0 {
		t.Fatalf("Len after deletes = %d, want 0", got.Len())
	}
}

func TestPrefixOperationsInsideCompressedEdge(t *testing.T) {
	got := trie.New[byte, string]()
	for _, entry := range []struct {
		key   []byte
		value string
	}{
		{[]byte("foobar"), "foobar"},
		{[]byte("foobaz"), "foobaz"},
		{[]byte("food"), "food"},
		{[]byte("bar"), "bar"},
	} {
		got.Put(entry.key, entry.value)
	}

	for _, test := range []struct {
		prefix []byte
		count  int
	}{
		{[]byte("foo"), 3},
		{[]byte("foob"), 2},
		{[]byte("fooba"), 2},
		{[]byte("foobar"), 1},
		{[]byte("foox"), 0},
		{nil, 4},
	} {
		if count := got.CountPrefix(test.prefix); count != test.count {
			t.Errorf("CountPrefix(%q) = %d, want %d", test.prefix, count, test.count)
		}
		if got.HasPrefix(test.prefix) != (test.count > 0) {
			t.Errorf("HasPrefix(%q) disagrees with CountPrefix", test.prefix)
		}
	}

	if removed := got.DeletePrefix([]byte("fooba")); removed != 2 {
		t.Fatalf("DeletePrefix(fooba) = %d, want 2", removed)
	}
	if got.Len() != 2 || got.HasPrefix([]byte("fooba")) {
		t.Fatalf("after DeletePrefix, Len = %d and HasPrefix(fooba) = %t", got.Len(), got.HasPrefix([]byte("fooba")))
	}
	if removed := got.DeletePrefix(nil); removed != 2 || got.Len() != 0 {
		t.Fatalf("DeletePrefix(empty) = %d, Len = %d; want 2, 0", removed, got.Len())
	}
}

func TestWideChildSetPromotionAndDeletion(t *testing.T) {
	got := trie.New[byte, int]()
	for i := 0; i < 32; i++ {
		got.Put([]byte{byte(i), 1, 2}, i)
	}
	got.Put([]byte{0, 1, 9}, 99)
	for i := 0; i < 32; i++ {
		value, ok := got.Get([]byte{byte(i), 1, 2})
		if !ok || value != i {
			t.Fatalf("Get(%d) = (%d, %t), want (%d, true)", i, value, ok, i)
		}
	}
	if value, ok := got.Get([]byte{0, 1, 9}); !ok || value != 99 {
		t.Fatalf("Get(split key) = (%d, %t), want (99, true)", value, ok)
	}
	for i := 0; i < 32; i += 2 {
		if _, ok := got.Delete([]byte{byte(i), 1, 2}); !ok {
			t.Fatalf("Delete(%d) failed", i)
		}
	}
	if got.Len() != 17 || got.CountPrefix(nil) != 17 {
		t.Fatalf("Len/CountPrefix after deletes = %d/%d, want 17/17", got.Len(), got.CountPrefix(nil))
	}
	if removed := got.DeletePrefix([]byte{31}); removed != 1 {
		t.Fatalf("DeletePrefix([31]) = %d, want 1", removed)
	}
}

func TestLongestPrefix(t *testing.T) {
	got := trie.New[byte, string]()
	got.Put(nil, "empty")
	got.Put([]byte("a"), "a")
	got.Put([]byte("abcd"), "abcd")
	got.Put([]byte("abcdef"), "abcdef")

	for _, test := range []struct {
		key    []byte
		value  string
		length int
		ok     bool
	}{
		{[]byte("abcxyz"), "a", 1, true},
		{[]byte("abcde"), "abcd", 4, true},
		{[]byte("abcdefg"), "abcdef", 6, true},
		{[]byte("z"), "empty", 0, true},
		{nil, "empty", 0, true},
	} {
		value, length, ok := got.LongestPrefix(test.key)
		if value != test.value || length != test.length || ok != test.ok {
			t.Errorf("LongestPrefix(%q) = (%q, %d, %t), want (%q, %d, %t)",
				test.key, value, length, ok, test.value, test.length, test.ok)
		}
	}

	empty := trie.New[byte, string]()
	if _, length, ok := empty.LongestPrefix([]byte("x")); ok || length != 0 {
		t.Fatalf("empty LongestPrefix = (_, %d, %t), want (_, 0, false)", length, ok)
	}
}

func TestWalkAndEarlyTermination(t *testing.T) {
	got := trie.New[byte, int]()
	for i, key := range [][]byte{[]byte("aa"), []byte("ab"), []byte("b"), nil} {
		got.Put(key, i)
	}

	seen := make(map[string]int)
	got.All(func(key []byte, value int) bool {
		seen[string(key)] = value
		return true
	})
	if !reflect.DeepEqual(seen, map[string]int{"aa": 0, "ab": 1, "b": 2, "": 3}) {
		t.Fatalf("All values = %v", seen)
	}

	seen = make(map[string]int)
	got.WalkPrefix([]byte("a"), func(key []byte, value int) bool {
		seen[string(key)] = value
		return true
	})
	if !reflect.DeepEqual(seen, map[string]int{"aa": 0, "ab": 1}) {
		t.Fatalf("WalkPrefix values = %v", seen)
	}

	count := 0
	got.All(func([]byte, int) bool {
		count++
		return false
	})
	if count != 1 {
		t.Fatalf("All early-stop yielded %d entries, want 1", count)
	}
}

func TestCloneResetAndMapConversion(t *testing.T) {
	got := trie.New[byte, []int]()
	got.Put([]byte("one"), []int{1})
	got.Put([]byte("two"), []int{2})

	clone := got.Clone(func(value []int) []int { return slices.Clone(value) })
	cloneValue, _ := clone.Get([]byte("one"))
	cloneValue[0] = 9
	original, _ := got.Get([]byte("one"))
	if original[0] != 1 {
		t.Fatal("Clone retained a shared value")
	}
	clone.Delete([]byte("two"))
	if got.Len() != 2 || clone.Len() != 1 {
		t.Fatalf("clone mutation changed original: original Len=%d, clone Len=%d", got.Len(), clone.Len())
	}

	asMap, err := trie.ToMap(got, func(key []byte) string { return string(key) })
	if err != nil {
		t.Fatalf("ToMap: %v", err)
	}
	if !reflect.DeepEqual(asMap, map[string][]int{"one": {1}, "two": {2}}) {
		t.Fatalf("ToMap = %v", asMap)
	}
	_, err = trie.ToMap(got, func([]byte) string { return "collision" })
	if err == nil {
		t.Fatal("ToMap did not report an encoded-key collision")
	}

	got.Reset()
	if got.Len() != 0 {
		t.Fatalf("Len after Reset = %d, want 0", got.Len())
	}
}

func TestJSONRoundTripAndTransactionalUnmarshal(t *testing.T) {
	got := trie.New[byte, string]()
	got.Put(nil, "empty")
	got.Put([]byte{0, 1, 2}, "binary")
	got.Put([]byte("alpha"), "value")

	data, err := json.Marshal(got)
	if err != nil {
		t.Fatalf("MarshalJSON: %v", err)
	}
	var decoded trie.Trie[byte, string]
	if err := json.Unmarshal(data, &decoded); err != nil {
		t.Fatalf("UnmarshalJSON: %v", err)
	}
	for _, key := range [][]byte{nil, {0, 1, 2}, []byte("alpha")} {
		want, _ := got.Get(key)
		value, ok := decoded.Get(key)
		if !ok || value != want {
			t.Errorf("round trip Get(%v) = (%q, %t), want (%q, true)", key, value, ok, want)
		}
	}

	original, _ := decoded.Get([]byte("alpha"))
	for _, invalid := range [][]byte{
		[]byte(`{"key":"not an array"}`),
		[]byte(`[{"key":[1],"value":3}]`),
		[]byte(`[{"key":null,"value":"empty"}]`),
		[]byte(`null`),
	} {
		if err := json.Unmarshal(invalid, &decoded); err == nil {
			t.Errorf("UnmarshalJSON(%s) succeeded, want error", invalid)
		}
		value, ok := decoded.Get([]byte("alpha"))
		if !ok || value != original {
			t.Fatalf("failed unmarshal changed receiver for input %s", invalid)
		}
	}

	duplicate := []byte(`[{"key":[1],"value":"first"},{"key":[1],"value":"last"}]`)
	if err := json.Unmarshal(duplicate, &decoded); err != nil {
		t.Fatalf("Unmarshal duplicate keys: %v", err)
	}
	if value, ok := decoded.Get([]byte{1}); !ok || value != "last" {
		t.Fatalf("duplicate key result = (%q, %t), want (last, true)", value, ok)
	}
	if !bytes.HasPrefix(data, []byte("[")) {
		t.Fatalf("JSON = %s, want array encoding", data)
	}
	if !bytes.Contains(data, []byte(`"key":[]`)) {
		t.Fatalf("JSON = %s, want empty key encoded as []", data)
	}
}

func TestStringAndEmptyJSON(t *testing.T) {
	got := trie.New[byte, int]()
	if text := got.String(); text != "{}" {
		t.Fatalf("empty String = %q, want {}", text)
	}
	data, err := json.Marshal(got)
	if err != nil || string(data) != "[]" {
		t.Fatalf("empty JSON = %s, %v; want [], nil", data, err)
	}
	got.Put([]byte("x"), 1)
	if text := got.String(); !strings.HasPrefix(text, "{") || !strings.HasSuffix(text, "}") {
		t.Fatalf("String = %q, want brace-delimited output", text)
	}
}
