/**
 * Definition for a Node.
 * type Node struct {
 *     Val int
 *     Next *Node
 *     Random *Node
 * }
 */

func copyRandomList(head *Node) *Node {
    mapping := make(map[*Node]*Node)
	old := head
	for old != nil {
		mapping[old] = &Node{Val: old.Val}
		old = old.Next
	}

	old = head

	for old != nil {
		newNode := mapping[old]
		newNode.Next = mapping[old.Next]
		newNode.Random = mapping[old.Random]

		old = old.Next
	}

	return mapping[head]
}
