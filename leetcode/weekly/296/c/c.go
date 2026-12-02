package main

// https://space.bilibili.com/206214/dynamic
func arrayChange1(nums []int, operations [][]int) []int {
	pos := make(map[int]int, len(nums))
	for i, x := range nums {
		pos[x] = i
	}

	for _, op := range operations {
		old, new := op[0], op[1]
		i := pos[old]
		delete(pos, old)
		nums[i] = new // 替换
		pos[new] = i
	}
	return nums
}

func arrayChange(nums []int, operations [][]int) []int {
	mp := map[int]int{}
	for i := len(operations) - 1; i >= 0; i-- {
		op := operations[i]
		x, y := op[0], op[1]
		if mpY, ok := mp[y]; ok {
			y = mpY
		}
		mp[x] = y // x 直接变为 y 要变成的数
	}

	for i, x := range nums {
		if m, ok := mp[x]; ok {
			nums[i] = m
		}
	}
	return nums
}
