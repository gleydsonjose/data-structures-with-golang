package recursive_binary_search

func RecursiveBinarySearch(list []int, target int) (int, bool) {
	midpoint := 0

	if len(list) == 0 {
		return 0, false
	} else {
		midpoint = (len(list)) / 2
	}

	if list[midpoint] == target {
		return target, true
	} else {
		if list[midpoint] < target {
			return RecursiveBinarySearch(list[midpoint+1:], target)
		} else {
			return RecursiveBinarySearch(list[:midpoint], target)
		}
	}
}
