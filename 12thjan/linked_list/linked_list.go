package linkedlist

import (
	"errors"
)

// Define List and Node types here.
// Note: The tests expect Node type to include an exported field with name Valueue to pass.
type List struct {
	firstNode *Node
	lastNode  *Node
}
type Node struct {
	prev  *Node
	Value any
	next  *Node
}

func NewList(elements ...any) *List {
	list := List{}
	var prev *Node

	for _, ele := range elements {
		node := Node{prev: prev, Value: ele}
		if prev == nil {
			list.firstNode = &node

		} else {
			prev.next = &node
		}
		prev = &node

	}
	list.lastNode = prev
	return &list

}

func (n *Node) Next() *Node {
	return n.next

}

func (n *Node) Prev() *Node {
	return n.prev

}

func (l *List) Unshift(v any) {
	newNode := Node{Value: v, next: l.firstNode}
	if l.firstNode != nil {
		l.firstNode.prev = &newNode
	} else {
		l.lastNode = &newNode
	}

	l.firstNode = &newNode
}

func (l *List) Push(v any) {
	node := Node{prev: l.lastNode, Value: v}
	if l.lastNode != nil {
		l.lastNode.next = &node
	} else {
		l.firstNode = &node
	}

	l.lastNode = &node

}

func (l *List) Shift() (any, error) {
	if l.First() == nil {
		return nil, errors.New("the List is empty")
	}
	result := l.firstNode.Value
	l.firstNode = l.firstNode.next
	if l.firstNode == nil {
		l.lastNode = nil
		return result, nil
	}
	l.firstNode.prev = nil
	return result, nil

}

func (l *List) Pop() (any, error) {
	lastNode := l.Last()
	if lastNode == nil {
		return nil, errors.New("the list is empty")
	}
	if lastNode.prev == nil {

		l.firstNode = lastNode.prev
		return lastNode.Value, nil
	}
	l.lastNode = lastNode.prev
	lastNode.prev.next = nil

	return lastNode.Value, nil

}

func (l *List) Reverse() {
	Node := l.lastNode

	for Node != nil {
		temp := Node.next
		Node.next = Node.prev
		Node.prev = temp
		Node = Node.next
	}
	temp := l.firstNode
	l.firstNode = l.lastNode
	l.lastNode = temp

}

func (l *List) First() *Node {
	return l.firstNode

}

func (l *List) Last() *Node {
	return l.lastNode

}
