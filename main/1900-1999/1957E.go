package main

import (
	"bufio"
	. "fmt"
	"io"
)

// https://github.com/EndlessCheng
func cf1957E(in io.Reader, _w io.Writer) {
	out := bufio.NewWriter(_w)
	defer out.Flush()
	var T, n, d int
	const mx int = 1e6 + 1
	const mod = 1_000_000_007
	np := [mx]bool{}
	f := [mx]int{}
	for j := 2; j < mx; j++ {
		if !np[j] || j == 4 {
			for i := j; i < mx; i += j {
				np[i] = true
				if j == 4 {
					d = i / j * 2 % j
				} else {
					d = i / j * (j - 1) % j
				}
				f[i] = (f[i] + d) % mod
				if i+j < mx {
					f[i+j] = (f[i+j] - d + mod) % mod
				}
			}
		}
	}

	for i := 1; i < mx; i++ {
		f[i] = (f[i] + f[i-1]) % mod
	}
	for i := 1; i < mx; i++ {
		f[i] = (f[i] + f[i-1]) % mod
	}

	for Fscan(in, &T); T > 0; T-- {
		Fscan(in, &n)
		Fprintln(out, f[n])
	}
}

//func main() { cf1957E(bufio.NewReader(os.Stdin), os.Stdout) }
