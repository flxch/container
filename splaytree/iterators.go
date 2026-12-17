package splaytree

import (
    "iter"
)


// Ascend returns an iterator over the tree's elements in ascending order according
// to the tree's less function.
func (t *Tree[T]) Ascend() iter.Seq[T] {
    return func(yield func(T) bool) {
        if t == nil || t.root == nil {
            return
        }
        var walk func(*node[T]) bool
        walk = func(n *node[T]) bool {
            if n == nil {
                return true
            }
            return walk(n.left) && yield(n.val) && walk(n.right)
        }
        walk(t.root)
    }
}

// Descend returns an iterator over the tree's elements in descending order
// (reverse of the tree's less function).
func (t *Tree[T]) Descend() iter.Seq[T] {
    return func(yield func(T) bool) {
        if t == nil || t.root == nil {
            return
        }
        var walk func(*node[T]) bool
        walk = func(n *node[T]) bool {
            if n == nil {
                return true
            }
            return walk(n.right) && yield(n.val) && walk(n.left)
        }
        walk(t.root)
    }
}
