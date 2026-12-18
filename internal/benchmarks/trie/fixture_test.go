package triebench

import "fmt"

var benchmarkSizes = []int{100, 1000, 10000}

type benchmarkCorpus struct {
	strings     []string
	bytes       [][]byte
	newStrings  []string
	newBytes    [][]byte
	prefixBytes []byte
}

func newBenchmarkCorpus(size int) benchmarkCorpus {
	corpus := benchmarkCorpus{
		strings:     make([]string, size),
		bytes:       make([][]byte, size),
		newStrings:  make([]string, size),
		newBytes:    make([][]byte, size),
		prefixBytes: []byte("dictionary/common-prefix/"),
	}
	for i := 0; i < size; i++ {
		corpus.strings[i] = fmt.Sprintf("dictionary/common-prefix/%08d", i)
		corpus.bytes[i] = []byte(corpus.strings[i])
		corpus.newStrings[i] = fmt.Sprintf("dictionary/common-prefix/new/%08d", i)
		corpus.newBytes[i] = []byte(corpus.newStrings[i])
	}
	return corpus
}

var (
	benchmarkValue   any
	benchmarkSuccess bool
)
