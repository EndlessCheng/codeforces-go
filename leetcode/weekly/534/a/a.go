package main

// https://space.bilibili.com/206214
func maxLevel(x, fastRate, slowRate, t int) int {
	if x < 70 {
		need := (70 - x) * fastRate
		if need >= t {
			return x + t/fastRate
		}
		t -= need
		x = 70
	}
	return min(x+t/slowRate, 100)
}
