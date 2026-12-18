package splaytree_test

import (
	"cmp"
	"fmt"
	"testing"

	"github.com/flxch/container/internal/benchdata"
	"github.com/flxch/container/splaytree"
)

var benchmarkSizes = []int{100, 1000, 10000}

var benchmarkTree *splaytree.Tree[int]
var benchmarkValue int
var benchmarkFound bool

func benchmarkRandomTree(size int) *splaytree.Tree[int] {
	tree := splaytree.New(cmp.Less[int])
	for _, value := range benchdata.Permutation(size, "ordered.keys") {
		tree.Add(value)
	}
	return tree
}

func BenchmarkTree_Add(b *testing.B) {
	for _, size := range benchmarkSizes {
		b.Run(fmt.Sprintf("%d", size), func(b *testing.B) {
			benchmarkTree = benchmarkRandomTree(size)
			b.ReportAllocs()
			b.ResetTimer()

			for i := 0; i < b.N; i++ {
				value := size + i
				benchmarkTree.Add(value)
				b.StopTimer()
				benchmarkTree.Remove(value)
				b.StartTimer()
			}
		})
	}
}

func BenchmarkTree_Lookup(b *testing.B) {
	for _, size := range benchmarkSizes {
		b.Run(fmt.Sprintf("%d", size), func(b *testing.B) {
			benchmarkTree = benchmarkRandomTree(size)
			values := benchdata.Permutation(size, "ordered.lookup-values")
			b.ReportAllocs()
			b.ResetTimer()

			for i := 0; i < b.N; i++ {
				benchmarkValue, benchmarkFound = benchmarkTree.Lookup(values[i%size])
			}
		})
	}
}

func BenchmarkTree_Remove(b *testing.B) {
	for _, size := range benchmarkSizes {
		b.Run(fmt.Sprintf("%d", size), func(b *testing.B) {
			b.ReportAllocs()

			for i := 0; i < b.N; i++ {
				b.StopTimer()
				tree := benchmarkRandomTree(size)
				value := i % size
				b.StartTimer()
				tree.Remove(value)
			}
		})
	}
}

func BenchmarkTree_Ascend(b *testing.B) {
	for _, size := range benchmarkSizes {
		b.Run(fmt.Sprintf("%d", size), func(b *testing.B) {
			benchmarkTree = benchmarkRandomTree(size)
			b.ReportAllocs()
			b.ResetTimer()

			for i := 0; i < b.N; i++ {
				count := 0
				for range benchmarkTree.Ascend() {
					count++
				}
				benchmarkValue = count
			}
		})
	}
}

func BenchmarkTree_Descend(b *testing.B) {
	for _, size := range benchmarkSizes {
		b.Run(fmt.Sprintf("%d", size), func(b *testing.B) {
			benchmarkTree = benchmarkRandomTree(size)
			b.ReportAllocs()
			b.ResetTimer()

			for i := 0; i < b.N; i++ {
				count := 0
				for range benchmarkTree.Descend() {
					count++
				}
				benchmarkValue = count
			}
		})
	}
}
