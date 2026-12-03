package pqueue

import (
	"container/heap"
	"errors"
)

type HeapItem[T any] struct {
	Value *T
	Index int
}

type pqueue[T any] struct {
	Heap     []*HeapItem[T]
	LessFunc func(a T, b T) bool
}

func (h *pqueue[T]) Len() int {
	return len(h.Heap)
}

func (h *pqueue[T]) Less(i, j int) bool {
	return h.LessFunc(*h.Heap[i].Value, *h.Heap[j].Value)
}

func (h *pqueue[T]) Swap(i, j int) {
	h.Heap[i], h.Heap[j] = h.Heap[j], h.Heap[i]
	h.Heap[i].Index = i
	h.Heap[j].Index = j
}

func (h *pqueue[T]) Push(value any) {
	n := h.Len()
	item := value.(*HeapItem[T])
	item.Index = n
	h.Heap = append(h.Heap, item)
}

func (h *pqueue[T]) Pop() any {
	n := len(h.Heap)
	res := (h.Heap)[n-1]
	(h.Heap)[n-1] = nil // don't stop the GC from reclaiming the item eventually
	res.Index = -1      // for safety
	h.Heap = (h.Heap)[0 : n-1]
	return res
}

type PQueue[T any] struct {
	Pq *pqueue[T]
}

// New priority queue
// less should return true if a has a bigger value then b, it's the same as if a should come before b in the heap tree
func New[T any](less func(a T, b T) bool) *PQueue[T] {
	return &PQueue[T]{
		Pq: &pqueue[T]{
			Heap:     []*HeapItem[T]{},
			LessFunc: less,
		},
	}
}

func (h *PQueue[T]) Len() int {
	return h.Pq.Len()
}

func (h *PQueue[T]) PushItem(value *HeapItem[T]) {
	heap.Push(h.Pq, value)
}

func (h *PQueue[T]) PopItem() (*HeapItem[T], error) {
	if h.Len() == 0 {
		return nil, errors.New("Empty queue")
	}

	return heap.Pop(h.Pq).(*HeapItem[T]), nil
}

func (h *PQueue[T]) UpdateItem(value *HeapItem[T]) {
	heap.Fix(h.Pq, value.Index)
}

func (h *PQueue[T]) Push(value T) {
	h.PushItem(&HeapItem[T]{
		Value: &value,
	})
}

func (h *PQueue[T]) Pop() (T, error) {
	item, err := h.PopItem()
	if err != nil {
		return *new(T), err
	}

	return *item.Value, nil
}
