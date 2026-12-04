import heapq

class Solution:
    def findMedianSortedArrays(self, nums1: List[int], nums2: List[int]) -> float:
        #maxHeap = []
        minHeap = []
        median : float = 0
        for i, v in enumerate(nums1):
            heapq.heappush(minHeap, v)
        
        for i, v in enumerate(nums2):
            heapq.heappush(minHeap, v)

        size = len(nums1) + len(nums2)
        mid = size // 2
        if size % 2 == 0:
            count = 0
            prev = 0
            while count < mid:
                prev = heapq.heappop(minHeap)
                count += 1
            median = (prev + minHeap[0]) / 2
        else:
            count = 0
            while count < mid:
                heapq.heappop(minHeap)
                count += 1

            median = minHeap[0]
        
        return median * 1.0

        