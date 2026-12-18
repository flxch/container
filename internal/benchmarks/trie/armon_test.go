package triebench

import (
	"testing"

	armon "github.com/armon/go-radix"
)

func newArmonTrie(corpus benchmarkCorpus) *armon.Tree {
	tree := armon.New()
	for i, key := range corpus.strings {
		tree.Insert(key, i+1)
	}
	return tree
}

func benchmarkArmonGet(b *testing.B, corpus benchmarkCorpus, size int) {
	tree := newArmonTrie(corpus)
	b.ReportAllocs()
	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		benchmarkValue, benchmarkSuccess = tree.Get(corpus.strings[i%size])
	}
	b.StopTimer()
	if !benchmarkSuccess || benchmarkValue != (b.N-1)%size+1 {
		b.Fatal("lookup failed for an existing key")
	}
}

func benchmarkArmonPutReplace(b *testing.B, corpus benchmarkCorpus, size int) {
	tree := newArmonTrie(corpus)
	b.ReportAllocs()
	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		_, benchmarkSuccess = tree.Insert(corpus.strings[i%size], i+size+1)
	}
	b.StopTimer()
	if !benchmarkSuccess {
		b.Fatal("replace failed for an existing key")
	}
}

func benchmarkArmonPutNew(b *testing.B, corpus benchmarkCorpus, size int) {
	tree := newArmonTrie(corpus)
	b.ReportAllocs()
	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		key := corpus.newStrings[i%size]
		_, updated := tree.Insert(key, i+1)
		benchmarkSuccess = !updated
		b.StopTimer()
		tree.Delete(key)
		b.StartTimer()
	}
	b.StopTimer()
	if !benchmarkSuccess {
		b.Fatal("insert failed for a new key")
	}
}

func benchmarkArmonDelete(b *testing.B, corpus benchmarkCorpus, size int) {
	tree := newArmonTrie(corpus)
	b.ReportAllocs()
	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		key := corpus.strings[i%size]
		_, benchmarkSuccess = tree.Delete(key)
		b.StopTimer()
		tree.Insert(key, i+1)
		b.StartTimer()
	}
	b.StopTimer()
	if !benchmarkSuccess {
		b.Fatal("delete failed for an existing key")
	}
}
