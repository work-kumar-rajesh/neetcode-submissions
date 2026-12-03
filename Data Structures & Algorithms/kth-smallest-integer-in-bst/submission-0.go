/**
 * Definition for a binary tree node.
 * type TreeNode struct {
 *     Val int
 *     Left *TreeNode
 *     Right *TreeNode
 * }
 */

func kthSmallest(root *TreeNode, k int) int {
    count := 0 
	ans := -1 
	var inorder func(*TreeNode) 
	inorder = func(curr *TreeNode) {
		if curr == nil { return }

		inorder(curr.Left)
		count++
		if count == k { 
			ans = curr.Val
			return 
		}
		inorder(curr.Right)
	}
	inorder(root)
	return ans
}
