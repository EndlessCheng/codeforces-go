package main

import "slices"

// https://space.bilibili.com/206214
func countSubarrays1(nums []int) (ans int64) {
	type tuple struct{ and, gcd, left int } // 子数组与值，子数组 GCD，最小左端点
	data := []tuple{}

	for i, x := range nums {
		// 计算右端点为 i 的子数组与值和 GCD
		for j := range data {
			data[j].and &= x
			data[j].gcd = gcd(data[j].gcd, x)
		}
		// x 单独一个数作为子数组
		data = append(data, tuple{x, x, i})
		// 原地去重（相同与值和 GCD 只保留最左边的）
		data = slices.CompactFunc(data, func(p, q tuple) bool {
			return p.and == q.and && p.gcd == q.gcd
		})

		for k, t := range data {
			// 对于左端点在 [t.left, right]，右端点为 i 的子数组，与值都是 t.and，GCD 都是 t.gcd
			if t.and == t.gcd {
				right := i
				if k < len(data)-1 {
					right = data[k+1].left - 1
				}
				ans += int64(right - t.left + 1)
			}
		}
	}

	return
}

// 原地写法
func countSubarrays(nums []int) (ans int64) {
	gcds := slices.Clone(nums)
	same := 0 // 右端点为 i 的合法子数组个数

	for i, x := range nums {
		same++ // 子数组 [i, i] 一定合法
		for j := i - 1; j >= 0; j-- {
			if nums[j]&x == nums[j] && x%gcds[j] == 0 {
				break // AND 和 GCD 都不变
			}
			if nums[j] == gcds[j] {
				same-- // 下面修改后，二者不相等，右端点为 i 的合法子数组个数减少一
			}
			nums[j] &= x
			gcds[j] = gcd(gcds[j], x)
			if nums[j] == gcds[j] {
				same++ // 右端点为 i 的合法子数组个数增加一
			}
		}
		ans += int64(same)
	}

	return ans
}

func gcd(a, b int) int {
	for a != 0 {
		a, b = b%a, a
	}
	return b
}
