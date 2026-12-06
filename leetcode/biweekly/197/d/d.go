package main

import (
	"maps"
	"math/bits"
)

// https://space.bilibili.com/206214
func longestMirrorSubsequence(nums []int) int {
	n := len(nums)
	suf := make([]map[int]int, n+1)
	suf[n] = map[int]int{0: 1}
	for i := n - 1; i > 0; i-- {
		x := nums[i]
		suf[i] = maps.Clone(suf[i+1])
		for s, mask := range suf[i+1] {
			// 刷表法：从 s 转移到 s+x
			suf[i][s+x] |= mask << 1 // mask 中的长度都加一
		}
	}

	f := map[int]int{0: 1}
	ans := 1
	for i, x := range nums[:n-1] {
		nf := maps.Clone(f)
		for s, mask := range f {
			nf[s+x] |= mask << 1
		}
		f = nf

		for s, mask := range f {
			// 偶数长度
			if t, ok := suf[i+1][s]; ok {
				maxCommonLength := bits.Len(uint(mask&t)) - 1
				ans = max(ans, maxCommonLength*2)
			}
			// 奇数长度
			if t, ok := suf[i+2][s]; ok {
				maxCommonLength := bits.Len(uint(mask&t)) - 1
				ans = max(ans, maxCommonLength*2+1)
			}
		}
	}
	return ans
}
