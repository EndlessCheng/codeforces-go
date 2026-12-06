package main

import "slices"

// https://space.bilibili.com/206214
func simulateArray1(nums []int, k int) []int {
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

func simulateArray(nums []int, k int) []int {
	nums = simulate(nums, 1)
	nums = simulate(nums, k-1)
	return nums
}
