package main

type Set[T comparable] struct {
	data map[T]struct{}
}

func NewSet[T comparable]() *Set[T] {
	return &Set[T]{data: make(map[T]struct{})}
}

func (s *Set[T]) Add(value T)    { s.data[value] = struct{}{} }
func (s *Set[T]) Remove(value T) { delete(s.data, value) }
func (s *Set[T]) Contains(value T) bool {
	_, exists := s.data[value]
	return exists
}
func (s *Set[T]) Size() int { return len(s.data) }

func (s *Set[T]) Elements() []T {
	elems := make([]T, 0, len(s.data))
	for k := range s.data {
		elems = append(elems, k)
	}
	return elems
}

// Set Operations
func Union[T comparable](s1, s2 *Set[T]) *Set[T] {
	res := NewSet[T]()
	for k := range s1.data {
		res.Add(k)
	}
	for k := range s2.data {
		res.Add(k)
	}
	return res
}

func Intersection[T comparable](s1, s2 *Set[T]) *Set[T] {
	res := NewSet[T]()
	for k := range s1.data {
		if s2.Contains(k) {
			res.Add(k)
		}
	}
	return res
}

func Difference[T comparable](s1, s2 *Set[T]) *Set[T] {
	res := NewSet[T]()
	for k := range s1.data {
		if !s2.Contains(k) {
			res.Add(k)
		}
	}
	return res
}
