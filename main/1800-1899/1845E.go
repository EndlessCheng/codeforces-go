package main

import (
	. "fmt"
	"io"
	"math"
)

// https://github.com/EndlessCheng
func cf1845E(in io.Reader, out io.Writer) {
	const mod = 1_000_000_007
	var n, m int
	Fscan(in, &n, &m)
	a := make([]int, n+1)
	s := make([]int, n+1)
	p := []int{}
	for i := 1; i <= n; i++ {
		Fscan(in, &a[i])
		s[i] = s[i-1] + a[i]
		if a[i] != 0 {
			p = append(p, i)
		}
	}

	np := len(p)
	d := int(math.Sqrt(float64(m)))

	f := make([][]int, np+1)
	for i := range f {
		f[i] = make([]int, m+1)
	}
	f[0][0] = 1
	for i := 1; i <= n; i++ {
		for j := min(np, i, s[i]+d); j >= max(1, s[i]-d); j-- {
			x := abs45(p[j-1] - i)
			for k := x; k <= m; k++ {
				f[j][k] = (f[j][k] + f[j-1][k-x]) % mod
			}
		}
	}

	ans := 0
	for i := m; i >= 0; i -= 2 {
		ans = (ans + f[np][i]) % mod
	}
	Fprintln(out, ans)
}

//func main() { cf1845E(bufio.NewReader(os.Stdin), os.Stdout) }
func abs45(x int) int { if x < 0 { return -x }; return x }
