package main

import (
	"math"
	"slices"
)

// https://space.bilibili.com/206214
func maxScore(events [][]int, transitionCost [][]int, decay []int) int64 {
	n := len(events)
	s := make([][3]int, n+1)
	for i, row := range events {
		for j, score := range row {
			s[i+1][j] = s[i][j] + score
			res := math.MinInt
			for x := range i + 1 {
				r := s[i+1][j] - s[x][j] - (i-x)*(i-x+1)/2*decay[j]
				if x > 0 {
					mx := math.MinInt
					for p := range 3 {
						if p != j {
							mx = max(mx, events[x-1][p]-transitionCost[p][j])
						}
					}
					r += mx
				}
				res = max(res, r)
			}
			row[j] = res // 直接把 events 当作 DP 数组
		}
	}
	return int64(slices.Max(events[n-1][:]))
}
