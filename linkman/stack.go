package linkman

import (
	"errors"
)

type stack[T any] struct {
	Push func(T)
	Pop func() (T, error)
	Length func() int
}

func Stack[T any]() *stack[T] {
	return StackWithSize[T](0)
}

func StackWithSize[T any](length int) *stack[T] {
	slice := make([]T, length)
	return &stack[T] {
		Push: func(i T) {
			slice = append(slice, i)
		},
		Pop: func() (T, error) {
			size := len(slice)
			var popped T
			if size == 0 {
				return popped, errors.New("Cannot Pop() from an empty stack")
			}
			popped = slice[size-1]
			slice = slice[:size-1]
			return popped, nil
		},
		Length: func() int {
			return len(slice)
		},
	}
}

