package trie

import (
	"errors"
	"fmt"
	"strings"
)

// mapChildThreshold is the fan-out at which compact child storage promotes to
// a map.
const mapChildThreshold = 8

// node represents one compressed edge and the key/value subtree below it.
type node[K comparable, V any] struct {
	label []K // Tokens on the incoming edge; empty only for the root.

	value    V    // Value stored here when terminal is true.
	terminal bool // Whether a key ends at this node.
	subtree  int  // Number of terminal nodes in this node's subtree.

	first    *node[K, V]       // First child in compact-storage mode.
	more     []*node[K, V]     // Additional children in compact-storage mode.
	children map[K]*node[K, V] // Children indexed by the first token of each edge.
}

// Trie stores values under sequences of comparable tokens.
//
// Trie is not safe for concurrent use. Keys are copied when inserted.
type Trie[K comparable, V any] struct {
	// root is the sentinel node whose label is always empty.
	root node[K, V]
}

// New returns an empty trie.
func New[K comparable, V any]() *Trie[K, V] {
	return new(Trie[K, V])
}

// Len returns the number of keys stored in t.
func (t *Trie[K, V]) Len() int {
	if t == nil {
		return 0
	}
	return t.root.subtree
}

// Reset removes all keys from t.
func (t *Trie[K, V]) Reset() {
	if t == nil {
		return
	}
	var zero V
	t.root.value = zero
	t.root.terminal = false
	t.root.subtree = 0
	t.root.first = nil
	t.root.more = nil
	t.root.children = nil
}

// Clone returns an independent copy of t and applies clone to every stored
// value. Token values are copied by assignment.
func (t *Trie[K, V]) Clone(clone func(V) V) *Trie[K, V] {
	c := New[K, V]()
	if t != nil {
		c.root = *cloneNode(&t.root, clone)
	}
	return c
}

// cloneNode recursively copies a node and its descendants.
func cloneNode[K comparable, V any](n *node[K, V], clone func(V) V) *node[K, V] {
	c := &node[K, V]{
		label:    append([]K(nil), n.label...),
		terminal: n.terminal,
		subtree:  n.subtree,
	}
	if n.terminal {
		c.value = clone(n.value)
	}
	if n.children != nil {
		c.children = make(map[K]*node[K, V], len(n.children))
		for token, child := range n.children {
			c.children[token] = cloneNode(child, clone)
		}
		return c
	}
	if n.first != nil {
		c.first = cloneNode(n.first, clone)
	}
	if len(n.more) != 0 {
		c.more = make([]*node[K, V], len(n.more))
		for i, child := range n.more {
			c.more[i] = cloneNode(child, clone)
		}
	}
	return c
}

// Put stores value under key, replacing any existing value. It returns the
// previous value and whether a previous value was replaced.
func (t *Trie[K, V]) Put(key []K, value V) (previous V, replaced bool) {
	previous, replaced = put(&t.root, key, value)
	return previous, replaced
}

// put inserts key below n, splitting compressed edges as needed.
func put[K comparable, V any](n *node[K, V], key []K, value V) (V, bool) {
	if len(key) == 0 {
		if n.terminal {
			previous := n.value
			n.value = value
			return previous, true
		}
		n.value = value
		n.terminal = true
		n.subtree++
		var zero V
		return zero, false
	}

	child := n.child(key[0])
	if child == nil {
		n.add(&node[K, V]{
			label:    append([]K(nil), key...),
			value:    value,
			terminal: true,
			subtree:  1,
		})
		n.subtree++
		var zero V
		return zero, false
	}

	common := commonPrefix(child.label, key)
	if common == len(child.label) {
		previous, replaced := put(child, key[common:], value)
		if !replaced {
			n.subtree++
		}
		return previous, replaced
	}

	label := append([]K(nil), child.label...)
	prefix := &node[K, V]{
		label:   label[:common],
		subtree: child.subtree,
	}
	n.replace(child, prefix)
	child.label = label[common:]
	prefix.add(child)

	if common == len(key) {
		prefix.value = value
		prefix.terminal = true
	} else {
		prefix.add(&node[K, V]{
			label:    append([]K(nil), key[common:]...),
			value:    value,
			terminal: true,
			subtree:  1,
		})
	}
	prefix.subtree++
	n.subtree++
	var zero V
	return zero, false
}

// Get returns the value stored under key and whether the key exists.
func (t *Trie[K, V]) Get(key []K) (V, bool) {
	n := &t.root
	for len(key) > 0 {
		child := n.child(key[0])
		if child == nil || len(child.label) > len(key) {
			var zero V
			return zero, false
		}
		for i, token := range child.label {
			if key[i] != token {
				var zero V
				return zero, false
			}
		}
		key = key[len(child.label):]
		n = child
	}
	if n.terminal {
		return n.value, true
	}
	var zero V
	return zero, false
}

// Delete removes key from t and returns its previous value and whether it
// existed.
func (t *Trie[K, V]) Delete(key []K) (V, bool) {
	return deleteKey(&t.root, key)
}

// deleteKey removes an exact key below n and compacts the resulting path.
func deleteKey[K comparable, V any](n *node[K, V], key []K) (V, bool) {
	if len(key) == 0 {
		if !n.terminal {
			var zero V
			return zero, false
		}
		value := n.value
		var zero V
		n.value = zero
		n.terminal = false
		n.subtree--
		return value, true
	}

	child := n.child(key[0])
	if child == nil || len(child.label) > len(key) {
		var zero V
		return zero, false
	}
	for i, token := range child.label {
		if key[i] != token {
			var zero V
			return zero, false
		}
	}

	value, ok := deleteKey(child, key[len(child.label):])
	if !ok {
		return value, false
	}
	n.subtree--
	n.compact(child)
	return value, true
}

// DeletePrefix removes all keys beginning with prefix and returns their count.
// An empty prefix removes every key.
func (t *Trie[K, V]) DeletePrefix(prefix []K) int {
	if len(prefix) == 0 {
		removed := t.root.subtree
		t.Reset()
		return removed
	}
	return deletePrefix(&t.root, prefix)
}

// deletePrefix removes the subtree matching prefix below n.
func deletePrefix[K comparable, V any](n *node[K, V], prefix []K) int {
	child := n.child(prefix[0])
	if child == nil {
		return 0
	}
	common := commonPrefix(child.label, prefix)
	if common < len(prefix) && common < len(child.label) {
		return 0
	}
	if common == len(prefix) {
		removed := child.subtree
		n.remove(child)
		n.subtree -= removed
		return removed
	}

	removed := deletePrefix(child, prefix[common:])
	if removed != 0 {
		n.subtree -= removed
		n.compact(child)
	}
	return removed
}

// HasPrefix reports whether t contains any key beginning with prefix.
func (t *Trie[K, V]) HasPrefix(prefix []K) bool {
	return t.CountPrefix(prefix) != 0
}

// CountPrefix returns the number of keys beginning with prefix.
func (t *Trie[K, V]) CountPrefix(prefix []K) int {
	n := &t.root
	for len(prefix) > 0 {
		child := n.child(prefix[0])
		if child == nil {
			return 0
		}
		common := commonPrefix(child.label, prefix)
		if common == len(prefix) {
			return child.subtree
		}
		if common != len(child.label) {
			return 0
		}
		prefix = prefix[common:]
		n = child
	}
	return n.subtree
}

// LongestPrefix returns the value stored under the longest key that is a
// prefix of key. length is measured in tokens.
func (t *Trie[K, V]) LongestPrefix(key []K) (value V, length int, ok bool) {
	n := &t.root
	if n.terminal {
		value, ok = n.value, true
	}
	matched := 0
	for len(key) > 0 {
		child := n.child(key[0])
		if child == nil {
			break
		}
		common := commonPrefix(child.label, key)
		if common != len(child.label) {
			break
		}
		matched += common
		key = key[common:]
		n = child
		if n.terminal {
			value, length, ok = n.value, matched, true
		}
	}
	return value, length, ok
}

// All calls yield for each key-value pair in t. Iteration order is
// unspecified. Iteration stops when yield returns false. The key slice is
// borrowed and valid only until yield returns. All panics if yield is nil.
func (t *Trie[K, V]) All(yield func(key []K, value V) bool) {
	if yield == nil {
		panic("trie: nil iteration callback")
	}
	if t == nil {
		return
	}
	walk(&t.root, nil, yield)
}

// WalkPrefix calls yield for each key-value pair whose key begins with
// prefix. Iteration order is unspecified and stops when yield returns false.
// The key slice is borrowed and valid only until yield returns. WalkPrefix
// panics if yield is nil.
func (t *Trie[K, V]) WalkPrefix(prefix []K, yield func(key []K, value V) bool) {
	if yield == nil {
		panic("trie: nil iteration callback")
	}
	if t == nil {
		return
	}
	n := &t.root
	var path []K
	remaining := prefix
	for len(remaining) > 0 {
		child := n.child(remaining[0])
		if child == nil {
			return
		}
		common := commonPrefix(child.label, remaining)
		if common < len(remaining) && common < len(child.label) {
			return
		}
		path = append(path, child.label...)
		n = child
		if common == len(remaining) {
			break
		}
		remaining = remaining[common:]
	}
	walk(n, path, yield)
}

// walk yields terminal nodes depth-first, reusing path storage between visits.
func walk[K comparable, V any](n *node[K, V], path []K, yield func([]K, V) bool) bool {
	if n.terminal && !yield(path, n.value) {
		return false
	}
	if n.children != nil {
		for _, child := range n.children {
			next := append(path, child.label...)
			if !walk(child, next, yield) {
				return false
			}
		}
		return true
	}
	if n.first != nil {
		next := append(path, n.first.label...)
		if !walk(n.first, next, yield) {
			return false
		}
	}
	for _, child := range n.more {
		next := append(path, child.label...)
		if !walk(child, next, yield) {
			return false
		}
	}
	return true
}

// ToMap converts t to a map using encode to produce a comparable map key for
// each trie key. It returns an error if two trie keys encode to the same map
// key. The values are copied without cloning. ToMap panics if encode is nil.
func ToMap[K comparable, V any, M comparable](t *Trie[K, V], encode func([]K) M) (map[M]V, error) {
	if encode == nil {
		panic("trie: nil map-key encoder")
	}
	result := make(map[M]V, t.Len())
	var collision error
	t.All(func(key []K, value V) bool {
		encoded := encode(key)
		if _, exists := result[encoded]; exists {
			collision = errors.New("trie: key encoder produced a collision")
			return false
		}
		result[encoded] = value
		return true
	})
	return result, collision
}

// String returns a concise, unordered debug representation of t.
func (t *Trie[K, V]) String() string {
	if t == nil {
		return "<nil>"
	}
	var builder strings.Builder
	builder.WriteByte('{')
	first := true
	t.All(func(key []K, value V) bool {
		if !first {
			builder.WriteString(", ")
		}
		first = false
		fmt.Fprintf(&builder, "%v: %v", key, value)
		return true
	})
	builder.WriteByte('}')
	return builder.String()
}

// commonPrefix returns the number of leading tokens shared by a and b.
func commonPrefix[K comparable](a, b []K) int {
	n := min(len(a), len(b))
	for i := 0; i < n; i++ {
		if a[i] != b[i] {
			return i
		}
	}
	return n
}

// child finds the edge whose first token matches token.
func (n *node[K, V]) child(token K) *node[K, V] {
	if n.children != nil {
		return n.children[token]
	}
	if n.first != nil && n.first.label[0] == token {
		return n.first
	}
	for _, child := range n.more {
		if child.label[0] == token {
			return child
		}
	}
	return nil
}

// childCount returns the number of outgoing edges.
func (n *node[K, V]) childCount() int {
	if n.children != nil {
		return len(n.children)
	}
	if n.first == nil {
		return 0
	}
	return 1 + len(n.more)
}

// add appends a child and promotes storage when fan-out becomes wide.
func (n *node[K, V]) add(child *node[K, V]) {
	if n.children != nil {
		n.children[child.label[0]] = child
		return
	}
	if n.childCount() >= mapChildThreshold {
		n.children = make(map[K]*node[K, V], n.childCount()+1)
		if n.first != nil {
			n.children[n.first.label[0]] = n.first
			for _, old := range n.more {
				n.children[old.label[0]] = old
			}
		}
		n.first = nil
		n.more = nil
		n.children[child.label[0]] = child
		return
	}
	if n.first == nil {
		n.first = child
	} else {
		n.more = append(n.more, child)
	}
}

// replace swaps an existing child while preserving its lookup token.
func (n *node[K, V]) replace(old, replacement *node[K, V]) {
	if n.children != nil {
		n.children[old.label[0]] = replacement
		return
	}
	if n.first == old {
		n.first = replacement
		return
	}
	for i, child := range n.more {
		if child == old {
			n.more[i] = replacement
			return
		}
	}
	panic("trie: replacing a non-child node")
}

// remove detaches a child and clears any compact-slice slot it occupied.
func (n *node[K, V]) remove(child *node[K, V]) {
	if n.children != nil {
		delete(n.children, child.label[0])
		return
	}
	if n.first == child {
		if len(n.more) == 0 {
			n.first = nil
			return
		}
		n.first = n.more[0]
		copy(n.more, n.more[1:])
		n.more[len(n.more)-1] = nil
		n.more = n.more[:len(n.more)-1]
		return
	}
	for i, candidate := range n.more {
		if candidate == child {
			copy(n.more[i:], n.more[i+1:])
			n.more[len(n.more)-1] = nil
			n.more = n.more[:len(n.more)-1]
			return
		}
	}
	panic("trie: removing a non-child node")
}

// compact removes empty children and merges non-terminal single-child nodes.
func (n *node[K, V]) compact(child *node[K, V]) {
	switch {
	case child.subtree == 0:
		n.remove(child)
	case !child.terminal && child.childCount() == 1:
		grandchild := child.onlyChild()
		grandchild.label = append(child.label, grandchild.label...)
		n.replace(child, grandchild)
	}
}

// onlyChild returns the sole child of n.
func (n *node[K, V]) onlyChild() *node[K, V] {
	if n.children != nil {
		for _, child := range n.children {
			return child
		}
	}
	if n.first != nil {
		return n.first
	}
	return nil
}
