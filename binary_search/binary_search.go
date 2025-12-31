package binary_search

func BinarySearch(list []int, target int) (int, bool) {
	first := 0
	last := len(list) - 1

	for first <= last {
		midpoint := (first + last) / 2
		if list[midpoint] == target {
			return midpoint, true
		} else if list[midpoint] < target {
			first = midpoint + 1
		} else {
			last = midpoint - 1
		}
	}

	return 0, false
}
