package main

import (
	. "fmt"
	"io"
)

// https://github.com/EndlessCheng
func cf2183E(in io.Reader, out io.Writer) {
	const mx = 3001
	divisors := [mx][]int{}
	for i := 1; i < mx; i++ {
		for j := i * 2; j < mx; j += i {
			divisors[j] = append(divisors[j], i)
		}
	}

	const mod = 998244353
	var T, n, m, v int
	for Fscan(in, &T); T > 0; T-- {
		Fscan(in, &n, &m)
		f := make([]int, m+1)
		for i := range n {
			Fscan(in, &v)
			if i == 0 {
				if v < 2 {
					f[1] = 1
				}
			} else if v > 0 {
				s := 0
				for _, d := range divisors[v] {
					s += f[v-d]
				}
				clear(f)
				f[v] = s % mod
			} else {
				for j := m - (n - 1 - i); j > i; j-- {
					s := 0
					for _, d := range divisors[j] {
						s += f[j-d]
					}
					f[j] = s % mod
				}
				f[i] = 0
			}
		}

		s := 0
		for _, v := range f {
			s += v
		}
		Fprintln(out, s%mod)
	}
}

//func main() { cf2183E(bufio.NewReader(os.Stdin), os.Stdout) }
