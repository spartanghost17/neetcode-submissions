/**
 * Definition for singly-linked list.
 * public class ListNode {
 *     int val;
 *     ListNode next;
 *     ListNode() {}
 *     ListNode(int val) { this.val = val; }
 *     ListNode(int val, ListNode next) { this.val = val; this.next = next; }
 * }
 */

class Solution {
    public ListNode reverseKGroup(ListNode head, int k) {
        ListNode dummy = new ListNode(0, head);
        ListNode res = dummy;
        ListNode curr = head;
        ListNode groupHead = head;

        while(curr != null) {
            //find boundary & save
            ListNode ptr = curr;
            int count = 1;
            while(ptr.next != null && count < k) {
                ptr = ptr.next;
                count++;
            }

            if(count != k) break;

            // save boundary
            ListNode groupEnd = ptr;
            ListNode groupNext = groupEnd.next;
            
            ListNode prev = null;
            ListNode ptr2 = groupHead;
            // reverse
            while(ptr2 != groupNext) {
                ListNode temp = ptr2.next;
                ptr2.next = prev;
                prev = ptr2;
                ptr2 = temp;
            }

            res.next = prev;
            groupHead.next = groupNext; // reconnect link

            //manage and move pointers
            res = groupHead;
            groupHead = groupNext;
            curr = groupHead;
        }

        return dummy.next;
    }
}
