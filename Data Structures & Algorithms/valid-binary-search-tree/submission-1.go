/**
 * Definition for a binary tree node.
 * type TreeNode struct {
 *     Val int
 *     Left *TreeNode
 *     Right *TreeNode
 * }
 */

func isValidBST(root *TreeNode) bool {
   
	var helper func(*TreeNode,int,int) bool 

	helper = func(curr *TreeNode, mina int,maxa int) bool {
		if curr == nil { return true }

		if curr.Val >= maxa || curr.Val <= mina { return false }

		return helper(curr.Left,mina,curr.Val) && helper(curr.Right,curr.Val,maxa)
	}

	return helper(root,int(-1e9)-1,int(1e9)+1)
}
