package main

import (
	"bufio"
	. "fmt"
	"io"
	"slices"
)

// https://github.com/EndlessCheng
func cf317C(in io.Reader, _w io.Writer) {
	out := bufio.NewWriter(_w)
	defer out.Flush()
	var n, m, k int
	Fscan(in, &n, &k, &m)
	a := make([]int, n+1)
	for i := 1; i <= n; i++ {
		Fscan(in, &a[i])
	}
	b := make([]int, n+1)
	for i := 1; i <= n; i++ {
		Fscan(in, &b[i])
	}
	es := make([][]int, n+1)
	for i := 1; i <= m; i++ {
		var u, v int
		Fscan(in, &u, &v)
		es[u] = append(es[u], v)
		es[v] = append(es[v], u)
	}

	vis := make([]bool, n+1)
	p := []int{}
	type tuple struct{ u, v, d int }
	ans := []tuple{}

	var dfs func(int, int) int
	dfs = func(u, t int) int {
		vis[u] = true
		p = append(p, u)
		if t != 0 && a[u] < b[u] || t == 0 && a[u] > b[u] {
			return u
		}
		for _, v := range es[u] {
			if !vis[v] {
				x := dfs(v, t)
				if x != -1 {
					return x
				}
			}
		}

		p = p[:len(p)-1]
		return -1
	}

	var dfs2 func(int, int, int)
	dfs2 = func(s, t, d int) {
		p = p[:len(p)-1]
		if s == t {
			return
		}

		u := p[len(p)-1]
		f := min(a[u], d)

		ans = append(ans, tuple{u, t, f})
		a[u] -= f
		a[t] += f

		dfs2(s, u, d)

		ans = append(ans, tuple{u, t, d - f})
		a[u] -= d - f
		a[t] += d - f
	}

	for i := 1; i <= n; i++ {
		for a[i] != b[i] {
			clear(vis)

			t := 0
			if a[i] > b[i] {
				t = 1
			}

			v := dfs(i, t)
			if v == -1 {
				Fprintln(out, "NO")
				return
			}

			if t != 0 {
				dfs2(i, v, min(a[i]-b[i], b[v]-a[v]))
			} else {
				slices.Reverse(p)
				dfs2(v, i, min(a[v]-b[v], b[i]-a[i]))
			}
		}
	}

	Fprintln(out, len(ans))
	for _, v := range ans {
		Fprintln(out, v.u, v.v, v.d)
	}
}

//func main() { cf317C(bufio.NewReader(os.Stdin), os.Stdout) }
