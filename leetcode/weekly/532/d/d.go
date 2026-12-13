package main

import (
	"math/bits"
	"sort"
)

// https://space.bilibili.com/206214
func balancedSplits(s string, queries []string) []int {
	n := len(s)
	pre := make([]int, n)
	pre[0] = 1 << (s[0] - 'a')
	for i := 1; i < n; i++ {
		// 把集合 pre[i-1] 与集合 {s[i]-'a'} 合并，得到集合 pre[i] 
		pre[i] = pre[i-1] | 1<<(s[i]-'a')
	}

	suf := make([]int, n+1)
	for i := n - 1; i >= 0; i-- {
		suf[i] = suf[i+1] | 1<<(s[i]-'a')
	}

	ans := make([]int, len(queries))
	memo := [26][26]int{}
	for k, q := range queries {
		l, r := q[0]-'a', q[1]-'a'
		if memo[l][r] == 0 {
			mask := (1<<(r+1) - 1) >> l << l // 由 [l, r] 中的字母组成的集合
			i := sort.Search(n-1, func(i int) bool {
				return bits.OnesCount(uint(pre[i]&mask)) >= bits.OnesCount(uint(suf[i+1]&mask))
			})
			if bits.OnesCount(uint(pre[i]&mask)) > bits.OnesCount(uint(suf[i+1]&mask)) {
				i = -1
			}
			memo[l][r] = i + 2 // 保证我们保存的是正数
		}
		ans[k] = memo[l][r] - 2
	}
	return ans
}
