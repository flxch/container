package triebench

import (
	"testing"

	localtrie "github.com/flxch/container/trie"
)

func newLocalTrie(corpus benchmarkCorpus) *localtrie.Trie[byte, int] {
	tree := localtrie.New[byte, int]()
	for i, key := range corpus.bytes {
		tree.Put(key, i+1)
	}
	return tree
}

func benchmarkLocalGet(b *testing.B, corpus benchmarkCorpus, size int) {
	tree := newLocalTrie(corpus)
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

func benchmarkLocalPutReplace(b *testing.B, corpus benchmarkCorpus, size int) {
	tree := newLocalTrie(corpus)
	b.ReportAllocs()
	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		_, benchmarkSuccess = tree.Put(corpus.bytes[i%size], i+size+1)
	}
	b.StopTimer()
	if !benchmarkSuccess {
		b.Fatal("replace failed for an existing key")
	}
}

func benchmarkLocalPutNew(b *testing.B, corpus benchmarkCorpus, size int) {
	tree := newLocalTrie(corpus)
	b.ReportAllocs()
	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		key := i % size
		_, benchmarkSuccess = tree.Put(corpus.newBytes[key], i+1)
		b.StopTimer()
		tree.Delete(corpus.newBytes[key])
		b.StartTimer()
	}
	b.StopTimer()
	if benchmarkSuccess {
		b.Fatal("insert unexpectedly replaced an existing key")
	}
}

func benchmarkLocalDelete(b *testing.B, corpus benchmarkCorpus, size int) {
	tree := newLocalTrie(corpus)
	b.ReportAllocs()
	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		key := corpus.bytes[i%size]
		_, benchmarkSuccess = tree.Delete(key)
		b.StopTimer()
		tree.Put(key, i+1)
		b.StartTimer()
	}
	b.StopTimer()
	if !benchmarkSuccess {
		b.Fatal("delete failed for an existing key")
	}
}
