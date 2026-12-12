package main

import (
	"slices"
)

// github.com/EndlessCheng/codeforces-go
func solve1(grid [][]int) (ans int) {
	m, n := len(grid), len(grid[0])
	memo := make([][]int, m)
	for i := range memo {
		memo[i] = make([]int, n)
	}

	var dfs func(int, int) int
	dfs = func(i, j int) int {
		if i == m || j < 0 || j == n || grid[i][j] == 0 {
			return 0
		}
		p := &memo[i][j]
		if *p == 0 { // 之前没有计算过
			*p = min(dfs(i+1, j-1), dfs(i+1, j), dfs(i+1, j+1)) + 1
		}
		return *p
	}

	for i := range m {
		for j := range n {
			ans += max(dfs(i, j)-1, 0)
		}
	}
	return
}

func solve2(grid [][]int) (ans int) {
	m, n := len(grid), len(grid[0])
	f := make([][]int, m+1)
	for i := range f {
		f[i] = make([]int, n+2)
	}
	for i := m - 1; i >= 0; i-- {
		for j, x := range grid[i] {
			if x > 0 {
				f[i][j+1] = min(f[i+1][j], f[i+1][j+1], f[i+1][j+2]) + 1
				ans += f[i][j+1] - 1
			}
		}
	}
	return
}

func solve(grid [][]int) (ans int) {
	f := make([]int, len(grid[0])+2)
	for _, row := range grid {
		pre := 0 // 上一排的 f[j]
		for j, x := range row {
			if x > 0 {
				tmp := f[j+1]
				f[j+1] = min(pre, f[j+1], f[j+2]) + 1
				ans += f[j+1] - 1
				pre = tmp
			} else {
				pre = f[j+1]
				f[j+1] = 0
			}
		}
	}
	return
}

func countPyramids(grid [][]int) int {
	ans := solve(grid) // 倒金字塔的个数
	slices.Reverse(grid)
	ans += solve(grid) // 正金字塔的个数
	return ans
}
