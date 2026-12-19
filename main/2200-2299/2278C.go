package main

import (
	. "fmt"
	"io"
)

// https://github.com/EndlessCheng
func cf2278C(in io.Reader, out io.Writer) {
	var T, n, v int
	for Fscan(in, &T); T > 0; T-- {
		Fscan(in, &n)
		ok := false
		s := 0
		for i := range n {
			Fscan(in, &v)
			s += v
			if v > 1 && 0 < i && i < n-1 {
				ok = true
			}
		}
		if ok {
			Fprintln(out, s-1)
		} else if s > n {
			Fprintln(out, s-n+1)
		} else {
			Fprintln(out, -1)
		}
	}
}

//func main() { cf2278C(bufio.NewReader(os.Stdin), os.Stdout) }
