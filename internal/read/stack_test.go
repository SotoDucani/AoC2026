package read

import (
	"testing"

	"github.com/stretchr/testify/assert"
)

func TestNewStack(t *testing.T) {
	stack := NewStack[string]()
	// Check that the returned value is of type *Stack[string]
	assert.IsType(t, &Stack[string]{}, stack)
}

func TestStackPush(t *testing.T) {
	stack := NewStack[int]()
	stack.Push(1)
	stack.Push(2)
	stack.Push(3)

	assert.Equal(t, 3, stack.Size())
	top, ok := stack.Peek()
	assert.True(t, ok)
	assert.Equal(t, 3, top)
}

func TestStackPop(t *testing.T) {
	stack := NewStack[int]()
	stack.Push(1)
	stack.Push(2)
	stack.Push(3)

	top, ok := stack.Pop()
	assert.True(t, ok)
	assert.Equal(t, 3, top)
	assert.Equal(t, 2, stack.Size())
}
