package main

// https://space.bilibili.com/206214
func findMirrorException(nums []int) int {
	has := map[int]bool{}
	for _, x := range nums {
		has[x] = true
	}

	for _, x := range nums {
		rev := 0
		for v := x; v > 0; v /= 10 {
			rev = rev*10 + v%10
		}
		if !has[rev] {
			return x
		}
	}
	return -1
}
