package main

type Pair[T, U any] struct {
	First  T
	Second U
}

func NewPair[T, U any](first T, second U) Pair[T, U] {
	return Pair[T, U]{First: first, Second: second}
}

func (p Pair[T, U]) GetFirst() T {
	return p.First
}

func (p Pair[T, U]) GetSecond() U {
	return p.Second
}

// Swap returns a new pair with types and values flipped
func (p Pair[T, U]) Swap() Pair[U, T] {
	return Pair[U, T]{First: p.Second, Second: p.First}
}
