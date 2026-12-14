package main

import (
	. "fmt"
	"io"
)

// https://github.com/EndlessCheng
func cf887D(in io.Reader, out io.Writer) {
	var n, a, b, c, d, st, sz int
	Fscan(in, &n, &a, &b, &c, &d, &st, &sz)
	t := make([]int, n+1)
	q := make([]int, n+1)
	for i := 1; i <= n; i++ {
		Fscan(in, &t[i], &q[i])
	}
	t[0] = -1

	j, mn, sum, f := 0, int(1e18), st, 0
	for i := 1; i <= n; i++ {
		for j+1 <= n && t[j+1]-t[i] < sz {
			j++
			if q[j] == 1 {
				f += c
			} else {
				f -= d
			}
			mn = min(mn, f)
		}

		if sum+mn >= 0 {
			Fprint(out, t[i-1]+1)
			return
		}

		if q[i] == 1 {
			sum += a
			f -= c
			mn -= c
		} else {
			sum -= b
			f += d
			mn += d
		}

		if sum < 0 {
			Fprint(out, -1)
			return
		}
	}

	Fprint(out, t[n]+1)
}

//func main() { cf887D(bufio.NewReader(os.Stdin), os.Stdout) }
