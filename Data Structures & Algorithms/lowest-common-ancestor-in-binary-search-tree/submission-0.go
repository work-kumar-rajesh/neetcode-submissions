/**
 * Definition for a binary tree node.
 * type TreeNode struct {
 *     Val int
 *     Left *TreeNode
 *     Right *TreeNode
 * }
 */

func lowestCommonAncestor(root *TreeNode, p *TreeNode, q *TreeNode) *TreeNode {
    if p == root { return p }
	if q == root { return q }
	if root == nil { return root }

	left  := lowestCommonAncestor(root.Left,p,q)
	right := lowestCommonAncestor(root.Right,p,q)

	if left == nil { return right }
	if right == nil { return left }

	if left == nil && right == nil { return nil}
	return root
}
