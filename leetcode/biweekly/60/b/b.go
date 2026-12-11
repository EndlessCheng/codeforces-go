package main

// github.com/EndlessCheng/codeforces-go
func findFarmland(land [][]int) (ans [][]int) {
	m, n := len(land), len(land[0])
	for i, row := range land {
		for j, x := range row {
			// 寻找矩形左上角：当前是 1 且左边和上边相邻格子必须都是 0
			if x == 0 || j > 0 && row[j-1] > 0 || i > 0 && land[i-1][j] > 0 {
				continue
			}
			// 寻找矩形右下角
			r := i
			for r+1 < m && land[r+1][j] > 0 {
				r++
			}
			c := j
			for c+1 < n && row[c+1] > 0 {
				c++
			}
			ans = append(ans, []int{i, j, r, c})
		}
	}
	return
}
