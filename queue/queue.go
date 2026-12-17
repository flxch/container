// Package queue provides small generic queues. The package does not depend on
// the code that uses it; the ordering of a priority queue is supplied by the
// caller as a less function.
//
// None of the queues is safe for concurrent use. Callers that share a queue
// between goroutines must synchronize access themselves.
package queue

// Queue is the minimal interface of a queue of E values.
type Queue[E any] interface {
	// Push adds v to the queue.
	Push(v E)
	// Pop removes and returns the next element. It returns false if the queue
	// is empty.
	Pop() (E, bool)
	// Len returns the number of queued elements.
	Len() int
}

// Compile-time checks.
var (
	_ Queue[int] = (*FIFO[int])(nil)
	_ Queue[int] = (*Heap[int])(nil)
)
