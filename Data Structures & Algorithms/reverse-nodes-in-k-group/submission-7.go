/**
 * Definition for singly-linked list.
 * type ListNode struct {
 *     Val int
 *     Next *ListNode
 * }
 */

func reverseKGroup(head *ListNode, k int) *ListNode {
    //0 -> 1 -> 2 -> 3 -> 4 -> 5 -> 6
	//dummy(0, head)
	//groupHead = head
	var dummy *ListNode = &ListNode{Val: 0, Next: head}
	res := dummy
	curr := head
	groupHead := head

	for curr != nil {
		// move fake ptr 
		ptr := curr
		count := 1
		// find group end node
		for ptr.Next != nil && count < k {
			ptr = ptr.Next
			count++
		}
			

		// could not find subList of size K
		if count != k {
			break
		}
			
		
		// if count == k
		groupEnd := ptr
		groupNext := groupEnd.Next
		ptr2 := groupHead
		var prev *ListNode

		// revese group
		for ptr2 != groupNext {
			temp := ptr2.Next
			ptr2.Next = prev
			prev = ptr2
			ptr2 = temp
		}

		res.Next = prev
		groupHead.Next = groupNext
		
		res = groupHead
		groupHead = groupNext
		curr = groupHead
	}

	return dummy.Next
}
