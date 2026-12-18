package trie_test

import (
	"fmt"
	"testing"

	"github.com/flxch/container/trie"
)

var (
	benchmarkValue byte
	benchmarkOK    bool
)

func benchmarkData(size int) (*trie.Trie[byte, byte], [][]byte) {
	got := trie.New[byte, byte]()
	keys := make([][]byte, size)
	for i := range keys {
		keys[i] = []byte(fmt.Sprintf("dictionary/common-prefix/%08d", i))
		got.Put(keys[i], byte(i))
	}
	return got, keys
}

func BenchmarkTrie_Get(b *testing.B) {
	for _, size := range []int{100, 1000, 10000} {
		b.Run(fmt.Sprint(size), func(b *testing.B) {
			got, keys := benchmarkData(size)
			b.ReportAllocs()
			b.ResetTimer()
			for i := 0; i < b.N; i++ {
				benchmarkValue, benchmarkOK = got.Get(keys[i%size])
			}
		})
	}
}

func BenchmarkTrie_PutReplace(b *testing.B) {
	for _, size := range []int{100, 1000, 10000} {
		b.Run(fmt.Sprint(size), func(b *testing.B) {
			got, keys := benchmarkData(size)
			b.ReportAllocs()
			b.ResetTimer()
			for i := 0; i < b.N; i++ {
				benchmarkValue, benchmarkOK = got.Put(keys[i%size], byte(i))
			}
		})
	}
}

func BenchmarkTrie_PutNew(b *testing.B) {
	for _, size := range []int{100, 1000, 10000} {
		b.Run(fmt.Sprint(size), func(b *testing.B) {
			got, _ := benchmarkData(size)
			keys := make([][8]byte, size)
			for i := range keys {
				keys[i][0] = 0xff
				for j := 1; j < len(keys[i]); j++ {
					keys[i][j] = byte(uint64(i) >> (8 * (len(keys[i]) - 1 - j)))
				}
			}
			b.ReportAllocs()
			b.ResetTimer()
			for i := 0; i < b.N; i++ {
				if i != 0 && i%size == 0 {
					b.StopTimer()
					for _, key := range keys {
						got.Delete(key[:])
					}
					b.StartTimer()
				}
				got.Put(keys[i%size][:], byte(i))
			}
		})
	}
}

func BenchmarkTrie_Delete(b *testing.B) {
	for _, size := range []int{100, 1000, 10000} {
		b.Run(fmt.Sprint(size), func(b *testing.B) {
			got, keys := benchmarkData(size)
			b.ReportAllocs()
			b.ResetTimer()
			for i := 0; i < b.N; i++ {
				if i != 0 && i%size == 0 {
					b.StopTimer()
					got, keys = benchmarkData(size)
					b.StartTimer()
				}
				benchmarkValue, benchmarkOK = got.Delete(keys[i%size])
			}
		})
	}
}

func BenchmarkTrie_CountPrefix(b *testing.B) {
	for _, size := range []int{100, 1000, 10000} {
		b.Run(fmt.Sprint(size), func(b *testing.B) {
			got, _ := benchmarkData(size)
			prefix := []byte("dictionary/common-prefix/")
			b.ReportAllocs()
			b.ResetTimer()
			for i := 0; i < b.N; i++ {
				benchmarkValue = byte(got.CountPrefix(prefix))
			}
		})
	}
}
