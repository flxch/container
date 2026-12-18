package trie_test

import (
	"bytes"
	"testing"

	"github.com/flxch/container/trie"
)

func FuzzTrieOperations(f *testing.F) {
	for _, seed := range [][]byte{
		nil,
		{0, 0, 1, 1, 2, 2},
		[]byte("shared-prefix keys and deletes"),
		{255, 0, 1, 255, 0, 2, 1, 0},
	} {
		f.Add(seed)
	}

	f.Fuzz(func(t *testing.T, data []byte) {
		got := trie.New[byte, byte]()
		want := make(map[string]byte)
		for i := 0; i+1 < len(data); i += 2 {
			keyLen := int(data[i]>>3) % 5
			key := make([]byte, keyLen)
			for j := range key {
				key[j] = data[(i+j+1)%len(data)]
			}
			prefixLen := 0
			if len(key) > 0 {
				prefixLen = int(data[i]>>1) % (len(key) + 1)
			}
			prefix := key[:prefixLen]
			mapKey := string(key)

			switch data[i] % 5 {
			case 0:
				value := data[i+1]
				previous, replaced := got.Put(key, value)
				old, existed := want[mapKey]
				if replaced != existed || replaced && previous != old {
					t.Fatalf("Put(%v) = (%d, %t), model = (%d, %t)", key, previous, replaced, old, existed)
				}
				want[mapKey] = value
			case 1:
				value, ok := got.Get(key)
				old, existed := want[mapKey]
				if value != old || ok != existed {
					t.Fatalf("Get(%v) = (%d, %t), model = (%d, %t)", key, value, ok, old, existed)
				}
			case 2:
				value, ok := got.Delete(key)
				old, existed := want[mapKey]
				if value != old || ok != existed {
					t.Fatalf("Delete(%v) = (%d, %t), model = (%d, %t)", key, value, ok, old, existed)
				}
				delete(want, mapKey)
			case 3:
				removed := got.DeletePrefix(prefix)
				var expected int
				for candidate := range want {
					if bytes.HasPrefix([]byte(candidate), prefix) {
						delete(want, candidate)
						expected++
					}
				}
				if removed != expected {
					t.Fatalf("DeletePrefix(%v) = %d, model = %d", prefix, removed, expected)
				}
			case 4:
				var count int
				for candidate := range want {
					if bytes.HasPrefix([]byte(candidate), prefix) {
						count++
					}
				}
				if got.CountPrefix(prefix) != count || got.HasPrefix(prefix) != (count != 0) {
					t.Fatalf("prefix %v: CountPrefix = %d, HasPrefix = %t, model count = %d",
						prefix, got.CountPrefix(prefix), got.HasPrefix(prefix), count)
				}
			}

			if got.Len() != len(want) {
				t.Fatalf("Len = %d, model size = %d", got.Len(), len(want))
			}
			for candidate, expected := range want {
				value, ok := got.Get([]byte(candidate))
				if !ok || value != expected {
					t.Fatalf("Get(%v) = (%d, %t), want (%d, true)", []byte(candidate), value, ok, expected)
				}
			}

			query := append(append([]byte(nil), key...), data[i+1])
			var wantValue byte
			var wantLength int
			var wantFound bool
			for candidate, value := range want {
				candidateKey := []byte(candidate)
				if len(candidateKey) <= len(query) &&
					bytes.Equal(candidateKey, query[:len(candidateKey)]) &&
					(!wantFound || len(candidateKey) > wantLength) {
					wantValue, wantLength, wantFound = value, len(candidateKey), true
				}
			}
			value, length, found := got.LongestPrefix(query)
			if value != wantValue || length != wantLength || found != wantFound {
				t.Fatalf("LongestPrefix(%v) = (%d, %d, %t), model = (%d, %d, %t)",
					query, value, length, found, wantValue, wantLength, wantFound)
			}
		}
	})
}
