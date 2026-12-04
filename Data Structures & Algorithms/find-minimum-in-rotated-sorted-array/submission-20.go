func findMin(nums []int) int {
	var l, r int = 0, len(nums) - 1
	for l < r {
		if nums[l] < nums[r] {
			return nums[l]
		}

		var mid int = l + (r - l) / 2
		if nums[mid] < nums[r] {
			r = mid
		} else {
			l = mid + 1
		}
	}

	return nums[l]
}
