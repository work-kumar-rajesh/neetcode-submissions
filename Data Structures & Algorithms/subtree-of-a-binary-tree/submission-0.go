/**
 * Definition for a binary tree node.
 * type TreeNode struct {
 *     Val int
 *     Left *TreeNode
 *     Right *TreeNode
 * }
 */

func isSubtree(root *TreeNode, subRoot *TreeNode) bool {

	if root == nil && subRoot == nil { return true }
	if root == nil || subRoot == nil { return false}

	if isSameTree(root,subRoot) { return true }
	return isSubtree(root.Left,subRoot) || isSubtree(root.Right,subRoot)
}

func isSameTree(p *TreeNode, q *TreeNode) bool {
	if p == nil && q == nil { return true }
	if p == nil || q == nil { return false }

	left  := isSameTree(p.Left,q.Left)
	right := isSameTree(p.Right,q.Right)

	return left && right && p.Val == q.Val
}

