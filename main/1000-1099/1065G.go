package main

import (
	. "fmt"
	"io"
	"strings"
)

// https://github.com/EndlessCheng
func cf1065G(in io.Reader, out io.Writer) {
	var n, k, m int
	Fscan(in, &n, &k, &m)
	fs := [16]string{"0", "1"}
	for i := 2; i <= 15; i++ {
		fs[i] = fs[i-2] + fs[i-1]
	}

	calc := func(s string) int {
		f := make([]int, n+1)
		for i := range min(16, n+1) {
			for j := range len(fs[i]) - len(s) + 1 {
				if fs[i][j:j+len(s)] == s {
					f[i]++
				}
			}
		}
		for i := 16; i <= n; i++ {
			v := f[14] - f[12] - f[13]
			if i&1 > 0 {
				v = f[15] - f[13] - f[14]
			}
			f[i] = min(f[i-2]+f[i-1]+v, k)
		}
		return f[n]
	}

	ans := []byte{}
	for range m {
		if len(ans) > 0 && strings.HasSuffix(fs[min(n, 15)], string(ans)) {
			k--
			if k == 0 {
				break
			}
		}
		cnt := calc(string(ans) + "0")
		if cnt < k {
			k -= cnt
			ans = append(ans, '1')
		} else {
			ans = append(ans, '0')
		}
	}
	Fprintf(out, "%s", ans)
}

//func main() { cf1065G(bufio.NewReader(os.Stdin), os.Stdout) }
