package main

import (
	. "fmt"
	"io"
)

// https://github.com/EndlessCheng
func cf2278F(in io.Reader, out io.Writer) {
	const mod = 998244353
	var T, n, m int
	for Fscan(in, &T); T > 0; T-- {
		Fscan(in, &n, &m)
		s := make([]int, m+4)
		f := make([]int, m+3)
		f[2] = 1
		for range n - 1 {
			for i, v := range f {
				s[i+1] = s[i] + v
			}
			f[2]++
			for j := 3; j <= m+2; j++ {
				f[j] = (f[j] + s[j] - s[j/2+1]) % mod
			}
		}
		Fprintln(out, (f[m+2]+mod)%mod)
	}
}

//func main() { cf2278F(bufio.NewReader(os.Stdin), os.Stdout) }
