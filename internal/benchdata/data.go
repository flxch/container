package benchdata

import (
	"hash/fnv"
	"math/rand/v2"
	"os"
	"strconv"
	"strings"
)

const defaultSeed uint64 = 1

// NewRand returns a deterministic generator for a workload and size.
func NewRand(workload string, size int) *rand.Rand {
	hash := fnv.New64a()
	_, _ = hash.Write([]byte(workload))
	_, _ = hash.Write([]byte{0})
	_, _ = hash.Write([]byte(strconv.Itoa(size)))
	seed := Seed() ^ hash.Sum64()
	return rand.New(rand.NewPCG(seed, seed^0x9e3779b97f4a7c15))
}

// Seed returns BENCH_SEED, or a stable default when it is not set.
func Seed() uint64 {
	value := os.Getenv("BENCH_SEED")
	if value == "" {
		return defaultSeed
	}
	base := 10
	if strings.HasPrefix(value, "0x") || strings.HasPrefix(value, "0X") {
		base = 0
	}
	seed, err := strconv.ParseUint(value, base, 64)
	if err != nil {
		panic("benchdata: BENCH_SEED must be an unsigned integer")
	}
	return seed
}

// Permutation returns a stable randomized ordering of [0, n).
func Permutation(n int, workload string) []int {
	return NewRand(workload, n).Perm(n)
}
