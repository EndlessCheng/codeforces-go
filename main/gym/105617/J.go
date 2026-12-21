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

func main() { cfJ(bufio.NewReader(os.Stdin), os.Stdout) }
