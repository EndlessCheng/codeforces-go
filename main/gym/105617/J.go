package main

import (
	"bufio"
	. "fmt"
	"io"
	"os"
	"slices"
	"sort"
)

// https://github.com/EndlessCheng
func cfJ(in io.Reader, out io.Writer) {
	var n int
	Fscan(in, &n)
	nums := make([]int, n)
	left := make([]int, n)
	right := make([]int, n)
	st := []int{-1}
	stL := []int{}
	popped := []int{}
	popCnt := make([]int, n)
	for i := range n {
		Fscan(in, &nums[i])
		x := nums[i]
		for len(st) > 1 && nums[st[len(st)-1]] >= x {
			top := st[len(st)-1]
			right[top] = i
			st = st[:len(st)-1]
		}
		left[i] = st[len(st)-1]
		st = append(st, i)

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
	stR := []int{}
	for i := n - 1; i >= 0; i-- {
		x, l, r := nums[i], left[i], right[i]

		stL = stL[:len(stL)-1]
		for range popCnt[i] {
			stL = append(stL, popped[len(popped)-1])
			popped = popped[:len(popped)-1]
		}

		subL := stL[sort.SearchInts(stL, l+1):]
		subR := stR[sort.Search(len(stR), func(j int) bool { return stR[j] < r }):]

		for y := x * 2; y <= mx; y += x {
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
			ans -= (i - p) * (q - i)
		}
		ans -= (i - l) * (r - i) * (mx - mx/x)

		for len(stR) > 0 && nums[stR[len(stR)-1]] <= x {
			stR = stR[:len(stR)-1]
		}
		stR = append(stR, i)
	}
	Fprint(out, ans)
}

// 写法二
func cfJ2(in io.Reader, out io.Writer) {
	var n int
	Fscan(in, &n)
	nums := make([]int, n)
	for i := range nums {
		Fscan(in, &nums[i])
	}

	mx := slices.Max(nums)
	pos := make([]int, mx+1)
	todo := make([][]int, mx+1)
	left := make([]int, n)
	right := make([]int, n)
	st := []int{-1}
	for i, x := range nums {
		pos[x] = i + 1
		if x*2 <= mx {
			todo[x*2] = append(todo[x*2], i)
		}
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

	type pair struct{ l, r int } // 开区间
	ranges := make([]*pair, n)   // ranges[i] 表示该下标范围内的每个元素值都小于当前阈值 y
	for i := range ranges {
		ranges[i] = &pair{i - 1, i + 1}
	}

	// 启发式合并
	merge := func(i, j int) {
		p, q := ranges[i], ranges[j]
		if p.r-p.l > q.r-q.l {
			p, q = q, p
		}
		q.l = min(q.l, p.l)
		q.r = max(q.r, p.r)
		for k := p.l + 1; k < p.r; k++ {
			ranges[k] = q
		}
	}

	ans := n * (n + 1) / 2 // k=1 的子数组一定合法

	// 计算 mn = nums[i], mx >= y 的子数组个数
	// 按照 y 从小到大的顺序处理
	for y, idx := range todo {
		for _, i := range idx {
			p := ranges[i]
			tot := (i - left[i]) * (right[i] - i)                     // 最小值为 nums[i] 的子数组个数
			cnt := tot - (i-max(left[i], p.l))*(min(right[i], p.r)-i) // 减去最大值 < y 的子数组个数
			if cnt == 0 {
				continue // 对于 x=nums[i]，更大的 y=k*x，最大值 < y 的子数组的个数仍然是 tot，所以 cnt 仍然为 0
			}
			ans += cnt
			nxt := y + nums[i]
			if nxt <= mx {
				todo[nxt] = append(todo[nxt], i)
			}
		}
		todo[y] = nil // 保证空间复杂度

		i := pos[y] - 1
		if i < 0 {
			continue
		}
		// 更新 ranges
		if i > 0 && nums[i-1] < y {
			merge(i-1, i)
		}
		if i < n-1 && nums[i+1] < y {
			merge(i, i+1)
		}
	}

	Fprint(out, ans)
}

func main() { cfJ(bufio.NewReader(os.Stdin), os.Stdout) }
