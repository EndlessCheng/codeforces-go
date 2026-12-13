package main

// https://space.bilibili.com/206214
func countPairs(nums []int, d int) (ans int64) {
	// cnt := map[int]int{} // 数组更快
	cnt := [82]int{} // 数位和最多 9 个 9
	for j, x := range nums {
		s := 0
		for ; x > 0; x /= 10 {
			s += x % 10
		}
		if j >= d {
			cnt[nums[j-d]]++
			// 此时 cnt 包含 [0, j-d] 中的所有数位和
			ans += int64(cnt[s])
		}
		nums[j] = s // 保存数位和，避免重复计算
	}
	return
}
