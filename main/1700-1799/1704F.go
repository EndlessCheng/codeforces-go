package main

import (
	. "fmt"
	"io"
	"strings"
)

// https://github.com/EndlessCheng
func cf1704F(in io.Reader, out io.Writer) {
	f := [999]int{}
	for i := 1; i <= 100; i++ {
		has := [99]bool{}
		for j := 0; j < i-1; j++ {
			has[f[j]^f[i-j-2]] = true
		}
		for has[f[i]] {
			f[i]++
		}
	}

	var T, n int
	var s string
	for Fscan(in, &T); T > 0; T-- {
		Fscan(in, &n, &s)
		r := strings.Count(s, "R")
		if r*2 != n {
			if r*2 > n {
				Fprintln(out, "Alice")
			} else {
				Fprintln(out, "Bob")
			}
			continue
		}
		sg := 0
		s = " " + s
		for i, j := 1, 0; i <= n; i = j {
			j = i + 1
			for j <= n && s[j] != s[j-1] {
				j++
			}
			l := j - i
			if l < 99 {
				sg ^= f[l]
			} else {
				sg ^= f[l%34+68]
			}
		}
		if sg != 0 {
			Fprintln(out, "Alice")
		} else {
			Fprintln(out, "Bob")
		}
	}
}

//func main() { cf1704F(bufio.NewReader(os.Stdin), os.Stdout) }
