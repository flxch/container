package container_test

import (
	"fmt"
	"github.com/flxch/container/internal/benchdata"
	"github.com/mikenye/gotrees/rbtree"
	"testing"
)

// Benchmarks for some functions of the rbtree package for comparing them with the
// corresponding functions of the tree package.

// Random tree with n elements.
func rbtreeRandom(n int) *rbtree.Tree[int, struct{}] {
	t := rbtree.New[int, struct{}](func(a, b int) bool { return a < b })
	for _, value := range benchdata.Permutation(n, "ordered.keys") {
		t.Insert(value, struct{}{})
	}
	return t
}

var rbtreeTree *rbtree.Tree[int, struct{}]
var rbtreeBenchmarkFound bool

func BenchmarkRbtree_Lookup(b *testing.B) {
	for _, size := range sizes {
		b.Run(fmt.Sprintf("%d", size), func(b *testing.B) {
			rbtreeTree = rbtreeRandom(size)
			values := benchdata.Permutation(size, "ordered.lookup-values")
			b.ReportAllocs()
			b.ResetTimer()
			for i := 0; i < b.N; i++ {
				_, rbtreeBenchmarkFound = rbtreeTree.Search(values[i%size])
			}
			if !rbtreeBenchmarkFound {
				b.Fatal("lookup failed for an existing key")
			}
		})
	}
}

func BenchmarkRbtree_Add(b *testing.B) {
	for _, size := range sizes {
		b.Run(fmt.Sprintf("%d", size), func(b *testing.B) {
			b.StopTimer()
			b.ReportAllocs()
			// Generate a random tree containing `size` values.
			rbtreeTree = rbtreeRandom(size)
			rng := benchdata.NewRand("ordered.add", size)
			for i := 0; i < b.N; i++ {
				var value int
				// Find a value that is not in the tree.
				for {
					value = rng.Int()
					if _, ok := rbtreeTree.Search(value); !ok {
						break
					}
				}
				b.StartTimer()
				rbtreeTree.Insert(value, struct{}{})
				b.StopTimer()
				// Remove the value again, since we want to benchmark the
				// insertion of a value into a tree of a fixed size.
				node, ok := rbtreeTree.Search(value)
				if !ok || node == nil {
					panic("wrong tree element")
				}
				rbtreeTree.Delete(node)
			}
		})
	}
}

func BenchmarkRbtree_Remove(b *testing.B) {
	for _, size := range sizes {
		b.Run(fmt.Sprintf("%d", size), func(b *testing.B) {
			b.StopTimer()
			b.ReportAllocs()
			// Generate a random tree containing `size` values.
			rbtreeTree = rbtreeRandom(size)
			rng := benchdata.NewRand("ordered.remove", size)
			for i := 0; i < b.N; i++ {
				// Insert the value first, since we want to benchmark the
				// deletion of an existing value.
				var value int
				for {
					value = rng.Int()
					if _, ok := rbtreeTree.Search(value); !ok {
						rbtreeTree.Insert(value, struct{}{})
						break
					}
				}
				b.StartTimer()
				if node, ok := rbtreeTree.Search(value); ok && node != nil {
					rbtreeTree.Delete(node)
				} else {
					panic("wrong tree element")
				}
				b.StopTimer()
			}
		})
	}
}
