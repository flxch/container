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
//	func (t *Trie[K, V]) DeletePrefix(prefix []K) int
//	func (t *Trie[K, V]) HasPrefix(prefix []K) bool
//	func (t *Trie[K, V]) CountPrefix(prefix []K) int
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
// DeletePrefix removes and returns the number of stored keys beginning with
// prefix. An empty prefix removes all keys. CountPrefix returns the number of
// stored keys beginning with prefix. HasPrefix is equivalent to
// CountPrefix(prefix) > 0. Prefix operations must work when the prefix ends
// partway through a compressed edge. LongestPrefix reports length in tokens
// from key, not bytes.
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
// yield is borrowed and valid only until yield returns; callers must clone it
// if they need to retain it and must not modify it. The trie is not safe for
// concurrent use, and callbacks must not mutate the trie being traversed.
//
// Implementation plan:
//
//   - Use a root node with an empty edge label. Every non-root node stores a
//     non-empty, owned edge label []K, a value plus a terminal flag, and child
//     references. The terminal flag distinguishes a stored zero value from an
//     absent key; Len counts terminal nodes.
//   - Keep paths compressed: each child edge starts with a distinct token.
//     Compare the edge label against the remaining key to find the common
//     prefix. On insertion, split an edge at the first differing token or
//     when a key ends inside it. On deletion, remove empty non-terminal nodes
//     and merge a non-terminal node with its only child.
//   - Store the number of terminal keys in each subtree so Len, CountPrefix,
//     and DeletePrefix can use subtree counts without scanning every matching
//     key. Update counts along the modified path and benchmark the per-node
//     memory cost against the faster prefix operations.
//   - Avoid one allocation per token. Start with one inline child slot per
//     node, use a compact slice for additional low-fan-out children, and
//     promote to map[K]*node when fan-out crosses a benchmark-selected
//     threshold. Demote after deletion only if measurements justify the
//     complexity. Keep map iteration order unspecified.
//   - Copy edge labels on insertion and edge splitting so caller-owned key
//     slices are never retained. Reuse a traversal scratch path for All and
//     WalkPrefix; pass a borrowed view to yield and document that it is valid
//     only until yield returns. Prefix matches that end inside an edge include
//     that edge's entire subtree.
//   - Clear removed values, labels, and child references so deleted data is
//     eligible for collection. Clone duplicates the structure and applies
//     its callback once per terminal value. Reset should clear retained
//     references; retaining reusable capacity is allowed if benchmarks show
//     a benefit.
//   - Decode JSON into a temporary trie and replace the receiver only after
//     successful validation. Detect collisions in ToMap's encoded keys
//     rather than silently dropping values. Use an owned traversal path for
//     serialization, while documenting that JSON entry order is unspecified.
//   - Do not add a sync.Pool initially. Benchmark insert/delete churn and
//     memory retention first; if reuse matters, compare an internal per-trie
//     free list with fresh allocations and clear all references before reuse.
//
// Benchmark child-storage thresholds and allocations. Target zero allocations
// for lookups and avoid per-key allocations during traversal. Add tests for
// empty keys, zero values, edge splits/merges, prefixes ending inside edges,
// deletion of all keys by empty prefix, callback early termination, map-key
// collisions, and failed JSON unmarshalling leaving the receiver unchanged.
//
// Start with the focused lookup, replacement, deletion, cloning, map
// conversion, prefix counting and deletion, empty-key, shared-prefix,
// iteration, and serialization behaviors above. Defer specialized string
// APIs until benchmarks or use cases justify them.
//
// The package is a design proposal; its public API and representation are not
// implemented yet.
package trie
