/**
 * Definition for a binary tree node.
 * type TreeNode struct {
 *     Val int
 *     Left *TreeNode
 *     Right *TreeNode
 * }
 */

func isBalanced(root *TreeNode) bool {
    return dfs(root)[0] == 1
}

func dfs(root * TreeNode) []int {
	if root == nil {
		return []int {1, 0}
	}

	left := dfs(root.Left)
	right := dfs(root.Right)
    invalid := float64(math.Abs(float64(left[1]) - float64(right[1]))) > 1
	balanced := (left[0] == 1 && right[0] == 1) && !invalid
	balancedVal := 0
	if balanced {
		balancedVal = 1
	}
	height := max(left[1], right[1]) + 1
	return []int{balancedVal, height}
}