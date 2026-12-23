package common

import (
	"sync"
)

type BoundedQueue[T any] struct {
	mu       sync.Mutex
	buf      []T
	length   int
	isAtomic bool
}

func (bq *BoundedQueue[T]) Add(v T) {
	if bq.isAtomic {
		bq.mu.Lock()
		defer bq.mu.Unlock()
	}

	for i := 1; i < len(bq.buf); i++ {
		bq.buf[i-1] = bq.buf[i]
	}

	bq.buf[len(bq.buf)-1] = v
	bq.length = min(bq.length+1, len(bq.buf))
}

func (bq *BoundedQueue[T]) Last() (v T, ok bool) {
	if bq.isAtomic {
		bq.mu.Lock()
		defer bq.mu.Unlock()
	}

	ok = true
	if bq.length == 0 {
		ok = false
	}

	return bq.buf[len(bq.buf)-1], ok
}

func (bq *BoundedQueue[T]) LastN(n int) []T {
	if n < 0 {
		panic("offset must be positive")
	}

	if bq.isAtomic {
		bq.mu.Lock()
		defer bq.mu.Unlock()
	}

	if n > bq.length {
		n = bq.length
	}

	bufCopy := make([]T, bq.length)
	copy(bufCopy, bq.buf[len(bq.buf)-bq.length+bq.length-n:])
	return bufCopy
}

func (bq *BoundedQueue[T]) All() []T {
	return bq.LastN(bq.length)
}

func NewBoundedQueue[T any](capacity int) BoundedQueue[T] {
	if capacity == 0 {
		panic("bqueue can't have zero capacity")
	}

	return BoundedQueue[T]{buf: make([]T, capacity)}
}

func NewBoundedQueueAtomic[T any](capacity int) BoundedQueue[T] {
	if capacity == 0 {
		panic("bqueue can't have zero capacity")
	}

	return BoundedQueue[T]{buf: make([]T, capacity), isAtomic: true}
}
