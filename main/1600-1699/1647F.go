package main

import (
	. "fmt"
	"io"
	"slices"
)

// https://github.com/EndlessCheng
func cf1647F(in io.Reader, out io.Writer) {
	const inf int = 1e18
	var n, ans int
	Fscan(in, &n)
	a := make([]int, n+2)
	for i := 1; i <= n; i++ {
		Fscan(in, &a[i])
	}

	f := func() {
		maxI := 0
		for i := 1; i <= n; i++ {
			if a[i] > a[maxI] {
				maxI = i
			}
		}

		f := make([]int, n+2)
		for i := 1; i <= n; i++ {
			x, y := inf, inf
			if a[i] > a[i-1] {
				x = f[i-1]
			}
			if f[i-1] < a[i] {
				y = a[i-1]
			}
			f[i] = min(x, y)
		}

		g := make([]int, n+2)
		for i := n; i >= 1; i-- {
			x, y := inf, inf
			if a[i] > a[i+1] {
				x = g[i+1]
			}
			if g[i+1] < a[i] {
				y = a[i+1]
			}
			g[i] = min(x, y)
		}

		h := make([]int, n+2)
		w := make([]int, n+2)
		h[maxI] = g[maxI]

		for i := maxI - 1; i >= 1; i-- {
			x, y := inf, inf
			if a[i] < a[i+1] {
				x = h[i+1]
			}
			if w[i+1] > a[i] {
				y = a[i+1]
			}
			h[i] = min(x, y)

			x, y = 0, 0
			if a[i] > a[i+1] {
				x = w[i+1]
			}
			if h[i+1] < a[i] {
				y = a[i+1]
			}
			w[i] = max(x, y)
		}

		for p := 1; p < maxI; p++ {
			if f[p] < w[p] {
				ans++
			}
		}
	}

	f()
	slices.Reverse(a[1 : n+1])
	f()

	Fprint(out, ans)
}

//func main() { cf1647F(bufio.NewReader(os.Stdin), os.Stdout) }
