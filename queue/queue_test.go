package queue_test

import (
    "math/rand"
    "slices"
    "testing"
    "github.com/flxch/container/queue"
)


func TestFIFOOrderWithWraparoundAndGrowth(t *testing.T) {
    q := queue.NewFIFO[int]()
    if _, ok := q.Pop(); ok {
        t.Fatal("empty queue must report false")
    }
    next, want := 0, 0
    rng := rand.New(rand.NewSource(1))
    for step := 0; step < 5000; step++ {
        // Alternate between bursts of pushes and pops so that the ring
        // buffer wraps around and grows several times.
        for i := rng.Intn(20); i > 0; i-- {
            q.Push(next)
            next++
        }
        for i := rng.Intn(18); i > 0; i-- {
            v, ok := q.Pop()
            if ok != (want < next) {
                t.Fatalf("ok = %v with %d queued", ok, next-want)
            }
            if ok {
                if v != want {
                    t.Fatalf("got %d, want %d", v, want)
                }
                want++
            }
        }
        if q.Len() != next-want {
            t.Fatalf("Len = %d, want %d", q.Len(), next-want)
        }
    }
    for want < next {
        if v, ok := q.Pop(); !ok || v != want {
            t.Fatalf("drain: got %d,%v want %d", v, ok, want)
        }
        want++
    }
}

func TestHeapOrder(t *testing.T) {
    q := queue.NewHeap(func(a, b int) bool { return a < b })
    rng := rand.New(rand.NewSource(2))
    var all []int
    for i := 0; i < 500; i++ {
        v := rng.Intn(100)
        all = append(all, v)
        q.Push(v)
    }
    slices.Sort(all)
    for i, want := range all {
        if q.Len() != len(all)-i {
            t.Fatalf("Len = %d", q.Len())
        }
        if v, ok := q.Pop(); !ok || v != want {
            t.Fatalf("pop %d: got %d,%v want %d", i, v, ok, want)
        }
    }
    if _, ok := q.Pop(); ok {
        t.Fatal("empty queue must report false")
    }
}

func TestHeapInterleavedPushPop(t *testing.T) {
    q := queue.NewHeap(func(a, b int) bool { return a < b })
    rng := rand.New(rand.NewSource(3))
    var ref []int // sorted reference
    for step := 0; step < 3000; step++ {
        if rng.Intn(3) > 0 || len(ref) == 0 {
            v := rng.Intn(50)
            q.Push(v)
            i, _ := slices.BinarySearch(ref, v)
            ref = slices.Insert(ref, i, v)
        } else {
            v, ok := q.Pop()
            if !ok || v != ref[0] {
                t.Fatalf("got %d,%v want %d", v, ok, ref[0])
            }
            ref = ref[1:]
        }
    }
}

type job struct {
    prio int
    id   int
}

func TestHeapFIFOAmongEqualElements(t *testing.T) {
    q := queue.NewHeap(func(a, b job) bool { return a.prio < b.prio })
    for id := 0; id < 100; id++ {
        q.Push(job{prio: id % 3, id: id})
    }
    last := map[int]int{0: -1, 1: -1, 2: -1}
    prevPrio := 0
    for q.Len() > 0 {
        j, _ := q.Pop()
        if j.prio < prevPrio {
            t.Fatal("priorities must not decrease")
        }
        prevPrio = j.prio
        if j.id < last[j.prio] {
            t.Fatalf("ties must be popped in insertion order: %d after %d", j.id, last[j.prio])
        }
        last[j.prio] = j.id
    }
}

func TestStringElements(t *testing.T) {
    var q queue.Queue[string] = queue.NewHeap(func(a, b string) bool { return len(a) < len(b) })
    for _, s := range []string{"ccc", "a", "bb"} {
        q.Push(s)
    }
    var got []string
    for q.Len() > 0 {
        s, _ := q.Pop()
        got = append(got, s)
    }
    if !slices.Equal(got, []string{"a", "bb", "ccc"}) {
        t.Fatalf("got %v", got)
    }
}


func BenchmarkHeap(b *testing.B) {
    rng := rand.New(rand.NewSource(1))
    vals := make([]int, 1024)
    for i := range vals {
        vals[i] = rng.Intn(1000)
    }
    q := queue.NewHeap(func(a, b int) bool { return a < b })
    b.ReportAllocs()
    for i := 0; i < b.N; i++ {
        for _, v := range vals {
            q.Push(v)
        }
        for q.Len() > 0 {
            q.Pop()
        }
    }
}
