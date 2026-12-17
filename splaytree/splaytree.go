package splaytree

import (
    "fmt"
)


// Tree is a self-adjusting binary search tree (splay tree) storing elements of
// type T.  Recently accessed or inserted elements are moved to the root via
// splaying.  No duplicate elements are stored: if less(a, b) is false and
// less(b, a) is false, a and b are treated as equal.
type Tree[T any] struct {
    root *node[T]
    size int
    less func(a, b T) bool
}

type node[T any] struct {
    val    T
    left   *node[T]
    right  *node[T]
    parent *node[T]
}


// New creates an empty splay tree ordered by less.
// It panics if less is nil.
func New[T any](less func(T, T) bool) *Tree[T] {
    if less == nil {
        panic("splaytree.New: less function must not be nil")
    }
    return &Tree[T]{
        less: less,
    }
}

// Len returns the number of elements in the tree.
func (t *Tree[T]) Len() int {
    return t.size
}

// IsEmpty reports whether the tree contains no elements.
func (t *Tree[T]) IsEmpty() bool {
    return t.size == 0
}

// Clear removes all elements from the tree.
func (t *Tree[T]) Clear() {
    t.root = nil
    t.size = 0
}

// Contains searches for val in the tree and splays the closest matching node
// (or last visited node) to the root. It reports whether val was found.
func (t *Tree[T]) Contains(val T) bool {
    _, found := t.findAndSplay(val)
    return found
}

// Lookup searches for an element equal to val, splays it to the root if found,
// and returns the stored element and true. Otherwise it returns the zero value
// and false.
func (t *Tree[T]) Lookup(val T) (T, bool) {
    n, found := t.findAndSplay(val)
    if !found {
        var zero T
        return zero, false
    }
    return n.val, true
}

// Min returns the minimum element in the tree and splays it to the root.
// If the tree is empty, it returns the zero value and false.
func (t *Tree[T]) Min() (T, bool) {
    if t.root == nil {
        var zero T
        return zero, false
    }
    curr := t.root
    for curr.left != nil {
        curr = curr.left
    }
    t.splay(curr)
    return t.root.val, true
}

// Max returns the maximum element in the tree and splays it to the root.
// If the tree is empty, it returns the zero value and false.
func (t *Tree[T]) Max() (T, bool) {
    if t.root == nil {
        var zero T
        return zero, false
    }
    curr := t.root
    for curr.right != nil {
        curr = curr.right
    }
    t.splay(curr)
    return t.root.val, true
}

// Add adds val to the tree and splays the new node to the root.  If an equal
// element already exists, its value is replaced and that node is splayed to the
// root.
func (t *Tree[T]) Add(val T) {
    if t.root == nil {
        t.root = &node[T]{val: val}
        t.size = 1
        return
    }

    curr := t.root
    var parent *node[T]
    for curr != nil {
        parent = curr
        if t.less(val, curr.val) {
            curr = curr.left
        } else if t.less(curr.val, val) {
            curr = curr.right
        } else {
            // Equal element: update value in place and splay to root.
            curr.val = val
            t.splay(curr)
            return
        }
    }

    newNode := &node[T]{val: val, parent: parent}
    if t.less(val, parent.val) {
        parent.left = newNode
    } else {
        parent.right = newNode
    }
    t.size++
    t.splay(newNode)
}

// Remove removes the element equal to val from the tree and reports whether an
// element was removed.
func (t *Tree[T]) Remove(val T) bool {
    n, found := t.findAndSplay(val)
    if !found || n == nil {
        return false
    }

    // After findAndSplay(val), n is guaranteed to be t.root.
    t.size--

    if t.root.left == nil {
        t.root = t.root.right
        if t.root != nil {
            t.root.parent = nil
        }
        return true
    }

    if t.root.right == nil {
        t.root = t.root.left
        if t.root != nil {
            t.root.parent = nil
        }
        return true
    }

    // Both children exist: detach the right subtree, splay the maximum of the
    // left subtree to become the new root, and attach the right subtree there.
    rightSubtree := t.root.right
    rightSubtree.parent = nil

    leftSubtree := t.root.left
    leftSubtree.parent = nil

    t.root = leftSubtree
    maxLeft := leftSubtree
    for maxLeft.right != nil {
        maxLeft = maxLeft.right
    }
    t.splay(maxLeft)

    // Splaying maxLeft guarantees t.root.right is nil.
    t.root.right = rightSubtree
    rightSubtree.parent = t.root
    return true
}

// Slice returns all elements in sorted (in-order) order without modifying the tree.
func (t *Tree[T]) Slice() []T {
    out := make([]T, 0, t.size)
    var walk func(*node[T])
    walk = func(n *node[T]) {
        if n == nil {
            return
        }
        walk(n.left)
        out = append(out, n.val)
        walk(n.right)
    }
    walk(t.root)
    return out
}

// String returns an in-order representation of the tree's elements.
func (t *Tree[T]) String() string {
    return fmt.Sprint(t.Slice())
}

// findAndSplay searches for val and splays the found node, or the last visited
// non-nil node if val is not present.
func (t *Tree[T]) findAndSplay(val T) (*node[T], bool) {
    if t.root == nil {
        return nil, false
    }

    curr := t.root
    var last *node[T]
    for curr != nil {
        last = curr
        if t.less(val, curr.val) {
            curr = curr.left
        } else if t.less(curr.val, val) {
            curr = curr.right
        } else {
            t.splay(curr)
            return curr, true
        }
    }

    if last != nil {
        t.splay(last)
    }
    return nil, false
}

// splay moves node x to the root of the tree using Zig, Zig-Zig, and Zig-Zag rotations.
func (t *Tree[T]) splay(x *node[T]) {
    if x == nil {
        return
    }

    for x.parent != nil {
        p := x.parent
        g := p.parent

        if g == nil {
            // Zig step: x's parent is the root.
            if x == p.left {
                t.rotateRight(p)
            } else {
                t.rotateLeft(p)
            }
        } else if x == p.left && p == g.left {
            // Zig-Zig step (left-left).
            t.rotateRight(g)
            t.rotateRight(p)
        } else if x == p.right && p == g.right {
            // Zig-Zig step (right-right).
            t.rotateLeft(g)
            t.rotateLeft(p)
        } else if x == p.right && p == g.left {
            // Zig-Zag step (left-right).
            t.rotateLeft(p)
            t.rotateRight(g)
        } else {
            // Zig-Zag step (right-left).
            t.rotateRight(p)
            t.rotateLeft(g)
        }
    }
    t.root = x
}

func (t *Tree[T]) rotateLeft(x *node[T]) {
    y := x.right
    if y == nil {
        return
    }

    x.right = y.left
    if y.left != nil {
        y.left.parent = x
    }

    y.parent = x.parent
    if x.parent == nil {
        t.root = y
    } else if x == x.parent.left {
        x.parent.left = y
    } else {
        x.parent.right = y
    }

    y.left = x
    x.parent = y
}

func (t *Tree[T]) rotateRight(x *node[T]) {
    y := x.left
    if y == nil {
        return
    }

    x.left = y.right
    if y.right != nil {
        y.right.parent = x
    }

    y.parent = x.parent
    if x.parent == nil {
        t.root = y
    } else if x == x.parent.left {
        x.parent.left = y
    } else {
        x.parent.right = y
    }

    y.right = x
    x.parent = y
}


