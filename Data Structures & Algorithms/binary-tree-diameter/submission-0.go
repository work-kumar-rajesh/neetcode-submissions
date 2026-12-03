/**
 * Definition for a binary tree node.
 * type TreeNode struct {
 *     Val int
 *     Left *TreeNode
 *     Right *TreeNode
 * }
 */

func diameterOfBinaryTree(root *TreeNode) int {
	ans := 0

	var helper func(*TreeNode) int
	helper = func(curr *TreeNode) int {
		if curr == nil { return 0 }

		left := helper(curr.Left)
		right := helper(curr.Right)

		ans = max(ans,left+right)

		return 1+max(left,right)
	}

	helper(root)
	return ans
}
