package main

import (
	. "fmt"
	"io"
)

// https://github.com/EndlessCheng
func cf2264E2(in io.Reader, out io.Writer) {
	const mod = 998244353
	var T, n int
	for Fscan(in, &T); T > 0; T-- {
		Fscan(in, &n)
		c := make([]int, n+1)
		for range n {
			var x int
			Fscan(in, &x)
			c[x]++
		}

		r := make([]int, n+1)
		for i := 1; i <= n; i++ {
			r[i] = 1
		}
		for p := 2; p <= n; p++ {
			if r[p] == 1 {
				for i := p; i <= n; i += p {
					r[i] *= p
				}
			}
		}

		pow2 := make([]int, n+1)
		inv := make([]int, n+1)
		s := make([]int, n+1)
		pow2[0], inv[0] = 1, 1
		for i := 1; i <= n; i++ {
			pow2[i] = pow2[i-1] * 2 % mod
			inv[i] = inv[i-1] * 499122177 % mod
			s[i] = s[i-1] + c[i]
		}

		w := make([]int, n+1)
		for i := 1; i <= n; i++ {
			w[i] = (pow2[c[i]] - 1) * inv[s[i]] % mod
		}

		d := make([]int, n+1)
		ans, f := 0, 0
		for x := 1; x <= n; x++ {
			q := r[x]
			for i := (x - 1) / q * q; i > 0; i -= q {
				f = (f + w[i]*(d[i-1]-d[i])) % mod
				if f < 0 {
					f += mod
				}
				d[i] = d[i-1]
			}

			t := pow2[c[x]] - 1
			ans = (ans + t*x + t*pow2[s[x-1]]%mod*f) % mod

			d[x] = x
			f = (f + w[x]*x) % mod
		}
		Fprintln(out, ans)
	}
}

//func main() { cf2264E2(bufio.NewReader(os.Stdin), os.Stdout) }
