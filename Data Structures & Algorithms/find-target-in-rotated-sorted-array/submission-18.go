func search(nums []int, target int) int {
	l, r := 0, len(nums) - 1
	res := - 1

	for l <= r {
		mid := l + (r - l) / 2
		if nums[mid] == target {
			return mid
		}

		// if not target
		//2,3,4,5,6,1
		//2,3,4,5,0,1
		//6,1,2,3,4,5
		//which half is sorted and see if target can be in sorted half
		if nums[l] <= nums[mid] {
			if nums[l] <= target && target < nums[mid] {
				r = mid - 1
			} else {
				l = mid + 1
			}
		} else {
			if target <= nums[r] && nums[mid] < target {
				l = mid + 1
			} else {
				r = mid - 1
			}
		}
	}


	return res
}	
