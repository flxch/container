package triebench

import (
	"fmt"
	"testing"
)

type benchmarkRunner struct {
	name string
	run  func(*testing.B, benchmarkCorpus, int)
}

func runComparisonBenchmarks(b *testing.B, runners []benchmarkRunner) {
	for _, size := range benchmarkSizes {
		corpus := newBenchmarkCorpus(size)
		for _, runner := range runners {
			b.Run(fmt.Sprintf("%s/%d", runner.name, size), func(b *testing.B) {
				runner.run(b, corpus, size)
			})
		}
	}
}

func BenchmarkTrieComparison_Get(b *testing.B) {
	runComparisonBenchmarks(b, []benchmarkRunner{
		{name: "local", run: benchmarkLocalGet},
		{name: "dghubble-rune", run: benchmarkDghubbleRuneGet},
		{name: "dghubble-path", run: benchmarkDghubblePathGet},
		{name: "armon", run: benchmarkArmonGet},
		{name: "hashicorp", run: benchmarkHashicorpGet},
	})
}

func BenchmarkTrieComparison_PutReplace(b *testing.B) {
	runComparisonBenchmarks(b, []benchmarkRunner{
		{name: "local", run: benchmarkLocalPutReplace},
		{name: "dghubble-rune", run: benchmarkDghubbleRunePutReplace},
		{name: "dghubble-path", run: benchmarkDghubblePathPutReplace},
		{name: "armon", run: benchmarkArmonPutReplace},
		{name: "hashicorp", run: benchmarkHashicorpPutReplace},
	})
}

func BenchmarkTrieComparison_PutNew(b *testing.B) {
	runComparisonBenchmarks(b, []benchmarkRunner{
		{name: "local", run: benchmarkLocalPutNew},
		{name: "dghubble-rune", run: benchmarkDghubbleRunePutNew},
		{name: "dghubble-path", run: benchmarkDghubblePathPutNew},
		{name: "armon", run: benchmarkArmonPutNew},
		{name: "hashicorp", run: benchmarkHashicorpPutNew},
	})
}

func BenchmarkTrieComparison_Delete(b *testing.B) {
	runComparisonBenchmarks(b, []benchmarkRunner{
		{name: "local", run: benchmarkLocalDelete},
		{name: "dghubble-rune", run: benchmarkDghubbleRuneDelete},
		{name: "dghubble-path", run: benchmarkDghubblePathDelete},
		{name: "armon", run: benchmarkArmonDelete},
		{name: "hashicorp", run: benchmarkHashicorpDelete},
	})
}
