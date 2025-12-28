package solution

func BinarySearch(arr []int, target int) int {
	x, y := 0, len(arr)-1

	for x <= y {
		z := x + (y-x)/2

		if arr[z] == target {
			return z
		}

		if arr[z] < target {
			x = z + 1
		} else {
			y = z - 1
		}
	}

	return -1
}
