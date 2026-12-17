package queue

// Heap is a priority queue: Pop returns the smallest element according to the
// less function given to NewHeap. Elements that compare equal are popped in
// insertion order (FIFO), which makes the order deterministic. Push and Pop
// take O(log n) time.
type Heap[E any] struct {
	less  func(a, b E) bool
	items []heapEntry[E]
	seq   uint64 // insertion counter used to break ties
}

type heapEntry[E any] struct {
	v   E
	seq uint64
}

// NewHeap returns an empty priority queue. less must be a non-nil strict weak
// order: less(a, b) reports whether a must be popped before b. NewHeap panics
// if less is nil.
func NewHeap[E any](less func(a, b E) bool) *Heap[E] {
	if less == nil {
		panic("queue.NewHeap: less function must not be nil")
	}
	return &Heap[E]{less: less}
}

// Len returns the number of queued elements.
func (h *Heap[E]) Len() int { return len(h.items) }

// Push adds v to the queue.
func (h *Heap[E]) Push(v E) {
	h.seq++
	h.items = append(h.items, heapEntry[E]{v: v, seq: h.seq})
	h.up(len(h.items) - 1)
}

// Pop removes and returns the smallest element, or false if the queue is
// empty.
func (h *Heap[E]) Pop() (E, bool) {
	var zero E
	n := len(h.items)
	if n == 0 {
		return zero, false
	}
	top := h.items[0].v
	h.items[0] = h.items[n-1]
	h.items[n-1] = heapEntry[E]{} // do not keep the element alive
	h.items = h.items[:n-1]
	if n > 1 {
		h.down(0)
	}
	return top, true
}

// before reports whether items[i] must be popped before items[j].
func (h *Heap[E]) before(i, j int) bool {
	a, b := &h.items[i], &h.items[j]
	if h.less(a.v, b.v) {
		return true
	}
	if h.less(b.v, a.v) {
		return false
	}
	return a.seq < b.seq
}

func (h *Heap[E]) up(i int) {
	for i > 0 {
		parent := (i - 1) / 2
		if !h.before(i, parent) {
			return
		}
		h.items[i], h.items[parent] = h.items[parent], h.items[i]
		i = parent
	}
}

func (h *Heap[E]) down(i int) {
	n := len(h.items)
	for {
		l := 2*i + 1
		if l >= n {
			return
		}
		m := l
		if r := l + 1; r < n && h.before(r, l) {
			m = r
		}
		if !h.before(m, i) {
			return
		}
		h.items[i], h.items[m] = h.items[m], h.items[i]
		i = m
	}
}
