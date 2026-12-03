/**
 * Definition for a binary tree node.
 * type TreeNode struct {
 *     Val int
 *     Left *TreeNode
 *     Right *TreeNode
 * }
 */

func goodNodes(root *TreeNode) int {
    ans := 0 

	currMax := -1000

	var helper func(*TreeNode,int) 
	helper = func(curr *TreeNode,currMax int) {
		if curr == nil { return }
		if curr.Val >= currMax {
			ans++
		}
		helper(curr.Left,max(currMax,curr.Val))
		helper(curr.Right,max(currMax,curr.Val))
	}

	helper(root,currMax)
	return ans
}
