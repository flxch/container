package trie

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
