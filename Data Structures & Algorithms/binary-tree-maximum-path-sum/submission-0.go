/**
 * Definition for a binary tree node.
 * type TreeNode struct {
 *     Val int
 *     Left *TreeNode
 *     Right *TreeNode
 * }
 */

func maxPathSum(root *TreeNode) int {
	if root == nil { return 0 }
	ans := root.Val

	var helper func(*TreeNode) int

	helper = func(curr *TreeNode) int {
		if curr == nil { return 0 }

		left  :=  max(0,helper(curr.Left))
		right :=  max(0,helper(curr.Right))

		ans = max(ans,curr.Val+left+right)
		
		return max(0,curr.Val+max(left,right))
	}

	helper(root)
	return ans
}
