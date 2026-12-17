package tree

import (
	"cmp"
	"testing"
)

func TestIsLlrbTreeReportsRedRoot(t *testing.T) {
	tr := &Tree[int]{compare: cmp.Compare[int], root: &node[int]{data: 1}}
	if err := tr.IsLlrbTree(); err == nil {
		t.Fatal("expected red root to violate the tree invariant")
	}
}

func TestIsLlrbTreeAllowsDuplicates(t *testing.T) {
	tr := New[int](cmp.Compare[int])
	tr.Add(1)
	tr.Add(1)

	if err := tr.IsLlrbTree(); err != nil {
		t.Fatalf("duplicates allowed by Add should not violate red-black invariants: %v", err)
	}
}

func TestIsLlrbTreeReportsRedRightChild(t *testing.T) {
	tr := &Tree[int]{
		compare: cmp.Compare[int],
		root: &node[int]{
			data:  1,
			black: true,
			right: &node[int]{data: 2},
		},
	}

	if err := tr.IsLlrbTree(); err == nil {
		t.Fatal("expected red right child to violate the left-leaning invariant")
	}
}
