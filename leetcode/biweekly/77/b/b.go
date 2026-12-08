package main

import "math"

// github.com/EndlessCheng/codeforces-go
func minimumAverageDifference1(nums []int) (ans int) {
	n := len(nums)
	total := 0
	for _, x := range nums {
		total += x
	}

	s := 0
	minDiff := math.MaxInt
	for i, x := range nums[:n-1] {
		s += x
		diff := abs(s/(i+1) - (total-s)/(n-1-i))
		if diff < minDiff {
			minDiff = diff
			ans = i
		}
	}

	// 特殊处理 i = n-1 的情况
	diff := total / n
	if diff < minDiff {
		ans = n - 1
	}
	return
}

func minimumAverageDifference(nums []int) int {
	n := len(nums)
	total := 0
	for _, x := range nums {
		total += x
	}

	minDiff := total / n
	ans := n - 1
	s := 0
	for i := n - 1; i > 0; i-- {
		s += nums[i]
		diff := abs((total-s)/i - s/(n-i))
		if diff <= minDiff {
			minDiff = diff
			ans = i - 1
		}
	}

	return ans
}

func abs(x int) int {
	if x < 0 {
		return -x
	}
	return x
}
