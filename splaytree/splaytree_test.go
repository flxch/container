package splaytree_test

import (
	"cmp"
	"math/rand"
	"slices"
	"testing"

	"github.com/flxch/container/splaytree"
)

func TestNewPanicsWithNilComparator(t *testing.T) {
	defer func() {
		if recover() == nil {
			t.Fatal("New should panic when less is nil")
		}
	}()
	splaytree.New[int](nil)
}

func TestEmptyTree(t *testing.T) {
	tree := splaytree.New(cmp.Less[int])

	if !tree.IsEmpty() {
		t.Fatal("new tree should be empty")
	}
	if tree.Len() != 0 {
		t.Fatalf("Len() = %d, want 0", tree.Len())
	}
	if tree.Contains(1) {
		t.Fatal("empty tree should not contain a value")
	}
	if got, ok := tree.Lookup(1); ok || got != 0 {
		t.Fatalf("Lookup() = (%d, %t), want (0, false)", got, ok)
	}
	if got, ok := tree.Min(); ok || got != 0 {
		t.Fatalf("Min() = (%d, %t), want (0, false)", got, ok)
	}
	if got, ok := tree.Max(); ok || got != 0 {
		t.Fatalf("Max() = (%d, %t), want (0, false)", got, ok)
	}
	if got := tree.Slice(); len(got) != 0 {
		t.Fatalf("Slice() = %v, want []", got)
	}
}

func TestAddLookupAndDuplicateReplacement(t *testing.T) {
	type item struct {
		key   int
		value string
	}

	tree := splaytree.New(func(a, b item) bool {
		return cmp.Less(a.key, b.key)
	})
	tree.Add(item{key: 2, value: "old"})
	tree.Add(item{key: 1, value: "one"})
	tree.Add(item{key: 2, value: "new"})

	if tree.Len() != 2 {
		t.Fatalf("Len() = %d, want 2", tree.Len())
	}
	if got, ok := tree.Lookup(item{key: 2}); !ok {
		t.Fatal("Lookup should find the duplicate key")
	} else if got.value != "new" {
		t.Fatalf("Lookup().value = %q, want %q", got.value, "new")
	}
	if tree.Contains(item{key: 3}) {
		t.Fatal("Contains should return false for a missing key")
	}
}

func TestSortedOperations(t *testing.T) {
	tree := splaytree.New(cmp.Less[int])
	for _, value := range []int{40, 10, 30, 20, 50} {
		tree.Add(value)
	}

	want := []int{10, 20, 30, 40, 50}
	if got := tree.Slice(); !slices.Equal(got, want) {
		t.Fatalf("Slice() = %v, want %v", got, want)
	}

	if got, ok := tree.Min(); !ok || got != 10 {
		t.Fatalf("Min() = (%d, %t), want (10, true)", got, ok)
	}
	if got, ok := tree.Max(); !ok || got != 50 {
		t.Fatalf("Max() = (%d, %t), want (50, true)", got, ok)
	}
	if !tree.Contains(30) {
		t.Fatal("Contains should find 30")
	}
	if got, ok := tree.Lookup(30); !ok || got != 30 {
		t.Fatalf("Lookup() = (%d, %t), want (30, true)", got, ok)
	}
	if got, ok := tree.Lookup(35); ok || got != 0 {
		t.Fatalf("Lookup(35) = (%d, %t), want (0, false)", got, ok)
	}
}

func TestRemoveCases(t *testing.T) {
	t.Run("leaf", func(t *testing.T) {
		tree := splaytree.New(cmp.Less[int])
		tree.Add(10)
		tree.Add(5)
		if !tree.Remove(5) {
			t.Fatal("Remove should remove a leaf")
		}
		if tree.Len() != 1 || tree.Contains(5) {
			t.Fatalf("tree after removal = %v, Len = %d", tree.Slice(), tree.Len())
		}
	})

	t.Run("one child", func(t *testing.T) {
		tree := splaytree.New(cmp.Less[int])
		tree.Add(10)
		tree.Add(5)
		tree.Add(7)
		if !tree.Remove(5) {
			t.Fatal("Remove should remove a node with one child")
		}
		if got := tree.Slice(); !slices.Equal(got, []int{7, 10}) {
			t.Fatalf("Slice() = %v, want [7 10]", got)
		}
	})

	t.Run("two children", func(t *testing.T) {
		tree := splaytree.New(cmp.Less[int])
		for _, value := range []int{20, 10, 30, 5, 15, 25, 35} {
			tree.Add(value)
		}
		if !tree.Remove(20) {
			t.Fatal("Remove should remove a node with two children")
		}
		want := []int{5, 10, 15, 25, 30, 35}
		if got := tree.Slice(); !slices.Equal(got, want) {
			t.Fatalf("Slice() = %v, want %v", got, want)
		}
	})

	t.Run("missing", func(t *testing.T) {
		tree := splaytree.New(cmp.Less[int])
		tree.Add(10)
		if tree.Remove(9) {
			t.Fatal("Remove should report false for a missing value")
		}
		if got := tree.Slice(); !slices.Equal(got, []int{10}) {
			t.Fatalf("Slice() = %v, want [10]", got)
		}
	})

	t.Run("empty", func(t *testing.T) {
		tree := splaytree.New(cmp.Less[int])
		if tree.Remove(10) {
			t.Fatal("Remove should report false for an empty tree")
		}
	})
}

func TestClearStringAndIterators(t *testing.T) {
	tree := splaytree.New(cmp.Less[int])
	for _, value := range []int{3, 1, 2} {
		tree.Add(value)
	}

	if got := tree.String(); got != "[1 2 3]" {
		t.Fatalf("String() = %q, want %q", got, "[1 2 3]")
	}

	var ascending []int
	for value := range tree.Ascend() {
		ascending = append(ascending, value)
	}
	if want := []int{1, 2, 3}; !slices.Equal(ascending, want) {
		t.Fatalf("Ascend() = %v, want %v", ascending, want)
	}

	var descending []int
	for value := range tree.Descend() {
		descending = append(descending, value)
	}
	if want := []int{3, 2, 1}; !slices.Equal(descending, want) {
		t.Fatalf("Descend() = %v, want %v", descending, want)
	}

	count := 0
	for range tree.Ascend() {
		count++
		break
	}
	if count != 1 {
		t.Fatalf("Ascend early stop visited %d values, want 1", count)
	}

	tree.Clear()
	if !tree.IsEmpty() || tree.Len() != 0 {
		t.Fatalf("tree after Clear = Len %d, empty %t", tree.Len(), tree.IsEmpty())
	}
}

func TestRandomAddRemove(t *testing.T) {
	const size = 1000

	random := rand.New(rand.NewSource(42))
	tree := splaytree.New(cmp.Less[int])
	permutation := random.Perm(size)
	for _, value := range permutation {
		tree.Add(value)
	}
	if tree.Len() != size {
		t.Fatalf("Len() = %d, want %d", tree.Len(), size)
	}

	for _, value := range permutation {
		if !tree.Remove(value) {
			t.Fatalf("Remove(%d) should succeed", value)
		}
	}
	if !tree.IsEmpty() {
		t.Fatalf("tree should be empty after removing all values, Len = %d", tree.Len())
	}
}
