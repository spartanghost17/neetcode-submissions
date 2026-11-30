/**
 * Definition for singly-linked list.
 * type ListNode struct {
 *     Val int
 *     Next *ListNode
 * }
 */

func addTwoNumbers(l1 *ListNode, l2 *ListNode) *ListNode {
	
	var dummy *ListNode = &ListNode{}
	curr := dummy
	carry := 0
	
	for l1 != nil && l2 != nil {
		sum := l1.Val + l2.Val + carry
		rem := sum
		carry = 0
		if sum >= 10 {
			rem = sum % 10
			carry = sum / 10
		}
		
		curr.Next = &ListNode{Val: rem}
		l1 = l1.Next
		l2 = l2.Next
		curr = curr.Next
	}

	for l1 != nil {
		sum := l1.Val + carry
		rem := sum
		carry = 0
		if sum >= 10 {
			rem = sum % 10
			carry = sum / 10
		}

		curr.Next = &ListNode{Val: rem}
		l1 = l1.Next
		curr = curr.Next
	}

	for l2 != nil {
		sum := l2.Val + carry
		rem := sum
		carry = 0
		if sum >= 10 {
			rem = sum % 10
			carry = sum / 10
		}

		curr.Next = &ListNode{Val: rem}
		l2 = l2.Next
		curr = curr.Next
	}

	if carry > 0 {
		curr.Next = &ListNode{Val: carry}
	}

	return dummy.Next
}
