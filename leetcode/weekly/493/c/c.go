package main

import "slices"

// https://space.bilibili.com/206214
func calc(nums []int) []int {
	n := len(nums)
	pre := make([]int, n)
	pre[0] = 1
	pre[1] = 2
	for i := 2; i < n; i++ {
		if nums[i-2]+nums[i] == nums[i-1]*2 { // 三个数等差
			pre[i] = pre[i-1] + 1
		} else {
			pre[i] = 2
		}
	}
	return pre
}

func longestArithmetic1(nums []int) (ans int) {
	nums = slices.Clone(nums)

	n := len(nums)
	pre := calc(nums)
	ans = slices.Max(pre) + 1
	if ans >= n { // 整个数组是等差的，或者修改端点元素后是等差的
		return n
	}

	slices.Reverse(nums)
	suf := calc(nums)
	slices.Reverse(suf)
	slices.Reverse(nums)
	// 注意 max(pre) == max(suf)，无需重复计算

	for i := 1; i < n-1; i++ {
		// 把 nums[i] 改成 d2/2
		d2 := nums[i+1] - nums[i-1]
		if d2%2 != 0 { // d2/2 必须是整数
			continue
		}

		okLeft := i > 1 && nums[i-1]-nums[i-2] == d2/2
		okRight := i+2 < n && nums[i+2]-nums[i+1] == d2/2

		if okLeft && okRight {
			ans = max(ans, pre[i-1]+1+suf[i+1])
		} else if okLeft {
			ans = max(ans, pre[i-1]+2)
		} else if okRight {
			ans = max(ans, suf[i+1]+2)
		}
	}

	return ans
}

func longestArithmetic(nums []int) (ans int) {
	n := len(nums)
	preStart := 0
	preEnd := -3
	preD := 0
	for i := 1; i < n; {
		start := i - 1
		d := nums[i] - nums[i-1]
		i++
		for i < n && nums[i]-nums[i-1] == d {
			i++
		}

		if preD == d && preEnd+2 == start && nums[start]-nums[preEnd] == d*2 {
			// [preStart, start-2] 是等差子数组
			// [start, i-1] 是等差子数组
			// 改 nums[start-1]
			ans = max(ans, i-preStart)
		} else if start > 1 && nums[start]-nums[start-2] == d*2 {
			if start > 2 && nums[start-2]-nums[start-3] == d {
				// 通过修改 nums[start-1]，和 nums[start-2] nums[start-3] 连起来，子数组长度多三
				ans = max(ans, i-start+3)
			} else {
				// 通过修改 nums[start-1]，和 nums[start-2] 连起来，子数组长度多二
				ans = max(ans, i-start+2)
			}
		} else if i < n-1 && nums[i+1]-nums[i-1] == d*2 {
			// 通过修改 nums[i]，和 nums[i+1] 连起来，子数组长度多二
			ans = max(ans, i-start+2)
		} else {
			// 通过修改 nums[start-1] 或者 nums[i]，子数组长度多一（但不能超过 n）
			ans = max(ans, min(i-start+1, n))
		}

		// 记录至少有三个数的等差子数组
		if i-start > 2 {
			preStart = start
			preEnd = i - 1
			preD = d
		}
	}
	return
}

func longestArithmeticDP(nums []int) int {
	n := len(nums)
	if n <= 3 {
		return n
	}
	memo := make([][4]int, n)
	for i := range memo {
		memo[i] = [4]int{-1, -1, -1, -1}
	}
	var dfs func(int, int) int
	dfs = func(i int, status int) int {
		if memo[i][status] != -1 {
			return memo[i][status]
		}
		res := 0
		if status == 0 {
			if i >= 1 {
				res = 2
				if i >= 2 && nums[i]-nums[i-1] == nums[i-1]-nums[i-2] {
					res = max(res, 1+dfs(i-1, 0))
				}
			} else {
				res = 1
			}
		} else if status == 1 {
			if i >= 2 {
				res = 3
				dCurr := nums[i] - nums[i-1]
				if nums[i-1]-nums[i-2] == dCurr {
					res = max(res, 1+dfs(i-1, 1))
				}
				if i >= 3 && (nums[i-1]-nums[i-3])%2 == 0 && (nums[i-1]-nums[i-3])/2 == dCurr {
					res = max(res, 1+dfs(i-1, 3))
				}
			}
		} else if status == 2 {
			if i >= 2 {
				res = 1 + dfs(i-1, 0)
			}
		} else if status == 3 {
			if i >= 2 {
				if (nums[i]-nums[i-2])%2 == 0 {
					res = 3
					dMid := (nums[i] - nums[i-2]) / 2
					if i >= 3 && nums[i-2]-nums[i-3] == dMid {
						res = max(res, 2+dfs(i-2, 0))
					}
				}
			}
		}
		memo[i][status] = res
		return res
	}
	ans := 2
	for i := 0; i < n; i++ {
		for s := 0; s < 4; s++ {
			ans = max(ans, dfs(i, s))
		}
	}
	return ans
}
