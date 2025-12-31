package linear_search

import "testing"

func TestLinearSearch(t *testing.T) {
	tests := []struct {
		list     []int
		target   int
		expected bool
	}{
		{[]int{1, 2, 3, 4, 5, 6, 7, 8}, 12, false},
		{[]int{1, 2, 3, 4, 5, 6, 7, 8}, 6, true},
	}

	for _, test := range tests {
		_, ok := LinearSearch(test.list, test.target)
		if ok != test.expected {
			t.Errorf("LinearSearch(%v, %d) = %v; expected %v", test.list, test.target, ok, test.expected)
		}
	}
}
