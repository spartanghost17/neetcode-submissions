# Definition for singly-linked list.
# class ListNode:
#     def __init__(self, val=0, next=None):
#         self.val = val
#         self.next = next

class Solution:
    def reorderList(self, head: Optional[ListNode]) -> None:
        slow = fast = head
        # find mid point
        while fast and fast.next:
            slow = slow.next
            fast = fast.next.next
        
        second = slow.next # keep refs past mid point
        slow.next = None # cut link to second list
        prev = None
        # reverse second half
        while second:
            temp = second.next
            second.next = prev
            prev = second
            second = temp
        
        second = prev
        first = head
        
        # merge
        while second:
            temp1 = first.next
            temp2 = second.next

            first.next = second
            second.next = temp1

            first = temp1
            second = temp2
        

