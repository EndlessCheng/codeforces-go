package main

// https://space.bilibili.com/206214
func longestSubarray1(nums []int) int {
	n := len(nums)
	if n == 1 {
		return 1
	}

	suf := make([]int, n)
	suf[n-1] = 1
	ans := 2
	for i := n - 2; i > 0; i-- {
		if nums[i] <= nums[i+1] {
			suf[i] = suf[i+1] + 1
			ans = max(ans, suf[i]+1) // 把 nums[i-1] 拼在 suf[i] 前面
		} else {
			suf[i] = 1
		}
	}

	pre := 1
	for i := 1; i < n-1; i++ {
		if nums[i-1] <= nums[i+1] {
			ans = max(ans, pre+1+suf[i+1]) // 替换 nums[i]
		}
		if nums[i-1] <= nums[i] {
			pre++
			ans = max(ans, pre+1) // 把 nums[i+1] 拼在 pre 后面
		} else {
			pre = 1
		}
	}
	return ans
}

func longestSubarray2(nums []int) int {
	n := len(nums)
	f := make([][2]int, n)
	f[0] = [2]int{1, 1}

	ans := 1 // 以 nums[0] 结尾的子数组长度
	for i := 1; i < n; i++ {
		if nums[i-1] <= nums[i] {
			f[i][0] = f[i-1][0] + 1
			f[i][1] = f[i-1][1] + 1
		} else {
			f[i][0] = 1
			// 不需要写 f[i][1] = 1，因为下面算出来的值至少是 2
		}

		if i >= 2 && nums[i-2] <= nums[i] {
			f[i][1] = max(f[i][1], f[i-2][0]+2)
		} else {
			f[i][1] = max(f[i][1], 2)
		}

		ans = max(ans, f[i-1][0]+1, f[i][1])
	}
	return ans
}

func longestSubarray3(nums []int) int {
	pre0, f0, f1 := 0, 1, 1

	ans := 1 // 以 nums[0] 结尾的子数组长度
	for i := 1; i < len(nums); i++ {
		tmp := f0
		if nums[i-1] <= nums[i] {
			f0++
			f1++
		} else {
			f0 = 1
			f1 = 0 // 清除旧数据
		}

		if i >= 2 && nums[i-2] <= nums[i] {
			f1 = max(f1, pre0+2)
		} else {
			f1 = max(f1, 2)
		}

		ans = max(ans, tmp+1, f1)
		pre0 = tmp
	}
	return ans
}

func longestSubarray(nums []int) (ans int) {
	n := len(nums)
	preStart := 0
	for i := 0; i < n; {
		start := i
		i++
		for i < n && nums[i-1] <= nums[i] {
			i++
		}

		// 当前非递减段为 [start, i-1]
		// 上一非递减段为 [preStart, start-1]
		// 如果上一段的倒数第二个数 <= 当前这段的第一个数，
		// 或者上一段的倒数第一个数 <= 当前这段的第二个数，那么这两段可以拼起来
		if i-start > 1 && start-preStart > 1 &&
			(nums[start-2] <= nums[start] || nums[start-1] <= nums[start+1]) {
			ans = max(ans, i-preStart)
		} else {
			// 否则，当前这段通过修改 nums[start-1] 或者 nums[i]，可以让长度再加一（但不能超过 n）
			ans = max(ans, min(i-start+1, n))
		}

		preStart = start
	}
	return
}
