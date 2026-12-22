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
func run(in io.Reader, out io.Writer) {
	var n, upp, ans int
	Fscan(in, &n, &upp)
	a := make([]int, n)
	for i := range a {
		Fscan(in, &a[i])
	}
	b := make([]int, n)
	for i := range b {
		Fscan(in, &b[i])
	}

	var solve func(int, int)
	solve = func(l, r int) {
		if l == r {
			if a[l]+b[l] <= upp {
				ans++
			}
			return
		}

		mid := (l + r) / 2
		solve(l, mid)
		solve(mid+1, r)

		f := func(mid, ex int) {
			k := r - mid
			rmin := make([]int, k+1)
			rmin[0] = 1e18
			sr := make([]int, k+1)
			for i := 1; i <= k; i++ {
				rmin[i] = min(rmin[i-1], a[mid+i])
				sr[i] = sr[i-1] + b[mid+i]
			}

			mn := int(1e18)
			sl := 0
			p := 1
			for i := mid; i >= l; i-- {
				mn = min(mn, a[i])
				sl += b[i]
				for p <= k && rmin[p] >= mn+ex {
					p++
				}
				ans += sort.SearchInts(sr[1:p], upp-mn-sl+1)
			}
		}

		f(mid, 0)
		slices.Reverse(a[l : r+1])
		slices.Reverse(b[l : r+1])
		f((l+r-1)/2, 1)
		slices.Reverse(a[l : r+1])
		slices.Reverse(b[l : r+1])
	}

	solve(0, n-1)
	Fprint(out, ans)
}

func main() { run(bufio.NewReader(os.Stdin), os.Stdout) }
