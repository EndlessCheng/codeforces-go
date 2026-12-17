package main

import (
	. "fmt"
	"io"
)

// https://github.com/EndlessCheng
func cf115D(in io.Reader, out io.Writer) {
	const mod = 1000003
	var s string
	Fscan(in, &s)
	f := make([]int, len(s)+1)
	f[0] = 1
	m := 0
	for i, b := range s {
		if b < '0' {
			if (i == 0 || s[i-1] < '0') && (b == '/' || b == '*') {
				Fprintln(out, 0)
				return
			}
			m++
			for j := m; j > 0; j-- {
				f[j] = f[j-1]
			}
			f[0] = 0
		} else if i > 0 && s[i-1] < '0' {
			for j := m; j > 0; j-- {
				f[j-1] = (f[j-1] + f[j]) % mod
			}
		}
	}
	Fprint(out, f[0])
}

//func main() { cf115D(bufio.NewReader(os.Stdin), os.Stdout) }
