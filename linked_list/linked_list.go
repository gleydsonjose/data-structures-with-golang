package linked_list

import (
	"fmt"
	"strings"
)

type Node struct {
	Data     interface{}
	NextNode *Node
}

func (node *Node) String() string {
	return fmt.Sprintf("<Node data: %v>", node.Data)
}

type LinkedList struct {
	Head *Node
	Size int
}

func (linkedList *LinkedList) String() string {
	var nodes []string
	current := linkedList.Head

	for current != nil {
		switch {
		case current == linkedList.Head:
			nodes = append(nodes, fmt.Sprintf("[Head: %s]", current.Data))
		case current.NextNode == nil:
			nodes = append(nodes, fmt.Sprintf("[Tail: %s]", current.Data))
		default:
			nodes = append(nodes, fmt.Sprintf("[%s]", current.Data))
		}

		current = current.NextNode
	}

	return strings.Join(nodes, " -> ")
}

func (linkedList *LinkedList) Add(data interface{}) {
	newNode := &Node{Data: data, NextNode: linkedList.Head}
	linkedList.Head = newNode
	linkedList.Size++
}

func (linkedList *LinkedList) Remove(key interface{}) *Node {
	current := linkedList.Head
	var previous *Node

	for current != nil {
		if current.Data == key {
			if previous == nil {
				linkedList.Head = current.NextNode
			} else {
				previous.NextNode = current.NextNode
			}
			linkedList.Size--
			return current
		}
		previous = current
		current = current.NextNode
	}
	return nil
}

func (linkedList *LinkedList) Search(key interface{}) *Node {
	current := linkedList.Head

	for current != nil {
		if current.Data == key {
			return current
		}
		current = current.NextNode
	}
	return nil
}

func (linkedList *LinkedList) NodeAtIndex(index int) *Node {
	if index < 0 || index >= linkedList.Size {
		return nil
	}

	current := linkedList.Head
	for i := 0; i < index; i++ {
		current = current.NextNode
	}
	return current
}

func (linkedList *LinkedList) Insert(data interface{}, index int) {
	if index < 0 || index > linkedList.Size {
		return
	}

	newNode := &Node{Data: data}
	if index == 0 {
		newNode.NextNode = linkedList.Head
		linkedList.Head = newNode
	} else {
		prevNode := linkedList.NodeAtIndex(index - 1)
		newNode.NextNode = prevNode.NextNode
		prevNode.NextNode = newNode
	}
	linkedList.Size++
}

func (linkedList *LinkedList) IsEmpty() bool {
	return linkedList.Head == nil
}

func (linkedList *LinkedList) GetSize() int {
	return linkedList.Size
}
