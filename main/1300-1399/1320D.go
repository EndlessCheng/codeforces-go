package main

import (
	"bufio"
	. "fmt"
	"io"
)

// https://github.com/EndlessCheng
func cf1320D(in io.Reader, _w io.Writer) {
	out := bufio.NewWriter(_w)
	defer out.Flush()
	const mod = 998244353
	var n, q int
	var a string
	Fscan(in, &n, &a, &q)

	zero := make([]int, n+1)
	powB := make([]int, n+1)
	hash := make([]int, n+1)
	hash2 := make([]int, n+1)

	powB[0] = 1
	for i := 1; i <= n; i++ {
		powB[i] = 23 * powB[i-1] % mod
		zero[i] = zero[i-1]
		hash[i] = hash[i-1]
		hash2[i] = hash2[i-1]

		if a[i-1] == '0' {
			zero[i]++
			hash[i] = (23*hash[i-1] + 1 + i&1) % mod
			hash2[i] = (23*hash2[i-1] + 1 + (i&1 ^ 1)) % mod
		}
	}

	f := func(l, r int) int {
		g := hash
		if l&1 == 0 {
			g = hash2
		}
		return (g[r] - g[l-1]*powB[zero[r]-zero[l-1]]%mod + mod) % mod
	}

	for range q {
		var x, y, w int
		Fscan(in, &x, &y, &w)
		if f(x, x+w-1) == f(y, y+w-1) {
			Fprintln(out, "Yes")
		} else {
			Fprintln(out, "No")
		}
	}
}

//func main() { cf1320D(bufio.NewReader(os.Stdin), os.Stdout) }
