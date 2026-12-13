package main

import "slices"

// https://space.bilibili.com/206214
const mx = 10_000_001
var np = [mx]bool{true, true}

func init() {
	for i := 2; i*i < mx; i++ {
		if !np[i] {
			for j := i * i; j < mx; j += i {
				np[j] = true
			}
		}
	}
}

func longestGoodSubsequence(nums []int) int {
	f := make([]int, len(nums))
	for i, x := range nums {
		for j, y := range nums[:i] {
			if !np[abs(x-y)] { // |x-y| 是质数
				f[i] = max(f[i], f[j])
			}
		}
		f[i]++
	}
	return slices.Max(f)
}

func abs(x int) int { if x < 0 { return -x }; return x }
