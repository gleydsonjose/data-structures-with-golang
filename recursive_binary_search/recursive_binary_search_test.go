package recursive_binary_search

import "testing"

func TestRecursiveBinarySearch(t *testing.T) {
	tests := []struct {
		list     []int
		target   int
		expected bool
	}{
		{[]int{1, 2, 3, 4, 5, 6, 7, 8}, 6, true},
		{[]int{1, 2, 3, 4, 5, 6, 7, 8}, 12, false},
	}

	for _, test := range tests {
		_, ok := RecursiveBinarySearch(test.list, test.target)
		if ok != test.expected {
			t.Errorf("BinarySearch(%v, %d) = %v; expected %v", test.list, test.target, ok, test.expected)
		}
	}
}
