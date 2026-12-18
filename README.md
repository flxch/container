# container

Go packages for various container data types.  Most data types in the
packages here use generics.  They are complementing the container
packages in Go's standard library.

Note that the packages are under development and thus not stable.
Feedback, suggestions for improvements, and contributions are always
welcome.

## Benchmarks

Run all benchmarks with `run_benchmarks.sh`. It runs packages sequentially with
`go test -p 1 ./...`, including cross-library comparisons under
`internal/benchmarks/<type>/`, and saves raw output and machine/toolchain
metadata in an ignored `benchmark-results/<label>-<timestamp>/` directory.
Repeated samples are supported:

```sh
COUNT=10 BENCHTIME=2s CPU=1 BENCH_SEED=1 ./run_benchmarks.sh workstation
```

Use the same Go version, settings, and benchmark corpus on each computer. Copy
the resulting run directories between machines, install `benchstat`, then
compare them:

```sh
go install golang.org/x/perf/cmd/benchstat@latest
./compare_benchmarks.sh benchmark-results/baseline-run benchmark-results/new-run
```

`COUNT`, `BENCHTIME`, `CPU`, `BENCH`, `PACKAGES`, `BENCH_SEED`, and
`RESULTS_DIR` can be set to change the run configuration. For example, run
only the external skip-list comparisons with
`PACKAGES=./internal/benchmarks/skiplist ./run_benchmarks.sh`; use `BENCH` to
select benchmark names within those packages. Trie comparisons can be run with
`PACKAGES=./internal/benchmarks/trie BENCH=BenchmarkTrieComparison_Get ./run_benchmarks.sh`.
Benchmark fixtures that use
`internal/benchdata` are reproducible for a given seed; the seed and module
dependency files are saved with each run. See `./run_benchmarks.sh --help` for
details. The comparison script prints the run metadata alongside `benchstat`
output; results from different Go versions, architectures, or benchmark
settings should be treated as separate experiments.

### Current limitations and follow-up

The runner makes execution and result collection repeatable; it does not make
every existing benchmark an apples-to-apples comparison yet.

- **Workload parity is partial.** `BENCH_SEED` controls fixtures built with
  `internal/benchdata`, but some benchmark bodies still use different setup,
  query, and cleanup patterns. Several mutation benchmarks stop and restart
  the timer around each operation, while others measure a growing structure
  or a full push/drain cycle. Library-internal randomization is not controlled
  by `BENCH_SEED`.
- **Direct alternatives are limited.** The current head-to-head coverage
  includes ordered trees, skip lists, and tries. Set, multiset, queue, stack,
  and splay-tree benchmarks still do not compare implementations.
- **Trie APIs and mutation models differ.** Trie comparisons use a shared
  ASCII key corpus, but some alternatives accept strings/runes while the local
  trie accepts byte tokens. HashiCorp's immutable radix benchmarks measure
  creation of each updated tree; other implementations mutate in place. Treat
  those differences as part of the measured API and implementation rather
  than as identical workloads.
- **Workload dimensions are narrow.** Most structures use integer elements
  and sizes around 100, 1,000, and 10,000. There is limited coverage of hit
  versus miss ratios, key/value payload sizes, sorted versus adversarial
  insertion order, and sustained mixed workloads.
- **Machine metadata is descriptive, not normalization.** Runs record the
  toolchain, architecture, CPU model, and settings, but cannot account for
  thermal state, CPU frequency policy, background load, or other host
  differences. Prefer same-machine before/after comparisons; treat
  cross-machine results as separate measurements, not normalized scores.
- **Comparison analysis is external.** `compare_benchmarks.sh` requires
  `benchstat` to be installed separately. The runner archives raw output and
  metadata, but does not yet publish a consolidated report or performance
  trend.

Next improvements are to standardize fixtures and timed-operation boundaries
for each data-structure family, add equivalent external and standard-library
baselines where available, broaden payload and workload coverage, and retain
generated `benchstat` reports with the raw runs. The tables below are historical
results only; use the runner for new measurements.

The output below is a **historical snapshot** from Go 1.26.1 on 2026-04-18,
not the result of the current all-package runner. It is retained for context;
new comparisons should use the scripts above. The existing benchmark bodies
still use different fixture-generation and workload patterns in some areas,
so their results are not yet a fully controlled cross-package comparison.

* Go version: go version go1.26.1 linux/amd64
* Date: 2026-04-18

```
goos: linux
goarch: amd64
pkg: github.com/flxch/container/tree
cpu: Intel(R) Core(TM) i7-2600 CPU @ 3.40GHz
```

### Trees

```
BenchmarkTree_Lookup/100       	12640875	        96.45 ns/op	       0 B/op	       0 allocs/op
BenchmarkTree_Lookup/1000      	 9144016	       134.2 ns/op	       0 B/op	       0 allocs/op
BenchmarkTree_Lookup/10000     	 7120966	       173.6 ns/op	       0 B/op	       0 allocs/op

BenchmarkTree_Add/100         	 3386713	       353.2 ns/op	      32 B/op	       1 allocs/op
BenchmarkTree_Add/1000        	 2690682	       439.6 ns/op	      32 B/op	       1 allocs/op
BenchmarkTree_Add/10000       	 2004470	       617.8 ns/op	      32 B/op	       1 allocs/op

BenchmarkTree_Remove/100       	 4112431	       295.9 ns/op	       0 B/op	       0 allocs/op
BenchmarkTree_Remove/1000      	 2881444	       405.3 ns/op	       0 B/op	       0 allocs/op
BenchmarkTree_Remove/10000     	 1988073	       587.1 ns/op	       0 B/op	       0 allocs/op

BenchmarkTree_Clone/100       	  451818	      2759 ns/op	    3480 B/op	       2 allocs/op
BenchmarkTree_Clone/1000       	   52746	     23074 ns/op	   32792 B/op	       2 allocs/op
BenchmarkTree_Clone/10000      	    3345	    378581 ns/op	  327704 B/op	       2 allocs/op
```

* Comparison with [llrb](https://pkg.go.dev/github.com/petar/GoLLRB/llrb)
  package ([https://github.com/petar/GoLLRB/llrb](https://github.com/petar/GoLLRB/llrb))
```
BenchmarkLlrb_Lookup/100       	 4447273	       266.2 ns/op	      16 B/op	       1 allocs/op
BenchmarkLlrb_Lookup/1000      	 3717766	       321.4 ns/op	      16 B/op	       1 allocs/op
BenchmarkLlrb_Lookup/10000     	 2938110	       401.2 ns/op	      16 B/op	       1 allocs/op

BenchmarkLlrb_Add/100          	 2508259	       493.3 ns/op	      64 B/op	       2 allocs/op
BenchmarkLlrb_Add/1000         	 2003164	       593.6 ns/op	      64 B/op	       2 allocs/op
BenchmarkLlrb_Add/10000        	 1515982	       818.0 ns/op	      64 B/op	       2 allocs/op

BenchmarkLlrb_Remove/100       	 2508806	       456.0 ns/op	      16 B/op	       1 allocs/op
BenchmarkLlrb_Remove/1000      	 1817882	       643.2 ns/op	      16 B/op	       1 allocs/op
BenchmarkLlrb_Remove/10000     	 1275520	       961.1 ns/op	      16 B/op	       1 allocs/op
```
* Comparison with [rbtree](https://pkg.go.dev/github.com/mikenye/gotrees/rbtree)
  package ([https://github.com/mikenye/gotrees/rbtree](https://github.com/mikenye/gotrees/rbtree))
```
BenchmarkRbtree_Lookup/100         	 9773158	       122.5 ns/op	       0 B/op	       0 allocs/op
BenchmarkRbtree_Lookup/1000        	 7128234	       167.6 ns/op	       0 B/op	       0 allocs/op
BenchmarkRbtree_Lookup/10000       	 5679423	       209.3 ns/op	       0 B/op	       0 allocs/op

BenchmarkRbtree_Add/100            	 3773508	       315.2 ns/op	      48 B/op	       1 allocs/op
BenchmarkRbtree_Add/1000           	 3305565	       357.1 ns/op	      48 B/op	       1 allocs/op
BenchmarkRbtree_Add/10000          	 2622201	       456.1 ns/op	      48 B/op	       1 allocs/op

BenchmarkRbtree_Remove/100         	 7847640	       153.7 ns/op	       0 B/op	       0 allocs/op
BenchmarkRbtree_Remove/1000        	 5922166	       196.7 ns/op	       0 B/op	       0 allocs/op
BenchmarkRbtree_Remove/10000       	 4731861	       247.7 ns/op	       0 B/op	       0 allocs/op
```

### Skip Lists

```
BenchmarkSkiplist_Lookup/100   	 8277027	       169.6 ns/op	       0 B/op	       0 allocs/op
BenchmarkSkiplist_Lookup/1000  	 5257615	       230.8 ns/op	       0 B/op	       0 allocs/op
BenchmarkSkiplist_Lookup/10000 	 3533071	       315.8 ns/op	       0 B/op	       0 allocs/op

BenchmarkSkiplist_Add/100        2997916	       394.2 ns/op	      76 B/op	       1 allocs/op
BenchmarkSkiplist_Add/1000       2385184	       498.0 ns/op	      79 B/op	       1 allocs/op
BenchmarkSkiplist_Add/10000      1780845	       683.1 ns/op	      79 B/op	       1 allocs/op

BenchmarkSkiplist_Remove/100     7020540	       177.7 ns/op	       0 B/op	       0 allocs/op
BenchmarkSkiplist_Remove/1000    4274025	       266.8 ns/op	       0 B/op	       0 allocs/op
BenchmarkSkiplist_Remove/10000   3230275	       367.5 ns/op	       0 B/op	       0 allocs/op

BenchmarkSkiplist_Clone/100        79369	     15584 ns/op	   18240 B/op	     106 allocs/op
BenchmarkSkiplist_Clone/1000        6622	    192717 ns/op	  221184 B/op	    1006 allocs/op
BenchmarkSkiplist_Clone/10000        291	   4226021 ns/op	 2807680 B/op	   10006 allocs/op
```

* Comparison with [skiplist](https://pkg.go.dev/github.com/MauriceGit/skiplist)
  package ([https://github.com/MauriceGit/skiplist](https://github.com/MauriceGit/skiplist))
```
BenchmarkMauriceSkiplist_Lookup/100    	 4997842	       241.6 ns/op	      16 B/op	       1 allocs/op
BenchmarkMauriceSkiplist_Lookup/1000   	 3822523	       295.8 ns/op	      16 B/op	       1 allocs/op
BenchmarkMauriceSkiplist_Lookup/10000  	 2992701	       406.0 ns/op	      16 B/op	       1 allocs/op

BenchmarkMauriceSkiplist_Add/100       	 2569099	       465.0 ns/op	     256 B/op	       2 allocs/op
BenchmarkMauriceSkiplist_Add/1000      	 2017052	       582.0 ns/op	     256 B/op	       2 allocs/op
BenchmarkMauriceSkiplist_Add/10000     	 1000000	      1068 ns/op	     256 B/op	       2 allocs/op

BenchmarkMauriceSkiplist_Remove/100    	 4102495	       292.5 ns/op	      16 B/op	       1 allocs/op
BenchmarkMauriceSkiplist_Remove/1000   	 3232776	       374.4 ns/op	      16 B/op	       1 allocs/op
BenchmarkMauriceSkiplist_Remove/10000  	 2549719	       484.5 ns/op	      16 B/op	       1 allocs/op
```
* Comparison with [skiplist](https://pkg.go.dev/github.com/fogfish/skiplist)
  package ([https://github.com/fogfish/skiplist](https://github.com/fogfish/skiplist))
```
BenchmarkFogfishSkiplist_Lookup/100    	 8270830	       132.7 ns/op	       0 B/op	       0 allocs/op
BenchmarkFogfishSkiplist_Lookup/1000   	 6775532	       181.8 ns/op	       0 B/op	       0 allocs/op
BenchmarkFogfishSkiplist_Lookup/10000  	 4532630	       271.0 ns/op	       0 B/op	       0 allocs/op

BenchmarkFogfishSkiplist_Add/100       	 2798425	       424.2 ns/op	      44 B/op	       2 allocs/op
BenchmarkFogfishSkiplist_Add/1000      	 2462802	       512.3 ns/op	      44 B/op	       2 allocs/op
BenchmarkFogfishSkiplist_Add/10000     	 1737939	       689.8 ns/op	      44 B/op	       2 allocs/op

BenchmarkFogfishSkiplist_Remove/100    	 6618768	       185.2 ns/op	       0 B/op	       0 allocs/op
BenchmarkFogfishSkiplist_Remove/1000   	 5233880	       232.2 ns/op	       0 B/op	       0 allocs/op
BenchmarkFogfishSkiplist_Remove/10000  	 3392054	       343.7 ns/op	       0 B/op	       0 allocs/op
```

### Multisets

```
BenchmarkMultiset_Lookup/100    16841822	        78.95 ns/op	       0 B/op	       0 allocs/op
BenchmarkMultiset_Lookup/1000   18149518	        65.77 ns/op	       0 B/op	       0 allocs/op
BenchmarkMultiset_Lookup/10000 	15787074	        71.81 ns/op	       0 B/op	       0 allocs/op

BenchmarkMultiset_Add/100      	12578094	        96.82 ns/op	       0 B/op	       0 allocs/op
BenchmarkMultiset_Add/1000     	14574499	        82.07 ns/op	       0 B/op	       0 allocs/op
BenchmarkMultiset_Add/10000    	13339276	        91.38 ns/op	       0 B/op	       0 allocs/op

BenchmarkMultiset_Remove/100   	10635895	       118.3 ns/op	       0 B/op	       0 allocs/op
BenchmarkMultiset_Remove/1000  	12661615	        98.35 ns/op	       0 B/op	       0 allocs/op
BenchmarkMultiset_Remove/10000 	11515209	       102.2 ns/op	       0 B/op	       0 allocs/op

BenchmarkMultiset_Clone/100    	  773154	      1724 ns/op	    2408 B/op	       5 allocs/op
BenchmarkMultiset_Clone/1000   	  133608	      9053 ns/op	   37008 B/op	       7 allocs/op
BenchmarkMultiset_Clone/10000  	   12285	    100183 ns/op	  295616 B/op	      35 allocs/op
```

### Sets

```
BenchmarkSet_Lookup/100        	18730075	        62.57 ns/op	       0 B/op	       0 allocs/op
BenchmarkSet_Lookup/1000       	20370180	        63.29 ns/op	       0 B/op	       0 allocs/op
BenchmarkSet_Lookup/10000      	19140957	        64.31 ns/op	       0 B/op	       0 allocs/op

BenchmarkSet_Add/100         	16835692	        77.27 ns/op	       0 B/op	       0 allocs/op
BenchmarkSet_Add/1000        	15802293	        76.14 ns/op	       0 B/op	       0 allocs/op
BenchmarkSet_Add/10000       	13839002	        93.74 ns/op	       0 B/op	       0 allocs/op

BenchmarkSet_Remove/100        	13805802	        81.23 ns/op	       0 B/op	       0 allocs/op
BenchmarkSet_Remove/1000       	16370157	        74.69 ns/op	       0 B/op	       0 allocs/op
BenchmarkSet_Remove/10000      	15275640	        77.65 ns/op	       0 B/op	       0 allocs/op

BenchmarkSet_Clone/100         	  869959	      1422 ns/op	    2392 B/op	       4 allocs/op
BenchmarkSet_Clone/1000        	  131106	      8521 ns/op	   36992 B/op	       6 allocs/op
BenchmarkSet_Clone/10000       	   13689	     89506 ns/op	  295600 B/op	      34 allocs/op
```

## TODOs

1. Add additional data structures not currently provided, such as a deque or
   ordered map.
2. Improve documentation.
3. Expand testing and benchmarking; see [Current limitations and follow-up](#current-limitations-and-follow-up).



