/**
 * Definition for a binary tree node.
 * type TreeNode struct {
 *     Val int
 *     Left *TreeNode
 *     Right *TreeNode
 * }
 */

func levelOrder(root *TreeNode) [][]int {
    ans := make([][]int,0)
	if root == nil { return ans }

	queue := make([]*TreeNode,0)
	queue = append(queue,root)

	for len(queue) > 0 {
		sz := len(queue)
		curr := make([]int,0)
		for i := 0 ; i < sz ; i++ {
			front := queue[0]
			queue  = queue[1:]
			curr = append(curr,front.Val)
			if front.Left != nil { queue = append(queue,front.Left) }
			if front.Right != nil { queue = append(queue,front.Right) }
		}
		ans = append(ans,curr)
	}
	return ans
}
