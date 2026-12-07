package pqueue

import (
	"testing"

	"github.com/stretchr/testify/assert"
)

func TestRoundtrip(t *testing.T) {
	q := New[int](func(a, b int) bool { return a > b })

	q.Push(5)
	q.Push(3)
	q.Push(7)

	assert.Equal(t, 3, q.Len())
	v, err := q.Pop()
	assert.Equal(t, 7, v, err)
	v, err = q.Pop()
	assert.Equal(t, 5, v, err)
	v, err = q.Pop()
	assert.Equal(t, 3, v, err)
	assert.Equal(t, 0, q.Len())
}

func TestEmtpy(t *testing.T) {
	q := New[int](func(a, b int) bool { return a > b })

	_, err := q.Pop()
	assert.Error(t, err)
}
