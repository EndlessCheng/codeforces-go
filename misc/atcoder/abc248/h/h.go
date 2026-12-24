package main

import (
	"bufio"
	. "fmt"
	"io"
	"os"
	"slices"
)

// https://github.com/EndlessCheng
func run(in io.Reader, out io.Writer) {
	var n, k, ans int
	Fscan(in, &n, &k)
	a := make([]int, n)
	for i := range a {
		Fscan(in, &a[i])
	}
	cnt := make([]int, n*2)

	var solve func(int, int)
	solve = func(l, r int) {
		if l == r {
			ans++
			return
		}

		mid := (l + r) / 2
		solve(l, mid)
		solve(mid+1, r)

		f := func(mid int) {
			sz := r - mid
			rmax := make([]int, sz+1)
			rmin := make([]int, sz+1)
			rmin[0] = n
			for i := 1; i <= sz; i++ {
				x := a[mid+i]
				rmax[i] = max(rmax[i-1], x)
				rmin[i] = min(rmin[i-1], x)
			}

			mx, mn := 0, n
			p, q := 0, 0
			for i := mid; i >= l; i-- {
				mx = max(mx, a[i])
				for p < sz && rmax[p+1] < mx {
					p++
					cnt[rmin[p]+mid+p]++
				}

				mn = min(mn, a[i])
				for q < p && rmin[q+1] > mn {
					q++
					cnt[rmin[q]+mid+q]--
				}

				// r-i <= mx-mn <= r-i+k
				// 最小最大都来自左半
				// r >= mx-mn+i-k
				minR := max(mx-mn+i-k, mid+1)
				ans += max(mid+q-minR+1, 0)

				// 最大来自左半，最小来自右半
				// mx-mn <= r-i+k
				// max(mx+i-k, 2) <= mn+r <= mx+i
				for s := max(mx+i-k, 2); s <= mx+i; s++ {
					ans += cnt[s]
				}
			}

			for q++; q <= p; q++ {
				cnt[rmin[q]+mid+q]--
			}
		}

		f(mid) // 最大来自左半
		slices.Reverse(a[l : r+1])
		f((l + r - 1) / 2) // 最大来自右半
		slices.Reverse(a[l : r+1])
	}

	solve(0, n-1)
	Fprint(out, ans)
}

func main() { run(bufio.NewReader(os.Stdin), os.Stdout) }
