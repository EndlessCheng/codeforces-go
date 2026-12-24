package main

import (
	"bufio"
	. "fmt"
	"io"
)

// https://github.com/EndlessCheng
func cf1485E(in io.Reader, _w io.Writer) {
	out := bufio.NewWriter(_w)
	defer out.Flush()
	var T, n int
	for Fscan(in, &T); T > 0; T-- {
		Fscan(in, &n)
		fa := make([]int, n+1)
		g := make([][]int, n+1)
		for i := 2; i <= n; i++ {
			Fscan(in, &fa[i])
			g[fa[i]] = append(g[fa[i]], i)
		}
		a := make([]int, n+1)
		for i := 2; i <= n; i++ {
			Fscan(in, &a[i])
		}

		row := make([][]int, n+1)
		var dfs func(int, int)
		dfs = func(v, d int) {
			for _, w := range g[v] {
				row[d] = append(row[d], w)
				dfs(w, d+1)
			}
			g[v] = nil
		}
		dfs(1, 1)

		f := make([]int, n+1)
		ans := 0
		for i := 1; len(row[i]) > 0; i++ {
			mx, mn := 0, int(1e18)
			pos, neg := 0, int(-1e18)
			for _, v := range row[i] {
				mx = max(mx, a[v])
				mn = min(mn, a[v])
				pos = max(pos, f[fa[v]]+a[v])
				neg = max(neg, f[fa[v]]-a[v])
			}
			for _, v := range row[i] {
				f[v] = max(max(a[v]-mn, mx-a[v])+f[fa[v]], pos-a[v], neg+a[v])
				ans = max(ans, f[v])
			}
		}
		Fprintln(out, ans)
	}
}

//func main() { cf1485E(bufio.NewReader(os.Stdin), os.Stdout) }
