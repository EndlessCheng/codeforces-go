package main

import (
	"math/bits"
	"slices"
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

// 查询 [ql, qr] 内最后一个大于等于 target 的元素下标，不存在时返回 -1
func (t seg) findLast(node, l, r, ql, qr, target int) int {
	if l > qr || r < ql || t[node] < target {
		return -1
	}
	if l == r {
		return l
	}
	m := (l + r) >> 1
	i := t.findLast(node*2+1, m+1, r, ql, qr, target)
	if i < 0 {
		i = t.findLast(node*2, l, m, ql, qr, target)
	}
	return i
}

func extremumRatioSum(nums []int) int64 {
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

	t := newSegmentTree(nums)
	mx := slices.Max(nums)
	ans := n * (n + 1) / 2 * mx
	for i, x := range nums {
		l, r := left[i], right[i]
		for y := x * 2; y <= mx; y += x {
			// 找到左右两侧最近的 >= y 的位置
			p := max(l, t.findLast(1, 0, n-1, 0, i, y))
			q := min(r, t.findFirst(1, 0, n-1, i, n-1, y))
			// 左端点在 [p+1, i]，右端点在 [i, q-1] 的子数组都不合法
			ans -= (i - p) * (q - i)
		}
		// 对于 k > mx/x 的情况，这些子数组都不合法
		ans -= (i - l) * (r - i) * (mx - mx/x)
	}
	return int64(ans)
}
