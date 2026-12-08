package main

import (
	"math"
	"slices"
)

// https://space.bilibili.com/206214
func simulateArrayK(nums []int, k int) []int {
	for range k {
		updated := slices.Clone(nums)
		for i, x := range nums {
			if i > 0 && x > nums[i-1] {
				updated[i]++
			}
			if i < len(nums)-1 && x <= nums[i+1] {
				updated[i]--
			}
		}
		nums = updated
	}
	return nums
}

func simulate(nums []int, k int) []int {
	n := len(nums)
	updated := slices.Clone(nums)
	for i, x := range nums {
		if i > 0 && x > nums[i-1] {
			updated[i] += k
		}
		if i < n-1 && x <= nums[i+1] {
			updated[i] -= k
		}
	}
	return updated
}

func simulateArray2(nums []int, k int) []int {
	nums = simulate(nums, 1)
	nums = simulate(nums, k-1)
	return nums
}

func simulateArray1(nums []int, k int) []int {
	n := len(nums)
	simulate := func(i int) int {
		res := nums[i]
		if i > 0 && res > nums[i-1] {
			res++
		}
		if i < n-1 && nums[i] <= nums[i+1] {
			res--
		}
		return res
	}

	ans := make([]int, n)
	pre := math.MaxInt // 一轮操作后的 nums[i-1]

	for i := range n {
		// 一轮操作后的 nums[i]
		x := simulate(i)

		// 计算剩余 k-1 轮操作，每轮的变化量 d
		d := 0
		if x > pre {
			d = 1
		}
		if i < n-1 && x <= simulate(i+1) {
			d--
		}

		ans[i] = x + d*(k-1)
		pre = x
	}

	return ans
}

func simulateArray(nums []int, k int) []int {
	n := len(nums)
	simulate := func(i, pre0 int) int {
		res := nums[i]
		if res > pre0 {
			res++
		}
		if i < n-1 && nums[i] <= nums[i+1] {
			res--
		}
		return res
	}

	pre0 := math.MaxInt // nums[i-1]
	pre := math.MaxInt  // 一轮操作后的 nums[i-1]

	for i, x0 := range nums {
		// 一轮操作后的 nums[i]
		x := simulate(i, pre0)

		// 计算剩余 k-1 轮操作，每轮的变化量 d
		d := 0
		if x > pre {
			d = 1
		}
		if i < n-1 && x <= simulate(i+1, x0) {
			d--
		}

		nums[i] = x + d*(k-1)
		pre0 = x0
		pre = x
	}

	return nums
}
