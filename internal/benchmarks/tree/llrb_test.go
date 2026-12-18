package treebench

import (
	"fmt"
	"github.com/flxch/container/internal/benchdata"
	"github.com/petar/GoLLRB/llrb"
	"testing"
)

var sizes = []int{100, 1000, 10000}

// Benchmarks for some functions of the llrb package for comparing them with the
// corresponding functions of the tree package.

// Elements of the llrb trees.
type llrbElem struct {
	key int
}

// Comparison operator for the elements by implementing the interface llrb.Item.
func (e llrbElem) Less(item llrb.Item) bool {
	f, ok := item.(llrbElem)
	if !ok {
		panic("no tree element")
	}
	return e.key < f.key
}

// Random tree with n elements.
func llrbRandom(n int) *llrb.LLRB {
	t := llrb.New()
	for _, value := range benchdata.Permutation(n, "ordered.keys") {
		t.InsertNoReplace(llrbElem{value})
	}
	return t
}

var llrbTree *llrb.LLRB
var llrbBenchmarkItem llrb.Item

func BenchmarkLlrb_Lookup(b *testing.B) {
	for _, size := range sizes {
		b.Run(fmt.Sprintf("%d", size), func(b *testing.B) {
			llrbTree = llrbRandom(size)
			values := benchdata.Permutation(size, "ordered.lookup-values")
			b.ReportAllocs()
			b.ResetTimer()
			for i := 0; i < b.N; i++ {
				llrbBenchmarkItem = llrbTree.Get(llrbElem{values[i%size]})
			}
			if item, ok := llrbBenchmarkItem.(llrbElem); !ok || item.key != values[(b.N-1)%size] {
				b.Fatal("lookup failed for an existing key")
			}
		})
	}
}

func BenchmarkLlrb_Add(b *testing.B) {
	for _, size := range sizes {
		b.Run(fmt.Sprintf("%d", size), func(b *testing.B) {
			b.StopTimer()
			b.ReportAllocs()
			// Generate a random tree containing `size` values.
			llrbTree = llrbRandom(size)
			rng := benchdata.NewRand("ordered.add", size)
			for i := 0; i < b.N; i++ {
				var value int
				// Find a value that is not in the tree.
				for {
					value = rng.Int()
					if !llrbTree.Has(llrbElem{value}) {
						break
					}
				}
				b.StartTimer()
				llrbTree.InsertNoReplace(llrbElem{value})
				b.StopTimer()
				// Remove the value again, since we want to benchmark the
				// insertion of a value into a tree of a fixed size.
				llrbTree.Delete(llrbElem{value})
			}
		})
	}
}

func BenchmarkLlrb_Remove(b *testing.B) {
	for _, size := range sizes {
		b.Run(fmt.Sprintf("%d", size), func(b *testing.B) {
			b.StopTimer()
			b.ReportAllocs()
			// Generate a random tree containing `size` values.
			llrbTree = llrbRandom(size)
			rng := benchdata.NewRand("ordered.remove", size)
			for i := 0; i < b.N; i++ {
				// Insert the value first, since we want to benchmark the
				// deletion of an existing value.
				var value int
				for {
					value = rng.Int()
					if !llrbTree.Has(llrbElem{value}) {
						llrbTree.InsertNoReplace(llrbElem{value})
						break
					}
				}
				b.StartTimer()
				llrbTree.Delete(llrbElem{value})
				b.StopTimer()
			}
		})
	}
}
