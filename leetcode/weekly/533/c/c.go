package main

import "slices"

// https://space.bilibili.com/206214
func countGoodArrays1(nums []int) (ans int) {
	const mod = 1_000_000_007
	n := len(nums)
	mx := slices.Max(nums)

	f := make([][]int, n)
	for i := range f {
		f[i] = make([]int, mx+2)
	}
	for j := 1; j <= nums[0]; j++ {
		f[0][j] = 1
	}

	for i := 1; i < n; i++ {
		x := nums[i]
		for j := 1; j <= x; j++ {
			f[i][j] = (f[i-1][j-1] + f[i-1][j] + f[i-1][j+1]) % mod
		}
	}

	for _, v := range f[n-1][1 : nums[n-1]+1] {
		ans += v
	}
	return ans % mod
}

func countGoodArrays(nums []int) (ans int) {
	const mod = 1_000_000_007
	mx := slices.Max(nums)
	f := make([]int, mx+2)
	for i := 1; i <= nums[0]; i++ {
		f[i] = 1
	}

	for _, x := range nums[1:] {
		pre := 0 // f[i-1][j]
		for j := 1; j <= x; j++ {
			tmp := f[j]
			f[j] = (pre + f[j] + f[j+1]) % mod
			pre = tmp
		}
		clear(f[x+1:]) // 上界可以优化为 nums[i-1]
	}

	for _, v := range f[1 : nums[len(nums)-1]+1] {
		ans += v
	}
	return ans % mod
}
