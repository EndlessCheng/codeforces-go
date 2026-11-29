package main

import "sort"

// https://space.bilibili.com/206214
func maxRevenue1(positions []int, revenue []int, gap int, boost int) int64 {
	n := len(positions)
	f := make([][3]int, n+1)

	for i, p := range positions {
		k := sort.SearchInts(positions[:i], p-gap+1)
		k2 := sort.SearchInts(positions[:i], p-gap*2+1)
		r := revenue[i]
		// 状态转移中，为什么是 k 不是 k+1：上面算出了 > p-gap 的下标，-1 后得到 <= p-gap 的下标，但由于转移方程中还要 +1，抵消了
		f[i+1][0] = max(f[i][0], f[k][0]+r)
		f[i+1][1] = max(f[i][1], f[k2][0]+boost*r)
		f[i+1][2] = max(f[i][2], max(f[k][2], f[k2][1])+r)
	}

	return int64(max(f[n][1], f[n][2]))
}

func maxRevenue(positions []int, revenue []int, gap int, boost int) int64 {
	n := len(positions)
	f := make([][3]int, n+1)
	k, k2 := 0, 0

	for i, p := range positions {
		for positions[k] <= p-gap {
			k++
		}
		for positions[k2] <= p-gap*2 {
			k2++
		}
		r := revenue[i]
		f[i+1][0] = max(f[i][0], f[k][0]+r)
		f[i+1][1] = max(f[i][1], f[k2][0]+boost*r)
		f[i+1][2] = max(f[i][2], max(f[k][2], f[k2][1])+r)
	}

	return int64(max(f[n][1], f[n][2]))
}
