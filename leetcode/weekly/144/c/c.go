package main

import . "github.com/EndlessCheng/codeforces-go/leetcode/testutil"

// https://space.bilibili.com/206214
func delNodes(root *TreeNode, toDelete []int) (ans []*TreeNode) {
	set := make(map[int]struct{}, len(toDelete))
	for _, x := range toDelete {
		set[x] = struct{}{}
	}

	var dfs func(*TreeNode) *TreeNode
	dfs = func(node *TreeNode) *TreeNode {
		if node == nil {
			return nil
		}
		node.Left = dfs(node.Left) // 如果下面返回了 nil，赋值后，相当于删除了 node.Left
		node.Right = dfs(node.Right)
		if _, ok := set[node.Val]; !ok { // node 没被删除
			return node
		}
		if node.Left != nil { // node 被删除但左儿子没被删除，说明左儿子是一棵树的根
			ans = append(ans, node.Left)
		}
		if node.Right != nil { // node 被删除但右儿子没被删除，说明右儿子是一棵树的根
			ans = append(ans, node.Right)
		}
		return nil
	}

	if dfs(root) != nil { // root 没被删除
		ans = append(ans, root)
	}
	return
}
