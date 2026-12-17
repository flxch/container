package queue

import (
    "testing"
)


func TestFIFOZeroValueAndReference(t *testing.T) {
    var q FIFO[*int]
    x := 7
    q.Push(&x)
    if v, ok := q.Pop(); !ok || *v != 7 {
        t.Fatal("zero value must be usable")
    }
    for _, e := range q.buf {
        if e != nil {
            t.Fatal("popped slot must be cleared")
        }
    }
}

func TestHeapMaxOrderAndReference(t *testing.T) {
    q := NewHeap(func(a, b *int) bool { return *a > *b }) // max-heap via less
    for _, v := range []int{3, 9, 1, 7} {
        v := v
        q.Push(&v)
    }
    for _, want := range []int{9, 7, 3, 1} {
        if v, _ := q.Pop(); *v != want {
            t.Fatalf("got %d want %d", *v, want)
        }
    }
    if cap(q.items) > 0 {
        for _, e := range q.items[:cap(q.items)] {
            if e.v != nil {
                t.Fatal("popped slot must be cleared")
            }
        }
    }
}
