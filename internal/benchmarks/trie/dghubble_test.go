package triebench

import (
	"testing"

	dghubble "github.com/dghubble/trie"
)

func newDghubbleRuneTrie(corpus benchmarkCorpus) *dghubble.RuneTrie {
	tree := dghubble.NewRuneTrie()
	for i, key := range corpus.strings {
		tree.Put(key, i+1)
	}
	return tree
}

func newDghubblePathTrie(corpus benchmarkCorpus) *dghubble.PathTrie {
	tree := dghubble.NewPathTrie()
	for i, key := range corpus.strings {
		tree.Put(key, i+1)
	}
	return tree
}

func benchmarkDghubbleRuneGet(b *testing.B, corpus benchmarkCorpus, size int) {
	tree := newDghubbleRuneTrie(corpus)
	b.ReportAllocs()
	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		benchmarkValue = tree.Get(corpus.strings[i%size])
		benchmarkSuccess = benchmarkValue != nil
	}
	b.StopTimer()
	if !benchmarkSuccess || benchmarkValue != (b.N-1)%size+1 {
		b.Fatal("lookup failed for an existing key")
	}
}

func benchmarkDghubblePathGet(b *testing.B, corpus benchmarkCorpus, size int) {
	tree := newDghubblePathTrie(corpus)
	b.ReportAllocs()
	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		benchmarkValue = tree.Get(corpus.strings[i%size])
		benchmarkSuccess = benchmarkValue != nil
	}
	b.StopTimer()
	if !benchmarkSuccess || benchmarkValue != (b.N-1)%size+1 {
		b.Fatal("lookup failed for an existing key")
	}
}

func benchmarkDghubbleRunePutReplace(b *testing.B, corpus benchmarkCorpus, size int) {
	tree := newDghubbleRuneTrie(corpus)
	b.ReportAllocs()
	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		benchmarkSuccess = !tree.Put(corpus.strings[i%size], i+size+1)
	}
	b.StopTimer()
	if !benchmarkSuccess {
		b.Fatal("replace failed for an existing key")
	}
}

func benchmarkDghubblePathPutReplace(b *testing.B, corpus benchmarkCorpus, size int) {
	tree := newDghubblePathTrie(corpus)
	b.ReportAllocs()
	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		benchmarkSuccess = !tree.Put(corpus.strings[i%size], i+size+1)
	}
	b.StopTimer()
	if !benchmarkSuccess {
		b.Fatal("replace failed for an existing key")
	}
}

func benchmarkDghubbleRunePutNew(b *testing.B, corpus benchmarkCorpus, size int) {
	tree := newDghubbleRuneTrie(corpus)
	b.ReportAllocs()
	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		key := corpus.newStrings[i%size]
		benchmarkSuccess = tree.Put(key, i+1)
		b.StopTimer()
		tree.Delete(key)
		b.StartTimer()
	}
	b.StopTimer()
	if !benchmarkSuccess {
		b.Fatal("insert failed for a new key")
	}
}

func benchmarkDghubblePathPutNew(b *testing.B, corpus benchmarkCorpus, size int) {
	tree := newDghubblePathTrie(corpus)
	b.ReportAllocs()
	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		key := corpus.newStrings[i%size]
		benchmarkSuccess = tree.Put(key, i+1)
		b.StopTimer()
		tree.Delete(key)
		b.StartTimer()
	}
	b.StopTimer()
	if !benchmarkSuccess {
		b.Fatal("insert failed for a new key")
	}
}

func benchmarkDghubbleRuneDelete(b *testing.B, corpus benchmarkCorpus, size int) {
	tree := newDghubbleRuneTrie(corpus)
	b.ReportAllocs()
	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		key := corpus.strings[i%size]
		benchmarkSuccess = tree.Delete(key)
		b.StopTimer()
		tree.Put(key, i+1)
		b.StartTimer()
	}
	b.StopTimer()
	if !benchmarkSuccess {
		b.Fatal("delete failed for an existing key")
	}
}

func benchmarkDghubblePathDelete(b *testing.B, corpus benchmarkCorpus, size int) {
	tree := newDghubblePathTrie(corpus)
	b.ReportAllocs()
	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		key := corpus.strings[i%size]
		benchmarkSuccess = tree.Delete(key)
		b.StopTimer()
		tree.Put(key, i+1)
		b.StartTimer()
	}
	b.StopTimer()
	if !benchmarkSuccess {
		b.Fatal("delete failed for an existing key")
	}
}
