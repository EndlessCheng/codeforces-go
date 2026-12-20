package main

// https://space.bilibili.com/206214
func countSubarrays(nums []int) int {
	set := map[int]struct{}{}
	for _, x := range nums {
		set[x] = struct{}{}
	}
	return len(nums) - len(set)
}
