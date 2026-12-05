/**
 * Definition for a binary tree node.
 * type TreeNode struct {
 *     Val int
 *     Left *TreeNode
 *     Right *TreeNode
 * }
 */

func isBalanced(root *TreeNode) bool {
    if root == nil {
		return true
	}

	hLeft := dfs(root.Left)
	hRight := dfs(root.Right)

	if int(math.Abs(float64(hLeft) - float64(hRight))) > 1 {
		return false
	}

	//if abs(h1 - h2) > 1 : return False

	return isBalanced(root.Left) && isBalanced(root.Right)
}

func dfs(root *TreeNode) int {
	if root == nil {
		return 0
	}

	return max(dfs(root.Left), dfs(root.Right)) + 1
}