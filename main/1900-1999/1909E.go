package main

import (
	"bufio"
	. "fmt"
	"io"
	"math/bits"
)

// https://github.com/EndlessCheng
func cf1909E(in io.Reader, _w io.Writer) {
	out := bufio.NewWriter(_w)
	defer out.Flush()
	ans := [20][]int{}
	for i := 1; i <= 19; i++ {
		for s := 1; s < 1<<i; s++ {
			res := 0
			for j := 1; j <= i; j++ {
				if s>>(j-1)&1 != 0 {
					for k := j; k <= i; k += j {
						res ^= 1 << (k - 1)
					}
				}
			}
			if bits.OnesCount(uint(res)) <= i/5 {
				ans[i] = append(ans[i], s)
			}
		}
	}

	var T, n, m int
O:
	for Fscan(in, &T); T > 0; T-- {
		Fscan(in, &n, &m)
		v := make([]int, m+1)
		w := make([]int, m+1)
		for i := 1; i <= m; i++ {
			Fscan(in, &v[i], &w[i])
		}

		if n >= 20 {
			Fprintln(out, n)
			for i := 1; i <= n; i++ {
				Fprint(out, i, " ")
			}
			Fprintln(out)
			continue
		}

	o:
		for _, s := range ans[n] {
			for i := 1; i <= m; i++ {
				if s>>(v[i]-1)&1 != 0 && s>>(w[i]-1)&1 == 0 {
					continue o
				}
			}

			Fprintln(out, bits.OnesCount(uint(s)))
			for i := 1; i <= n; i++ {
				if s&(1<<(i-1)) != 0 {
					Fprint(out, i, " ")
				}
			}
			Fprintln(out)
			continue O
		}

		Fprintln(out, -1)
	}
}

//func main() { cf1909E(bufio.NewReader(os.Stdin), os.Stdout) }
