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
	curr := head

	for curr != nil {
		mapping[curr] = &Node{Val: curr.Val}
		curr = curr.Next
	}

	curr = head
	for curr != nil {
		copyNode, _ := mapping[curr]
		copyNode.Next = mapping[curr.Next]
		copyNode.Random = mapping[curr.Random]
		curr = curr.Next
	}

	return mapping[head]
}
