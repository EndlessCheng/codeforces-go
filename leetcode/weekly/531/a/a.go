package main

import (
	"fmt"
	"slices"
)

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
		fmt.Println(nums)
	}
	return nums
}

func simulateArray(nums []int, k int) []int {
	n := len(nums)
	// 先模拟一轮
	updated := slices.Clone(nums)
	for i, x := range nums {
		if i > 0 && x > nums[i-1] {
			updated[i]++
		}
		if i < n-1 && x <= nums[i+1] {
			updated[i]--
		}
	}
	nums = updated
	k--

	ans := slices.Clone(nums)
	if nums[0] <= nums[1] {
		ans[0] -= k
	}
	for i := 1; i < n-1; i++ {
		if nums[i-1] < nums[i] && nums[i] > nums[i+1] {
			ans[i] += k
		} else if nums[i-1] >= nums[i] && nums[i] <= nums[i+1] {
			ans[i] -= k
		}
	}
	if nums[n-1] > nums[n-2] {
		ans[n-1] += k
	}
	return ans
}
