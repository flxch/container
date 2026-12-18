package triebench

import (
	"testing"

	iradix "github.com/hashicorp/go-immutable-radix"
)

func newHashicorpTrie(corpus benchmarkCorpus) *iradix.Tree {
	tree := iradix.New()
	for i, key := range corpus.bytes {
		tree, _, _ = tree.Insert(key, i+1)
	}
	return tree
}

func benchmarkHashicorpGet(b *testing.B, corpus benchmarkCorpus, size int) {
	tree := newHashicorpTrie(corpus)
	b.ReportAllocs()
	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		benchmarkValue, benchmarkSuccess = tree.Get(corpus.bytes[i%size])
	}
	b.StopTimer()
	if !benchmarkSuccess || benchmarkValue != (b.N-1)%size+1 {
		b.Fatal("lookup failed for an existing key")
	}
}

func benchmarkHashicorpPutReplace(b *testing.B, corpus benchmarkCorpus, size int) {
	tree := newHashicorpTrie(corpus)
	b.ReportAllocs()
	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		tree, _, benchmarkSuccess = tree.Insert(corpus.bytes[i%size], i+size+1)
	}
	b.StopTimer()
	if !benchmarkSuccess {
		b.Fatal("replace failed for an existing key")
	}
}

func benchmarkHashicorpPutNew(b *testing.B, corpus benchmarkCorpus, size int) {
	tree := newHashicorpTrie(corpus)
	b.ReportAllocs()
	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		key := corpus.newBytes[i%size]
		var updated bool
		tree, _, updated = tree.Insert(key, i+1)
		benchmarkSuccess = !updated
		b.StopTimer()
		tree, _, _ = tree.Delete(key)
		b.StartTimer()
	}
	b.StopTimer()
	if !benchmarkSuccess {
		b.Fatal("insert failed for a new key")
	}
}

func benchmarkHashicorpDelete(b *testing.B, corpus benchmarkCorpus, size int) {
	tree := newHashicorpTrie(corpus)
	b.ReportAllocs()
	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		key := corpus.bytes[i%size]
		tree, _, benchmarkSuccess = tree.Delete(key)
		b.StopTimer()
		tree, _, _ = tree.Insert(key, i+1)
		b.StartTimer()
	}
	b.StopTimer()
	if !benchmarkSuccess {
		b.Fatal("delete failed for an existing key")
	}
}
