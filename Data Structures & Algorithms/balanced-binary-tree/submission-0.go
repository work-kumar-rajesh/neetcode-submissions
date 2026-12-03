/**
 * Definition for a binary tree node.
 * type TreeNode struct {
 *     Val int
 *     Left *TreeNode
 *     Right *TreeNode
 * }
 */

func isBalanced(root *TreeNode) bool {
	ans := true
	var helper func(curr *TreeNode) int 

	helper = func(curr *TreeNode) int {
		if curr == nil { return 0 }
		left 	:= helper(curr.Left)
		right 	:= helper(curr.Right)

		if  ( max(left,right) - min(left,right) ) > 1 {
			ans = false 
		}

		return 1 + max(left,right)
	}

	helper(root)
	return ans
}
