package linear_search

func LinearSearch(list []int, target int) (int, bool) {
	for index := 0; index < len(list); index++ {
		if list[index] == target {
			return index, true
		}
	}
	return -1, false
}
