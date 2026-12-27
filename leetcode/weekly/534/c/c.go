package main

import "slices"

// https://space.bilibili.com/206214
func countSubarrays(nums []int) (ans int64) {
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

func gcd(a, b int) int {
	for a != 0 {
		a, b = b%a, a
	}
	return b
}
