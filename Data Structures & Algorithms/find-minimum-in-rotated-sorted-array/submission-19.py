class Solution:
    def findMin(self, nums: List[int]) -> int:
        l, r = 0, len(nums) - 1
        while l < r:
            if nums[l] < nums[r]:
                return nums[l]
            
            mid: int = l + (r - l) // 2
            # which half is sorted
            #[1,2,3,4,5,6]
            #[3,4,5,6,1,2] -> 3 + (5 - 3) // 2
            if nums[mid] < nums[r]:
                r = mid
            else:
                l = mid + 1
            


        return nums[l]