/**
 * Definition for singly-linked list.
 * type ListNode struct {
 *     Val int
 *     Next *ListNode
 * }
 */

func reorderList(head *ListNode) {
    //find mid point of list
	//h2 = slow.next
	//prev2 = None
	//reverse second half
	//[0,1,2,3] [6,5,4]
	//iterate first half -> update head

	slow, fast := head, head
	//find midpoint
	for fast != nil && fast.Next != nil {
		slow = slow.Next
		fast = fast.Next.Next
	}

	second := slow.Next
	slow.Next = nil //[0,1,2,3]
	var prev *ListNode //updated reference
	//reverse
	for second != nil {
		following := second.Next
		second.Next = prev
		prev = second
		second = following
	}
	
	first := head
	second = prev //[6,5,4]
	//merge
	for second != nil {
		temp1 := first.Next
		temp2 := second.Next

		first.Next = second
		second.Next = temp1

		first = temp1
		second = temp2
	}


}
