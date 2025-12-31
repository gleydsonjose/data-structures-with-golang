package merge_sort

func MergeSort(list []int) []int {
	if len(list) <= 1 {
		return list
	}

	leftHalf, rightHalf := Split(list)
	left := MergeSort(leftHalf)
	right := MergeSort(rightHalf)

	return Merge(left, right)
}

func Split(list []int) (left []int, right []int) {
	mid := len(list) / 2
	left = list[:mid]
	right = list[mid:]
	return
}

func Merge(left []int, right []int) (finalList []int) {
	leftIndex := 0
	rightIndex := 0

	for leftIndex < len(left) && rightIndex < len(right) {
		if left[leftIndex] < right[rightIndex] {
			finalList = append(finalList, left[leftIndex])
			leftIndex += 1
		} else {
			finalList = append(finalList, right[rightIndex])
			rightIndex += 1
		}
	}

	for leftIndex < len(left) {
		finalList = append(finalList, left[leftIndex])
		leftIndex += 1
	}

	for rightIndex < len(right) {
		finalList = append(finalList, right[rightIndex])
		rightIndex += 1
	}

	return
}

func VerifySorted(list []int) bool {
	n := len(list)

	if n == 0 || n == 1 {
		return true
	}

	return list[0] < list[1] && VerifySorted(list[1:])
}
