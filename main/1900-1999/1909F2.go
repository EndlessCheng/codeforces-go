package main

import (
	"bufio"
	. "fmt"
	"io"
	"slices"
)

// https://github.com/EndlessCheng
const mod09 = 998244353

func pow09(x, n int) (res int) {
	res = 1
	for ; n > 0; n /= 2 {
		if n%2 > 0 {
			res = res * x % mod09
		}
		x = x * x % mod09
	}
	return
}

type comb09 struct{ _f, _invF []int }

func newComb09(mx int) *comb09 {
	c := &comb09{[]int{1}, []int{1}}
	c._grow(mx)
	return c
}

func (c *comb09) _grow(mx int) {
	n := len(c._f)
	c._f = slices.Grow(c._f, mx+1)[:mx+1]
	for i := n; i <= mx; i++ {
		c._f[i] = c._f[i-1] * i % mod09
	}
	c._invF = slices.Grow(c._invF, mx+1)[:mx+1]
	c._invF[mx] = pow09(c._f[mx], mod09-2)
	for i := mx; i > n; i-- {
		c._invF[i-1] = c._invF[i] * i % mod09
	}
}

func (c *comb09) f(n int) int {
	if n >= len(c._f) {
		c._grow(n * 2)
	}
	return c._f[n]
}

func (c *comb09) invF(n int) int {
	if n >= len(c._f) {
		c._grow(n * 2)
	}
	return c._invF[n]
}

func (c *comb09) c(n, k int) int {
	if k < 0 || k > n {
		return 0
	}
	return c.f(n) * c.invF(k) % mod09 * c.invF(n-k) % mod09
}

func cf1909F2(in io.Reader, _w io.Writer) {
	out := bufio.NewWriter(_w)
	defer out.Flush()
	cm := newComb09(0)
	var T, n int
	for Fscan(in, &T); T > 0; T-- {
		Fscan(in, &n)
		a := make([]int, n+1)
		for i := 1; i <= n; i++ {
			Fscan(in, &a[i])
		}

		solve := func() int {
			if a[n] != -1 && a[n] != n {
				return 0
			}
			a[n] = n

			f, g := 1, 0
			j := 0
			for i := 1; i <= n; i++ {
				if a[i] != -1 {
					if a[i] > i {
						return 0
					}
					g = 0
					for x := range i - j + 1 {
						g = (g + f*cm.c(i-a[j]-x, j-a[j])%mod09*
							cm.c(i-j, a[i]-a[j]-x)%mod09*
							cm.c(j-a[j], x)%mod09*
							cm.f(i-j)) % mod09
					}
					f, j = g, i
				}
			}
			return f
		}

		Fprintln(out, solve())
	}
}

//func main() { cf1909F2(bufio.NewReader(os.Stdin), os.Stdout) }
