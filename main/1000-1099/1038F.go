package main

import (
	. "fmt"
	"io"
)

// https://github.com/EndlessCheng
func cf1038F(in io.Reader, out io.Writer) {
	var n, ans int
	var s string
	Fscan(in, &n, &s)

	m := len(s)
	ok := make([]bool, m)
	ok[0] = true
	for i := 1; i < m; i++ {
		ok[i] = true
		for j := 1; j <= m-i; j++ {
			ok[i] = ok[i] && s[j-1] == s[j+i-1]
		}
	}

	f := make([]int, n+1)
	for i := 1; i <= n; i++ {
		f[0] = 1
		for j := 1; j <= n-i; j++ {
			for k := range j {
				var v int
				if j-k >= m {
					v = 1 << (j - k - m)
				} else if ok[j-k] {
					v = 1
				}
				f[j] -= f[k] * v
			}
		}
		for j := range n - i + 1 {
			v := 0
			if n-j >= m {
				v = 1 << (n - j - m)
			} else if ok[n-j] {
				v = 1
			}
			ans += f[j] * v
		}
		clear(f[:n-i+1])
	}
	Fprint(out, ans)
}

//func main() { cf1038F(bufio.NewReader(os.Stdin), os.Stdout) }
