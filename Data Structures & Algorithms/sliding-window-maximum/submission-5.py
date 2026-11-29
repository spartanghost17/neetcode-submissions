class Solution:
    def maxSlidingWindow(self, nums: List[int], k: int) -> List[int]:
        res = []
        q = deque()
        l = 0

        for r in range(len(nums)):
            
            # add right
            # remove dominated candidates (right/last)
            while q and nums[q[-1]] <= nums[r]:
                q.pop()
            
            q.append(r)

            # 2. shrink if window exceeds k
            if r - l + 1 > k:
                l += 1
                
                # remove expired candidate
                if q[0] < l:
                    q.popleft()

            if r - l + 1 == k:
                res.append(nums[q[0]])

        

        return res