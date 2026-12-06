package main

// https://space.bilibili.com/206214
var dirs = []struct{ x, y int }{{-1, 0}, {0, 1}, {1, 0}, {0, -1}} // 上右下左

func minStepsToTarget(grid [][]int, target []int) int {
	m, n := len(grid), len(grid[0])
	vis := make([][]bool, m)
	for i := range vis {
		vis[i] = make([]bool, n)
	}

	type pair struct{ x, y int }
	q := []pair{}
	for i, row := range grid {
		for j, mask := range row {
			if i == 0 && mask&1 > 0 ||
				j == n-1 && mask&2 > 0 ||
				i == m-1 && mask&4 > 0 ||
				j == 0 && mask&8 > 0 {
				q = append(q, pair{i, j}) // 可以从 (i,j) 进入网格图
				vis[i][j] = true
			}
		}
	}

	tar := pair{target[0], target[1]}
	for step := 1; len(q) > 0; step++ {
		tmp := q
		q = nil
		for _, p := range tmp {
			if p == tar {
				return step
			}
			mask := grid[p.x][p.y]
			for i, d := range dirs {
				x, y := p.x+d.x, p.y+d.y
				if mask>>i&1 > 0 && 0 <= x && x < m && 0 <= y && y < n && !vis[x][y] {
					vis[x][y] = true
					q = append(q, pair{x, y})
				}
			}
		}
	}

	return -1
}
