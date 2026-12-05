package main

import "slices"

// github.com/EndlessCheng/codeforces-go
func validArrangement(pairs [][]int) [][]int {
	type edge struct{ to, i int }
	g := map[int][]edge{}
	inDeg := map[int]int{}
	for i, p := range pairs {
		x, y := p[0], p[1]
		g[x] = append(g[x], edge{y, i}) // 建有向图
		inDeg[y]++ // 统计入度
	}

	start := 0
	for i, to := range g {
		if len(to) == inDeg[i]+1 { // 半欧拉图：把出度比入度大 1 的点作为起点
			start = i
			break
		}
		start = i // 欧拉图：随便找一个点作为起点
	}

	ans := make([][]int, 0, len(pairs))

	var dfs func(int)
	dfs = func(x int) {
		for len(g[x]) > 0 {
			e := g[x][0]
			g[x] = g[x][1:]
			dfs(e.to)
			ans = append(ans, pairs[e.i]) // 记录欧拉路径
		}
	}
	dfs(start)

	slices.Reverse(ans)
	return ans
}
