/**
 * Definition for a binary tree node.
 * type TreeNode struct {
 *     Val int
 *     Left *TreeNode
 *     Right *TreeNode
 * }
 */

func diameterOfBinaryTree(root *TreeNode) int {
	res := make([]int, 1)
	res[0] = 0
	dfs(root, res)
    return res[0]
}

func dfs(root *TreeNode, res []int) int {
	if root == nil {
		return 0
	}

	left := dfs(root.Left, res)
	right := dfs(root.Right, res)
	diameter := left + right
	res[0] = max(diameter, res[0])

	return max(left, right) + 1
}
