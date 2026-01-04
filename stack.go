package main

import "errors"

type Stack[T any] struct {
	elements []T
}

func NewStack[T any]() *Stack[T] {
	return &Stack[T]{elements: []T{}}
}

func (s *Stack[T]) Push(value T) {
	s.elements = append(s.elements, value)
}

func (s *Stack[T]) Pop() (T, error) {
	if s.IsEmpty() {
		var zero T // Declares the zero value for type T
		return zero, errors.New("stack is empty")
	}
	// Get the last element
	index := len(s.elements) - 1
	value := s.elements[index]
	s.elements = s.elements[:index] // Remove it
	return value, nil
}

func (s *Stack[T]) Peek() (T, error) {
	if s.IsEmpty() {
		var zero T
		return zero, errors.New("stack is empty")
	}
	return s.elements[len(s.elements)-1], nil
}

func (s *Stack[T]) Size() int     { return len(s.elements) }
func (s *Stack[T]) IsEmpty() bool { return len(s.elements) == 0 }
