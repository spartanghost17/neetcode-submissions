/**
 * Definition for singly-linked list.
 * type ListNode struct {
 *     Val int
 *     Next *ListNode
 * }
 */

func removeNthFromEnd(head *ListNode, n int) *ListNode {
    var dummy *ListNode = &ListNode{Val: 0, Next: head}
	slow := dummy
	//[1,2,3,4,5] n = 2 
	//iter n + 1 -> 
	fast := head
	var i int = 0
	// move fast n steps ahead of slow
	for i < n {
		fast = fast.Next
		i++
	}

	for fast != nil {
		slow = slow.Next
		fast = fast.Next
	}
	slow.Next = slow.Next.Next
	return dummy.Next
}
