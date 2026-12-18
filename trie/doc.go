// Package trie implements a generic prefix tree for sequences of comparable
// tokens.
//
// Keys are token sequences rather than strings, so a trie can store byte,
// rune, or application-defined keys. The empty sequence is a valid key.
// Put replaces an existing value, and Len counts keys rather than nodes.
//
// A byte-keyed dictionary can be created and queried as follows:
//
//	import (
//		"fmt"
//		"github.com/flxch/container/trie"
//	)
//
//	words := trie.New[byte, string]()
//	words.Put([]byte("car"), "vehicle")
//	value, ok := words.Get([]byte("car"))
//	fmt.Println(value, ok)
//
// Trie uses path-compressed edges. Each non-root node owns its edge label,
// stores a terminal flag and value, and tracks the number of keys in its
// subtree. Child references start with one inline slot, grow in a compact
// slice, and promote to a map for wide nodes. This avoids one node allocation
// per token while providing efficient lookup and prefix counts.
//
// DeletePrefix removes and returns the number of stored keys beginning with
// its argument; an empty prefix removes all keys. CountPrefix counts matching
// keys, and HasPrefix is equivalent to CountPrefix(prefix) > 0. Prefix
// operations work when the requested prefix ends partway through a compressed
// edge. LongestPrefix reports its match length in tokens.
//
// All and WalkPrefix stop when their callback returns false. Iteration order
// is unspecified. The key slice passed to a callback is borrowed and valid
// only until that callback returns; clone it to retain it. Callbacks must not
// mutate the trie being traversed. Trie is not safe for concurrent use.
//
// Clone duplicates the trie structure and applies its callback to each value.
// ToMap converts keys with a caller-provided comparable-key encoder and
// returns an error if encoded keys collide. Values are not cloned.
//
// String is a debug representation, not a stable format. JSON marshaling
// encodes an array of key-value entries with unspecified order. During
// unmarshaling, duplicate keys use the last entry and failed decoding leaves
// the receiver unchanged. Token and value types must be supported by
// encoding/json to use JSON serialization.
//
// The implementation intentionally does not pool nodes. Lookup operations
// avoid heap allocations; insertions allocate for new nodes and edge labels.
// Benchmarks cover lookup, insertion/replacement, deletion, and prefix counts.
package trie
