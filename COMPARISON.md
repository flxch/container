# Go Container Package Comparison

This document maps the data structures in this repository to established Go
alternatives. It compares API shape, implementation, maturity, and ecosystem
prominence; it intentionally contains **no performance conclusions**. Add
benchmarks separately and compare only equivalent operations and workloads.

The local packages are generic and mostly provide mutable, non-concurrent
structures. The project README describes the APIs as under development and not
stable, so compatibility guarantees should not be assumed.

## Go 1.28 and the standard library

As of **2026-12-18**, Go 1.28 has not been released. Its
[draft release notes](https://go.dev/doc/go1.28) say it is expected in
February 2027. The draft currently lists new standard-library packages such as
`simd`, `simd/archsimd`, `go/analysis`, and `go/types/exportdata`, but does not
announce new general-purpose container or collection packages. This is
provisional: proposals and release notes can change before release. Recheck
the final release notes before adding benchmarks against new standard-library
containers.

Current standard-library baselines include
[`container/heap`](https://pkg.go.dev/container/heap),
[`container/list`](https://pkg.go.dev/container/list), and
[`container/ring`](https://pkg.go.dev/container/ring), as well as generic
slice and map helpers in [`slices`](https://pkg.go.dev/slices) and
[`maps`](https://pkg.go.dev/maps). The standard library does not provide a
general-purpose set, ordered tree, skip list, trie, stack, or FIFO queue API.

## Sets

**Local:** [`set`](set) is a `map[A]struct{}`-backed generic set for
comparable elements. It provides `Add`, `Remove`, `Lookup`, `Len`, `Reset`,
`Clone`, set algebra, equality, and subset/superset checks.

**Alternatives:**

- [`deckarep/golang-set`](https://github.com/deckarep/golang-set) is a widely
  used generic set library. Its API has set operations and iterator support;
  it also offers concurrency-oriented variants. Check the versioned module
  documentation when comparing, as its major-version APIs evolve.
- [`emirpasic/gods`](https://github.com/emirpasic/gods) provides hash,
  tree-backed, and insertion-ordered sets as part of a broad data-structures
  collection. Its long-established v1 API is pre-generics; its v2 line is
  still marked alpha.

**Comparison:** The local map representation is direct and idiomatic, with a
small API and no ordering. `golang-set` is a closer feature-rich generic
comparison, while GoDS offers more set variants and a broader collection
catalog. For benchmarks, distinguish a plain hash set from ordered or
concurrent variants.

## Multisets

**Local:** [`multiset`](multiset) stores a multiplicity per comparable element.
`Add` and `Remove` take a count; `Lookup` returns the multiplicity; `Card`
reports total multiplicity, while `Len` reports the number of distinct
elements. It also supports clone and multiset algebra.

**Alternatives:** There is no single dominant, standard generic multiset
package comparable to the established set libraries. A common baseline is a
`map[T]int` implementation. GoDS provides sets but does not offer a directly
equivalent multiset API in its main catalog.

**Comparison:** This package's explicit distinction between total cardinality
and support size is worth preserving in any comparison. A `map[T]int` baseline
can match the core representation, but the same counting, overflow, and
algebra semantics must be implemented for a fair API comparison.

## Queues, priority queues, and deques

**Local:** [`queue`](queue) provides a generic FIFO ring-buffer queue and a
generic binary-heap priority queue behind a small `Push`/`Pop`/`Len` interface.
The heap accepts a `less` function and preserves insertion order among
equivalent elements.

**Alternatives:**

- [`container/heap`](https://pkg.go.dev/container/heap) is the standard
  priority-queue building block. It uses a caller-implemented interface over
  a slice rather than a ready-made generic queue type; equal-priority ordering
  is not promised.
- [`gammazero/deque`](https://github.com/gammazero/deque) is a prominent
  generic ring-buffer deque. It supports operations at both ends, so it covers
  FIFO and stack use cases as well as deque-specific ones.
- [`emirpasic/gods/queues`](https://github.com/emirpasic/gods/tree/master/queues)
  supplies array, linked-list, circular-buffer, and priority queue variants in
  a broad collection library.
- [`Workiva/go-datastructures/queue`](https://github.com/Workiva/go-datastructures/tree/master/queue)
  is a candidate when concurrent queue behavior is relevant; it is not a
  like-for-like replacement for the local non-thread-safe queues.

**Comparison:** Compare the local FIFO with a deque's `PushBack`/`PopFront`
path, and the local heap with `container/heap` using the same ordering and
tie-breaking policy. Include synchronization only if the workload requires
it.

## Stacks

**Local:** [`stack`](stack) is a generic slice-backed, non-thread-safe stack.
It offers `Push`, `Pop`, `Peek`, `Reset`, `Grow`, `Shrink`, and `Free`.
`Num` reports the number of stored elements; `Len` currently reports the
backing slice length, while `Cap` reports its capacity.

**Alternatives:** GoDS provides array-backed and linked-list-backed stacks in
[`emirpasic/gods/stacks`](https://github.com/emirpasic/gods/tree/master/stacks).
The generic [`gammazero/deque`](https://github.com/gammazero/deque) also
supports stack behavior through operations at one end.

**Comparison:** The local stack exposes more direct memory-management
controls. When comparing size-related methods, use `Num` for the live element
count; the other libraries' `Size`/`Len` methods generally report element
count rather than backing storage.

## Ordered trees and maps

### Left-leaning red-black tree

**Local:** [`tree`](tree) is a generic left-leaning red-black tree ordered by a
caller-supplied `func(T, T) int`. It supports lookup, insertion, removal,
cloning, min/max, and ascending/descending iteration. `Insert` replaces an
equivalent element, while `Add` permits duplicates.

**Alternatives:**

- [`petar/GoLLRB`](https://github.com/petar/GoLLRB) is the direct historical
  counterpart and inspiration for the local implementation. It uses an
  `Item` interface with `Less` and is pre-generics; its API includes ordered
  iterators and range operations.
- [`mikenye/gotrees/rbtree`](https://github.com/mikenye/gotrees) provides a
  generic red-black tree with key/value storage, rather than storing one
  comparable ordered item per node.
- [`emirpasic/gods/trees/redblacktree`](https://github.com/emirpasic/gods/tree/master/trees/redblacktree)
  provides a red-black tree as one option within a wider collection library.

**Comparison:** GoLLRB is the closest algorithm/API lineage; compare it to
`tree` for the effects of generics and API changes. Compare key/value trees
separately from item trees, since their lookup, replacement, and duplicate
semantics differ.

### B-trees and other balanced trees

These are not the same tree algorithm, but are useful alternatives for ordered
lookup and iteration:

- [`google/btree`](https://github.com/google/btree) is a mature, widely adopted
  in-memory B-tree. It stores multiple items per node and has a long-standing
  item-oriented API; it is an especially useful ecosystem and performance
  baseline.
- [`tidwall/btree`](https://github.com/tidwall/btree) provides generic ordered
  maps, sets, and B-trees. Its feature set includes ordered scans, bulk
  loading, copy-on-write copying, and concurrency-safe B-tree types.
- [`emirpasic/gods/trees`](https://github.com/emirpasic/gods/tree/master/trees)
  includes several tree families, including AVL, red-black, and B-tree.

The local red-black tree is binary and item-oriented, whereas B-trees have
multi-item nodes and can expose key/value maps or sets. Compare semantics and
memory layout as well as operation names.

### Splay tree

**Local:** [`splaytree`](splaytree) is a generic self-adjusting binary search
tree ordered by a boolean `less` function. It stores at most one element per
ordering equivalence class, replacing an existing value on `Add`. Searches and
updates splay recently accessed nodes; operation costs are amortized
logarithmic, with linear worst-case cost for an individual operation.

**Alternatives:** The tree families in
[`emirpasic/gods/trees`](https://github.com/emirpasic/gods/tree/master/trees),
[`google/btree`](https://github.com/google/btree), and
[`tidwall/btree`](https://github.com/tidwall/btree) are balanced-tree
alternatives, not splay-tree implementations.

**Comparison:** The local tree's distinguishing behavior is that access
patterns change its shape. Measure repeated/hot-key and randomized workloads
separately; a balanced tree provides a different worst-case guarantee.

## Skip lists

**Local:** [`skiplist`](skiplist) is a generic probabilistic ordered list
using a three-way comparator. Its API exposes element handles, front/back
access, insertion/removal, cloning, and ascending/descending and bounded
iteration.

**Alternatives:**

- [`fogfish/skiplist`](https://github.com/fogfish/skiplist) is a generic
  skip-list implementation with set and map forms.
- [`MauriceGit/skiplist`](https://github.com/MauriceGit/skiplist) is an older,
  non-generic implementation with `Find`, `Insert`, and `Delete` operations.
  It is directly useful as a legacy comparison, though its latest published
  version is from 2021.

**Comparison:** The local implementation uses a comparator and returns
element handles, while the alternatives differ in generic support and whether
they model a set, map, or user-provided element type. Confirm duplicate and
iterator semantics before comparing equivalent operations. The repository
already includes skip-list benchmark scaffolding for the two alternatives.

## Tries and radix trees

**Local:** [`trie`](trie) maps sequences of comparable tokens to values, so
keys can be bytes, runes, or other token types. It is mutable and
path-compressed, supports exact and prefix lookup, prefix deletion/counting,
longest-prefix matching, and iteration.

**Alternatives:**

- [`dghubble/trie`](https://github.com/dghubble/trie) offers rune-wise and
  path-wise tries, with a focus on fast `Get` and zero heap allocation per
  lookup. Its APIs are specialized to those key forms rather than arbitrary
  comparable tokens.
- [`hashicorp/go-immutable-radix`](https://github.com/hashicorp/go-immutable-radix)
  is an established immutable radix tree with ordered iteration and
  transactional updates. Its persistence and update model differ from the
  local mutable trie.
- [`armon/go-radix`](https://github.com/armon/go-radix) is another widely
  referenced radix-tree implementation and a useful non-generic API
  comparison.

**Comparison:** Compare prefix semantics and key representation first.
The local trie accepts arbitrary token sequences and has path-compressed
edges; the alternatives specialize in strings/runes/paths or emphasize
immutability and transactions.

## Option, Result, and Pair

These are generic value wrappers rather than data structures in the
collection sense.

### Option

**Local:** [`option`](option) provides `Some`, `None`, `Zero`, `Wrap`,
`Unwrap`, `IsSome`, `IsNone`, and `Value`, plus JSON support and lifted
operations.

**Alternatives:** [`samber/mo`](https://github.com/samber/mo) offers generic
Option and other functional types with mapping and chaining operations;
[`go4.org/option`](https://pkg.go.dev/go4.org/option) is a smaller Option
package.

**Comparison:** The local `Wrap` is designed for Go's `(T, bool)` return
convention. Compare empty-value behavior, JSON representation, and whether
functional combinators are needed. In the local package, `option.Equal`
returns false if either operand is `None`, including when both are `None`.

### Result

**Local:** [`result`](result) wraps a value or `error`, with `Ok`, `Err`,
`Wrap`, `Unwrap`, `IsOk`, `IsErr`, `Value`, and `Error`. It also supports JSON
serialization.

**Alternatives:** [`samber/mo`](https://github.com/samber/mo) provides a
generic Result type and related functional operations. Go's common baseline
remains returning `(T, error)` directly.

**Comparison:** The local `Wrap` adapts `(T, error)` to a value type. Compare
error-state semantics, especially `Err(nil)`, and whether the wrapper's
additional combinators justify carrying a Result instead of idiomatic
multiple return values.

### Pair

**Local:** [`pair`](pair) defines a generic two-value `Pair`, accessors,
`Swap`, and lexicographic `Compare` when both types implement `cmp.Ordered`.

**Alternatives:** [`samber/mo`](https://github.com/samber/mo) includes tuple
types as part of its functional utility set. Go has no built-in tuple type;
small named structs are often the clearest alternative.

**Comparison:** The local pair keeps its fields private and provides explicit
accessors. Compare against tuples only where both coordinates and the API
semantics match; named structs may be more descriptive for application data.

## Broader collection libraries

[`emirpasic/gods`](https://github.com/emirpasic/gods) covers lists, sets,
stacks, queues, maps, heaps, and trees in one project. Its mature v1 line
predates Go generics; the v2 module is marked alpha. It is a useful breadth
and API-design comparison, but compare the specific v1/v2 module and structure
rather than treating it as one uniform implementation.

## Benchmarking checklist

When adding performance comparisons:

- Use the same Go release, architecture, compiler flags, element/key types,
  data sizes, and input distributions.
- Match semantics: replacement versus duplicates, stable priority ties,
  synchronized versus unsynchronized use, and mutable versus persistent
  updates.
- Report allocations and bytes per operation as well as time.
- Separate setup and teardown from timed operations, and verify that each
  benchmark performs the intended operation.
- Record the competitor module version and date; prominence and maintenance
  status can change.
