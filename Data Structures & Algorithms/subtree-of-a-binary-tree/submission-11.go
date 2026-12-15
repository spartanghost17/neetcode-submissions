/**
 * Definition for a binary tree node.
 * type TreeNode struct {
 *     Val int
 *     Left *TreeNode
 *     Right *TreeNode
 * }
 */
//time = O(n * m), space = O(n + m)
func isSubtree(root *TreeNode, subRoot *TreeNode) bool {//O(n)
    if subRoot == nil {
		return true
	}

	if root == nil {
		return false
	}

	//if validate condition return true
	if isSame(root, subRoot) {//O(m)
		return true
	}

	return isSubtree(root.Left, subRoot) || isSubtree(root.Right, subRoot)
}

func isSame(root *TreeNode, subRoot *TreeNode) bool {
	if root == nil && subRoot == nil {
		return true
	}

	if root == nil || subRoot == nil {
		return false
	}

	if root.Val != subRoot.Val {
		return false
	}

	return isSame(root.Left, subRoot.Left) && isSame(root.Right, subRoot.Right)
}
