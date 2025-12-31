package linked_list

import (
	"fmt"
	"testing"
)

func setup(t *testing.T) LinkedList {
	t.Log("Executing setup for LinkedList")

	linkedList := LinkedList{}
	linkedList.Add("Item 1")
	linkedList.Add("Item 2")
	linkedList.Add("Item 3")
	fmt.Println(linkedList.String())
	return linkedList
}

func TestLinkedListRemove(t *testing.T) {
	linkedList := setup(t)

	linkedList.Remove("Item 2")

	result := linkedList.String()

	expected := "[Head: Item 3] -> [Tail: Item 1]"
	if result != expected {
		t.Errorf("LinkedList expected '%v', but receive '%v'", expected, result)
	}
}

func TestLinkedListGetNodeByIndex(t *testing.T) {
	linkedList := setup(t)

	result := linkedList.NodeAtIndex(2).String()
	expected := "<Node data: Item 1>"

	if result != expected {
		t.Errorf("LinkedList expected '%v', but receive '%v'", expected, result)
	}
}
