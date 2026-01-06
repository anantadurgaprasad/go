package main

import (
	"fmt"
)

// List represents a singly-linked list that holds
// values of any type.
type List[T any] struct {
	next *List[T]
	val  T
}

func (node *List[T]) Push(x T) *List[T] {

	return &List[T]{
		next: node,
		val:  x,
	}
}

// Generics with Interface
func (p *List[T]) String() string {
	x := []T{}
	for p != nil {
		x = append(x, p.val)
		p = p.next
	}

	return fmt.Sprintf("%v ", x)
}
func main() {
	list := &List[int]{val: 1}
	list = list.Push(2)
	list = list.Push(3)
	fmt.Println(list)
}
