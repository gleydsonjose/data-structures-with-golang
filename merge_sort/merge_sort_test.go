package merge_sort

import (
	"testing"
)

func containsAllItems(target []int, expected []int) bool {
	itemMap := make(map[int]bool)

	for _, item := range target {
		itemMap[item] = true
	}

	for _, item := range expected {
		if !itemMap[item] {
			return false
		}
	}

	return true
}

func TestMergeSort(t *testing.T) {
	list := []int{54, 62, 93, 17, 77, 31, 44, 55, 20}
	mergeSortedList := MergeSort(list)

	result1 := VerifySorted(list)
	result2 := VerifySorted(mergeSortedList)
	expected := []int{17, 20, 31, 44, 54, 55, 62, 77, 93}

	if result1 != false {
		t.Errorf("MergeSort(%v) = %v; expected %v", list, result1, false)
	}

	if result2 != true {
		t.Errorf("MergeSort(%v) = %v; expected %v", list, result2, true)
	}

	if !containsAllItems(mergeSortedList, expected) {
		t.Errorf("MergeSort(%v); expected %v", list, expected)
	}
}
