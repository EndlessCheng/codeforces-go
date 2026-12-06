package main

// https://space.bilibili.com/206214
func minOperations(nums []int) (ans int) {
	fa := map[int]int{}

	var find func(int) int
	find = func(x int) int {
		if _, ok := fa[x]; !ok {
			fa[x] = x
		}
		if fa[x] != x {
			fa[x] = find(fa[x])
		}
		return fa[x]
	}

	for i := range len(nums) / 2 {
		x := find(nums[i])
		y := find(nums[len(nums)-1-i])
		if x != y {
			fa[x] = y
			ans++
		}
	}
	return
}
