package read

import (
	"reflect"
)

// Stack where the last item in the slice is the top
type Stack[T any] struct {
	items []T
}

// Creates new stack and returns it
func NewStack[T any]() *Stack[T] {
	return &Stack[T]{
		items: make([]T, 0),
	}
}

// Pushes an element onto the top of the stack
func (s *Stack[T]) Push(item T) {
	s.items = append(s.items, item)
}

// Pops an element off of the top of the stack
// Returns false and the 0 value of T's type if the stack is empty
func (s *Stack[T]) Pop() (T, bool) {
	if s.IsEmpty() {
		var empty T
		return empty, false
	}

	index := len(s.items) - 1
	item := s.items[index]

	// Empty the index being removed
	var empty T
	s.items[index] = empty

	s.items = s.items[:index]
	return item, true
}

// Peek at the top element of the stack
func (s *Stack[T]) Peek() (T, bool) {
	if s.IsEmpty() {
		var empty T
		return empty, false
	}

	return s.items[len(s.items)-1], true
}

// IsEmpty indicates if the stack is empty
func (s *Stack[T]) IsEmpty() bool {
	return len(s.items) == 0
}

func (s *Stack[T]) Size() int {
	return len(s.items)
}

// Contains checks if the stack contains a specific item
func (s *Stack[T]) Contains(item T) bool {
	for _, v := range s.items {
		switch s1 := any(v).(type) {
		case string:
			s2, ok := any(item).(string)
			if ok && s1 == s2 {
				return true
			}
		case int:
			s2, ok := any(item).(int)
			if ok && s1 == s2 {
				return true
			}
		default:
			if reflect.DeepEqual(v, item) {
				return true
			}
		}
	}
	return false
}
