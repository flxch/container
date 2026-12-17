package set

// `Elements` is an iterator for iterating through the elements of the set
// `S`. There is no guarantee on the iteration order.
func (S Set[A]) Elements(yield func(A) bool) {
	for e := range S {
		if !yield(e) {
			return
		}
	}
}
