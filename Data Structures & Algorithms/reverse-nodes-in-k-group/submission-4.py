
class Solution:
    def reverseKGroup(
        self, head: Optional[ListNode], k: int
    ) -> Optional[ListNode]:

        dummy = ListNode(0, head)
        res = dummy
        curr = head
        groupHead = head

        while curr:

            # 1. Find a complete group of k nodes
            count = 1
            ptr = curr

            while ptr.next and count < k:
                count += 1
                ptr = ptr.next

            # Not enough nodes: leave unchanged
            if count != k:
                break

            groupEnd = ptr

            # 2. Save the next group BEFORE reversing
            groupNext = groupEnd.next

            # 3. Reverse the current group
            ptr2 = groupHead
            prev = None

            while ptr2 != groupNext:
                temp = ptr2.next
                ptr2.next = prev
                prev = ptr2
                ptr2 = temp

            # 4. Reconnect both sides
            res.next = prev
            groupHead.next = groupNext

            # 5. Advance pointers
            res = groupHead
            groupHead = groupNext
            curr = groupNext

        return dummy.next
