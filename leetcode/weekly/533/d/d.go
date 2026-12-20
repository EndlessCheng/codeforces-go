package main

import (
	"math/bits"
	"slices"
	"sort"
)

// https://space.bilibili.com/206214
type seg []int

func newSegmentTree(nums []int) seg {
	n := len(nums)
	t := make(seg, 2<<bits.Len(uint(n-1)))
	t.build(nums, 1, 0, n-1)
	return t
}

func (t seg) build(nums []int, node, l, r int) {
	if l == r {
		t[node] = nums[l]
		return
	}
	m := (l + r) >> 1
	t.build(nums, node*2, l, m)
	t.build(nums, node*2+1, m+1, r)
	t[node] = max(t[node*2], t[node*2+1])
}

// 查询 [ql, qr] 内第一个大于等于 target 的元素下标，不存在时返回 qr+1
func (t seg) findFirst(node, l, r, ql, qr, target int) int {
	if l > qr || r < ql || t[node] < target {
		return qr + 1
	}
	if l == r {
		return l
	}
	m := (l + r) >> 1
	i := t.findFirst(node*2, l, m, ql, qr, target)
	if i > qr {
		i = t.findFirst(node*2+1, m+1, r, ql, qr, target)
	}
	return i
}

// 查询 [ql, qr] 内最后一个大于等于 target 的元素下标，不存在时返回 ql-1
func (t seg) findLast(node, l, r, ql, qr, target int) int {
	if l > qr || r < ql || t[node] < target {
		return ql - 1
	}
	if l == r {
		return l
	}
	m := (l + r) >> 1
	i := t.findLast(node*2+1, m+1, r, ql, qr, target)
	if i < ql {
		i = t.findLast(node*2, l, m, ql, qr, target)
	}
	return i
}

func extremumRatioSum1(nums []int) int64 {
	n := len(nums)
	// 对每个 i，求出左右两侧最近的小于 nums[i] 的数的下标
	// 左侧若不存在则为 -1，右侧若不存在则为 n
	left := make([]int, n)
	right := make([]int, n)
	st := []int{-1} // 哨兵
	for i, x := range nums {
		for len(st) > 1 && nums[st[len(st)-1]] >= x {
			right[st[len(st)-1]] = i
			st = st[:len(st)-1]
		}
		left[i] = st[len(st)-1]
		st = append(st, i)
	}
	for _, i := range st[1:] {
		right[i] = n
	}

	t := newSegmentTree(nums) // 维护区间最大值
	mx := slices.Max(nums)
	ans := n * (n + 1) / 2 * mx
	for i, x := range nums {
		l, r := left[i], right[i]
		for y := x * 2; y <= mx; y += x {
			// 找到左右两侧最近的 >= y 的位置
			p := t.findLast(1, 0, n-1, l+1, i, y)
			q := t.findFirst(1, 0, n-1, i, r-1, y)
			// 左端点在 [p+1, i]，右端点在 [i, q-1] 的子数组都不合法
			ans -= (i - p) * (q - i)
		}
		// 对于 k > mx/x 的情况，这些子数组都不合法
		ans -= (i - l) * (r - i) * (mx - mx/x)
	}
	return int64(ans)
}

func extremumRatioSum(nums []int) int64 {
	n := len(nums)
	left := make([]int, n)
	right := make([]int, n)
	st := []int{-1} // 哨兵
	stL := []int{}
	popped := []int{}
	popCnt := make([]int, n)
	for i, x := range nums {
		for len(st) > 1 && nums[st[len(st)-1]] >= x {
			top := st[len(st)-1]
			right[top] = i
			st = st[:len(st)-1]
		}
		left[i] = st[len(st)-1]
		st = append(st, i)

		// 从左到右构建一个单调递减栈，记录 pop 出的元素，便于后面撤销
		for len(stL) > 0 && nums[stL[len(stL)-1]] <= x {
			popped = append(popped, stL[len(stL)-1])
			popCnt[i]++
			stL = stL[:len(stL)-1]
		}
		stL = append(stL, i)
	}
	for _, i := range st[1:] {
		right[i] = n
	}

	mx := slices.Max(nums)
	ans := n * (n + 1) / 2 * mx
	stR := []int{} // 从右到左的单调递减栈
	for i := n - 1; i >= 0; i-- {
		x, l, r := nums[i], left[i], right[i]

		// 撤销在 i 的 push 操作
		stL = stL[:len(stL)-1]
		for range popCnt[i] {
			// 撤销在 i 的 pop 操作
			stL = append(stL, popped[len(popped)-1])
			popped = popped[:len(popped)-1]
		}
		// 现在 stL 是 nums[:i] 从左到右的单调递减栈

		subL := stL[sort.SearchInts(stL, l+1):]
		subR := stR[sort.Search(len(stR), func(j int) bool { return stR[j] < r }):]

		for y := x * 2; y <= mx; y += x {
			// 找到左右两侧最近的 >= y 的位置
			j := sort.Search(len(subL), func(j int) bool { return nums[subL[j]] < y }) - 1
			p := l
			if j >= 0 {
				p = subL[j]
			}

			j = sort.Search(len(subR), func(j int) bool { return nums[subR[j]] < y }) - 1
			q := r
			if j >= 0 {
				q = subR[j]
			}

			// 左端点在 [p+1, i]，右端点在 [i, q-1] 的子数组都不合法
			ans -= (i - p) * (q - i)
		}
		// 对于 k > mx/x 的情况，这些子数组都不合法
		ans -= (i - l) * (r - i) * (mx - mx/x)

		for len(stR) > 0 && nums[stR[len(stR)-1]] <= x {
			stR = stR[:len(stR)-1]
		}
		stR = append(stR, i)
	}
	return int64(ans)
}
