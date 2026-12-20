package main

import (
	"math"
	"slices"
)

// https://space.bilibili.com/206214
func maxScore1(events [][]int, transitionCost [][]int, decay []int) int64 {
	n := len(events)
	s := make([][3]int, n+1)
	f := make([][3]int, n)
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
							mx = max(mx, f[x-1][p]-transitionCost[p][j])
						}
					}
					r += mx
				}
				res = max(res, r)
			}
			f[i][j] = res
		}
	}
	return int64(slices.Max(f[n-1][:]))
}

type vec struct{ x, y int }

func (a vec) sub(b vec) vec { return vec{a.x - b.x, a.y - b.y} }
func (a vec) dot(b vec) int { return a.x*b.x + a.y*b.y }
func (a vec) det(b vec) int { return a.x*b.y - a.y*b.x }

func maxScore(events [][]int, transitionCost [][]int, decay []int) int64 {
	n := len(events)
	s := make([][3]int, n+1)
	f := make([][3]int, n)
	qs := [3][]vec{}
	for i, row := range events {
		for j, score := range row {
			s[i+1][j] = s[i][j] + score
			g := 0
			if i > 0 {
				g = math.MinInt
				for p := range 3 {
					if p != j {
						g = max(g, f[i-1][p]-transitionCost[p][j])
					}
				}
			}

			// 本题 x 最大可以是 i，所以要先入队
			d := decay[j]
			v := vec{d * i, g - s[i][j] - d*i*(i-1)/2}
			q := qs[j]
			for len(q) > 1 && q[len(q)-1].sub(q[len(q)-2]).det(v.sub(q[len(q)-1])) >= 0 {
				q = q[:len(q)-1]
			}
			q = append(q, v)

			p := vec{i, 1}
			for len(q) > 1 && p.dot(q[0]) <= p.dot(q[1]) {
				q = q[1:]
			}

			f[i][j] = s[i+1][j] - d*i*(i+1)/2 + p.dot(q[0])
			qs[j] = q
		}
	}
	return int64(slices.Max(f[n-1][:]))
}
