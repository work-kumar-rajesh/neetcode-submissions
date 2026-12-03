/**
 * Definition for a binary tree node.
 * type TreeNode struct {
 *     Val int
 *     Left *TreeNode
 *     Right *TreeNode
 * }
 */

func rightSideView(root *TreeNode) []int {
	ans := make([]int,0)
	if root == nil { return ans }

	queue := make([]*TreeNode,0)
	queue = append(queue,root)

	for len(queue) > 0 {
		sz := len(queue)
		for i := 0 ; i < sz ; i++ {
			front := queue[0]
			queue  = queue[1:]
			if front.Left != nil { queue = append(queue,front.Left) }
			if front.Right != nil { queue = append(queue,front.Right) }
			if i == sz-1 { ans = append(ans,front.Val)}
		}
	}
	return ans
}
