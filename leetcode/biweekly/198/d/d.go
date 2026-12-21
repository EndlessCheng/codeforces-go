package main

import "math"

// https://space.bilibili.com/206214
func extremumRatioSum(nums []int) (ans float64) {
	m := (len(nums) + 3) / 2
	rMax := make([]int, m)
	rMin := make([]int, m)
	sumMax := make([]int, m)
	sumMin := make([]float64, m)
	sumMaxMin := make([]float64, m)

	var solve func(int, int)
	solve = func(l, r int) {
		x0 := nums[l]
		allSame := true
		for i := l + 1; i <= r; i++ {
			if nums[i] != x0 {
				allSame = false
				break
			}
		}
		if allSame {
			sz := r - l + 1
			ans += float64(sz * (sz + 1) / 2)
			return
		}

		mid := (l + r) / 2
		solve(l, mid)
		solve(mid+1, r)

		// 预处理右半的前缀最大值、前缀最小值、三个前缀和
		size := r - mid
		mx, mn := 0, math.MaxInt
		for i := 1; i <= size; i++ {
			x := nums[mid+i]
			mx = max(mx, x)
			mn = min(mn, x)
			rMax[i] = mx
			rMin[i] = mn
			sumMax[i] = sumMax[i-1] + mx
			sumMin[i] = sumMin[i-1] + 1/float64(mn)
			sumMaxMin[i] = sumMaxMin[i-1] + float64(mx)/float64(mn)
		}

		p, q := 0, 0
		mx, mn = 0, math.MaxInt
		for i := mid; i >= l; i-- {
			mx = max(mx, nums[i])
			for p < size && rMax[p+1] <= mx {
				p++
			}

			mn = min(mn, nums[i])
			for q < size && rMin[q+1] >= mn {
				q++
			}

			// 最大值和最小值都来自左半
			ans += float64(min(p, q)*mx) / float64(mn)
			if p < q {
				// 最大值来自右半，最小值来自左半
				ans += float64(sumMax[q]-sumMax[p]) / float64(mn)
			} else if q < p {
				// 最大值来自左半，最小值来自右半
				ans += float64(mx) * (sumMin[p] - sumMin[q])
			}
			// 最大值和最小值都来自右半
			ans += sumMaxMin[size] - sumMaxMin[max(p, q)]
		}
	}

	solve(0, len(nums)-1)
	return
}
