package main

import (
	"bufio"
	. "fmt"
	"io"
)

// https://github.com/EndlessCheng
func cf1810G(in io.Reader, _w io.Writer) {
	out := bufio.NewWriter(_w)
	defer out.Flush()
	const mod = 1_000_000_007
	pow := func(x, n int) int {
		res := 1
		for ; n > 0; n /= 2 {
			if n%2 > 0 {
				res = res * x % mod
			}
			x = x * x % mod
		}
		return res
	}

	var T, n int
	for Fscan(in, &T); T > 0; T-- {
		Fscan(in, &n)
		p := make([]int, n+1)
		for i := 1; i <= n; i++ {
			var x, y int
			Fscan(in, &x, &y)
			p[i] = x * pow(y, mod-2) % mod
		}

		g := make([][]int, n+2)
		for i := range g {
			g[i] = make([]int, n+2)
		}
		for i := 0; i <= n; i++ {
			Fscan(in, &g[1][i])
		}

		for i := 1; i <= n; i++ {
			for j := range n + 1 {
				k := max(j-1, 0)
				g[i+1][j] = (p[i]*g[i][j+1] + (1-p[i]+mod)*g[i][k]) % mod
			}
			Fprint(out, g[i+1][0], " ")
		}
		Fprintln(out)
	}
}

//func main() { cf1810G(bufio.NewReader(os.Stdin), os.Stdout) }
