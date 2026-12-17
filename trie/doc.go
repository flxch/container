// Package trie is proposed as a generic prefix tree for sequences of
// comparable tokens.
//
// The initial API should use a token type K and value type V:
//
//	type Trie[K comparable, V any] struct { ... }
//	func New[K comparable, V any]() *Trie[K, V]
//	func (t *Trie[K, V]) Len() int
//	func (t *Trie[K, V]) Reset()
//	func (t *Trie[K, V]) Clone(clone func(V) V) *Trie[K, V]
//	func (t *Trie[K, V]) Put(key []K, value V) (previous V, replaced bool)
//	func (t *Trie[K, V]) Get(key []K) (value V, ok bool)
//	func (t *Trie[K, V]) Delete(key []K) (previous V, ok bool)
//	func (t *Trie[K, V]) HasPrefix(prefix []K) bool
//	func (t *Trie[K, V]) LongestPrefix(key []K) (value V, length int, ok bool)
//	func (t *Trie[K, V]) All(yield func(key []K, value V) bool)
//	func (t *Trie[K, V]) WalkPrefix(prefix []K, yield func(key []K, value V) bool)
//	func ToMap[K comparable, V any, M comparable](
//	    t *Trie[K, V], encode func([]K) M,
//	) (map[M]V, error)
//	func (t *Trie[K, V]) String() string
//	func (t Trie[K, V]) MarshalJSON() ([]byte, error)
//	func (t *Trie[K, V]) UnmarshalJSON(data []byte) error
//
// Keys are token sequences, not strings: callers can use bytes, runes, or
// application-specific comparable values without a conversion or comparator.
// The empty sequence is a valid key and prefix. Put replaces an existing
// value, and Len counts keys rather than nodes.
//
// Clone should produce an independent trie structure, copying tokens by value
// and cloning each stored value with the supplied function.
//
// ToMap is a package-level conversion because Go methods cannot introduce the
// output key type M. The encoder must map distinct trie keys to distinct
// comparable values; conversion should return an error on collisions. The
// returned map contains the original values without cloning them.
//
// String should provide a concise debug representation, not a stable wire
// format. JSON should encode the trie as an array of entries, each containing
// a token-slice key and a value. Entry order is unspecified because K has no
// required ordering; duplicate keys during decoding follow Put semantics
// (the last entry wins). UnmarshalJSON should leave the receiver unchanged if
// decoding fails. As with other generic JSON methods, K and V must be
// supported by encoding/json when these methods are used.
//
// All visits every key-value pair, and WalkPrefix visits only keys beginning
// with the supplied prefix. Both stop when yield returns false. Since K has no
// ordering constraint, visit order is unspecified. The key slice passed to
// yield is borrowed for the duration of the call; callers must clone it if
// they need to retain it and must not modify it.
//
// For performance, implement a path-compressed radix trie so shared key
// prefixes do not require one heap object per token. Keep values inline in
// terminal nodes and use compact child storage for the common low-fan-out
// case, promoting unusually wide nodes to a map. Copy edge labels when
// splitting or creating edges so the trie does not retain caller-owned key
// slices. Benchmark child-storage thresholds and allocations before fixing
// them; lookups should allocate zero bytes, and inserts should allocate only
// for newly needed nodes, edge labels, or child-storage growth.
//
// Start with the focused lookup, replacement, deletion, cloning, map
// conversion, prefix, empty-key, shared-prefix, iteration, and serialization
// behaviors above. Defer specialized string APIs until benchmarks or use
// cases justify them.
//
// The package is a design proposal; its public API and representation are not
// implemented yet.
package trie
