package queue

// FIFO is a first-in-first-out queue backed by a growable ring buffer. Push
// and Pop take amortized O(1) time. The zero value is an empty queue ready to
// use.
type FIFO[E any] struct {
	buf  []E
	head int // index of the oldest element
	n    int // number of elements
}

// NewFIFO returns an empty FIFO queue.
func NewFIFO[E any]() *FIFO[E] { return &FIFO[E]{} }

// Len returns the number of queued elements.
func (q *FIFO[E]) Len() int { return q.n }

// Push appends v at the end of the queue.
func (q *FIFO[E]) Push(v E) {
	if q.n == len(q.buf) {
		q.grow()
	}
	q.buf[(q.head+q.n)%len(q.buf)] = v
	q.n++
}

// Pop removes and returns the oldest element, or false if the queue is empty.
func (q *FIFO[E]) Pop() (E, bool) {
	var zero E
	if q.n == 0 {
		return zero, false
	}
	v := q.buf[q.head]
	q.buf[q.head] = zero // do not keep the element alive
	q.head = (q.head + 1) % len(q.buf)
	q.n--
	return v, true
}

// grow doubles the capacity and lays the elements out from index 0.
func (q *FIFO[E]) grow() {
	nb := make([]E, max(8, 2*len(q.buf)))
	for i := 0; i < q.n; i++ {
		nb[i] = q.buf[(q.head+i)%len(q.buf)]
	}
	q.buf, q.head = nb, 0
}
