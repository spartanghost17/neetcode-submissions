/**
 * Definition for a binary tree node.
 * type TreeNode struct {
 *     Val int
 *     Left *TreeNode
 *     Right *TreeNode
 * }
 */

func isBalanced(root *TreeNode) bool {
	return dfs(root)[1] == 1
}

func dfs(root *TreeNode) []int {
	if root == nil {
		return []int {0, 1}
	}
	l := dfs(root.Left)
	r := dfs(root.Right)
	balanced := int(math.Abs(float64(l[0] - r[0]))) <= 1 && l[1] == 1 && r[1] == 1
	isBalanced := 1
	if !balanced {
		isBalanced = 0
	}
	
	return []int {max(l[0], r[0]) + 1, isBalanced}
}

