package main

import (
	. "fmt"
	"io"
)

// https://github.com/EndlessCheng
func cf1994G(in io.Reader, out io.Writer) {
	var T, n, k int
	var s, t string
	for Fscan(in, &T); T > 0; T-- {
		Fscan(in, &n, &k, &s)
		sum := make([]int, k)
		for range n {
			Fscan(in, &t)
			for j := range k {
				sum[k-1-j] += int(t[j] - '0')
			}
		}

		f := make([]int, (k+1)*n)
		for i := 1; i <= n*k; i++ {
			f[i] = -1
		}

		for i := range k {
			for j := range n {
				if f[i*n+j] != -1 {
					a := j + sum[i]
					b := j + n - sum[i]
					if a&1 == int(s[k-1-i]-'0') && (i < k-1 || a < 2) {
						f[i*n+n+a>>1] = j
					}
					if b&1 == int(s[k-1-i]-'0') && (i < k-1 || b < 2) {
						f[i*n+n+b>>1] = j
					}
				}
			}
		}

		if f[n*k] == -1 {
			Fprintln(out, -1)
			continue
		}

		ans := make([]byte, k)
		j := 0
		for i := k; i > 0; i-- {
			a := f[i*n+j] + sum[i-1]
			if a&1 == int(s[k-i]-'0') && a>>1 == j {
				ans[k-i] = '0'
			} else {
				ans[k-i] = '1'
			}
			j = f[i*n+j]
		}
		Fprintf(out, "%s\n", ans)
	}
}

//func main() { cf1994G(bufio.NewReader(os.Stdin), os.Stdout) }
