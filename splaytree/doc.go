// Package splaytree implements a generic self-adjusting binary search tree.
//
// A Tree is created with New and stores at most one element for each equivalence
// class of its comparison function. The comparison function must return true
// when its first argument is ordered before its second. Add replaces the stored
// value for an equivalent element, while Lookup retrieves the stored value.
//
// Search, insert, remove, minimum, and maximum operations splay recently
// accessed nodes toward the root. Ascend and Descend provide in-order iterators
// over the elements. Operations have amortized logarithmic time, and worst-case
// time can be linear for a single operation.
package splaytree
