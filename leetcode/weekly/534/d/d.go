package main

import "slices"

// https://space.bilibili.com/206214
type fenwick [][2]int

func newFenwickTree(n int) fenwick {
	return make(fenwick, n+1)
}

func (t fenwick) _add(i, val int) {
	for iv := i * val; i < len(t); i += i & -i {
		t[i][0] += val
		t[i][1] += iv
	}
}

// a[l] 到 a[r] 都增加 val
// 1<=l<=r<=n
func (t fenwick) add(l, r, val int) {
	t._add(l, val)
	t._add(r+1, -val)
}

// 求前缀和 a[1] + ... + a[i]
// 1<=i<=n
func (t fenwick) pre(i0 int) int {
	var s0, s1 int
	for i := i0; i > 0; i &= i - 1 {
		s0 += t[i][0]
		s1 += t[i][1]
	}
	return (i0+1)*s0 - s1
}

// 求区间和 a[l] + ... + a[r]
// 1<=l<=r<=n
func (t fenwick) query(l, r int) int {
	return t.pre(r) - t.pre(l-1)
}

func countSubarrays(nums []int, queries [][]int) []int64 {
	n := len(nums)
	// 离线：把询问按照右端点分组
	type pair struct{ l, qid int }
	groups := make([][]pair, n)
	for i, q := range queries {
		l, r := q[0], q[1]
		groups[r] = append(groups[r], pair{l, i})
	}

	type tuple struct{ and, gcd, left int } // 子数组与值，子数组 GCD，最小左端点
	data := []tuple{}
	f := newFenwickTree(n)
	ans := make([]int64, len(queries))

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
				f.add(t.left+1, right+1, 1) // 树状数组的下标从 1 开始
			}
		}

		for _, q := range groups[i] {
			ans[q.qid] = int64(f.query(q.l+1, i+1)) // 树状数组的下标从 1 开始
		}
	}

	return ans
}

func gcd(a, b int) int {
	for a != 0 {
		a, b = b%a, a
	}
	return b
}
